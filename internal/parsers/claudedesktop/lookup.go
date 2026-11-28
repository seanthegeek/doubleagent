package claudedesktop

import (
	"path"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/textlines"
)

// longNameExpression is a session dir's full name, local_<uuid>.
const longNameExpression = `^local_[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\z`

// A session dir's name: local_<uuid>, or the UUID's first eight hex
// digits. longName tests a session id a record holds; the names on disk,
// of a session dir or a record file, are matched in any ASCII case.
var (
	longName     = regexp.MustCompile(longNameExpression)
	longDiskName = parserkit.MustRelPattern(longNameExpression)
	shortName    = parserkit.MustRelPattern(`^[0-9a-f]{8}\z`)
)

// orgDir returns the org dir that holds a session record's directory dir,
// the artifact's own: dir itself, or the dir above it when it is an agent/
// dir. It is false when that dir lies outside the artifact's home.
func orgDir(artifact *input.Artifact, dir string) (string, bool) {
	if textlines.EqualFoldASCII(filepath.Base(dir), "agent") {
		return parserkit.Above(artifact, 1)
	}
	return dir, true
}

// readJSON returns the file decoded as JSON, or false when it cannot be
// read (its problem added) or is not JSON.
func readJSON(artifact *input.Artifact, path string, problems *parserkit.Problems) (jsonvalue.Value, bool) {
	data, ok := parserkit.FileBytes(path, problems)
	if !ok {
		return jsonvalue.NewNull(), false
	}
	value, err := parserkit.DecodeJSONBytes(artifact, data)
	return value, err == nil
}

// recordKey names a session dir looked up: its home and its path
// relative to the home.
type recordKey struct {
	home, session string
}

// foundRecord is a session record looked up, and whether one was found.
type foundRecord struct {
	record jsonvalue.Value
	found  bool
}

// shortNamesOf returns the names of the directory's entries
// local_<eight characters>-*.json by those eight characters in lower ASCII
// case, as a session dir's name of any case looks them up, each list
// sorted, made on first use for the run, since every session dir of an
// org with a short name looks its record up there. A directory that cannot
// be listed has none.
func (p *Parser) shortNamesOf(directory parserkit.Directory) map[string][]string {
	if names, ok := p.shortNames[directory.Path()]; ok {
		return names
	}
	if p.shortNames == nil {
		p.shortNames = map[string]map[string][]string{}
	}
	names := map[string][]string{}
	p.shortNames[directory.Path()] = names
	p.Work.Add("org directory listings", 1)
	entries, err := parserkit.ReadDir(directory.Path())
	if err != nil {
		return names
	}
	const prefix, short = "local_", 8
	for _, entry := range entries {
		entryName := entry.Name()
		found := len(entryName) >= len(prefix) && textlines.EqualFoldASCII(entryName[:len(prefix)], prefix)
		rest := entryName[min(len(prefix), len(entryName)):]
		if found && len(rest) > short && rest[short] == '-' && textlines.HasSuffixFoldASCII(rest[short+1:], ".json") {
			key := textlines.LowerASCII(rest[:short])
			names[key] = append(names[key], entryName)
		}
	}
	for _, list := range names {
		slices.Sort(list)
	}
	return names
}

// shortCandidate is an entry name a short-named session dir may take its
// record from, and the place, in the list of directories looked in, of the
// directory holding it.
type shortCandidate struct {
	place int
	name  string
}

// shortCandidates orders the entry names of one short name, lists[i] those
// of the i-th directory looked in (<org>/, then <org>/agent/), each list
// sorted: first the names whose eight characters equal the session dir's
// name byte for byte, directory by directory, then those that equal it only
// ignoring ASCII case, directory by directory. A dir whose own-spelled
// records are no records thus takes the other spelling's.
func shortCandidates(name string, lists [][]string) []shortCandidate {
	const prefix = len("local_")
	var candidates []shortCandidate
	for _, exact := range []bool{true, false} {
		for place, list := range lists {
			for _, entryName := range list {
				if (entryName[prefix:prefix+len(name)] == name) == exact {
					candidates = append(candidates, shortCandidate{place: place, name: entryName})
				}
			}
		}
	}
	return candidates
}

// shortRecordPaths returns, in shortCandidates' order, the paths of the
// local_<name>-*.json entries of any ASCII case in the directories given
// (<org>/, then <org>/agent/), from each directory's index.
func (p *Parser) shortRecordPaths(directories []parserkit.Directory, name string) []string {
	lists := make([][]string, len(directories))
	for place, directory := range directories {
		lists[place] = p.shortNamesOf(directory)[textlines.LowerASCII(name)]
	}
	var paths []string
	for _, candidate := range shortCandidates(name, lists) {
		if path, ok := directories[candidate.place].Child(candidate.name); ok {
			paths = append(paths, path)
		}
	}
	return paths
}

// recordAt returns the session record at candidate, or false when its stem
// is no full session name or it is not a regular file holding a JSON object.
// A record that cannot be read is skipped, since its own parse reports it.
func recordAt(candidate string) (jsonvalue.Value, bool) {
	stem, _ := textlines.CutSuffixFoldASCII(filepath.Base(candidate), ".json")
	if !longDiskName.MatchString(stem) || !parserkit.RegularFile(candidate) {
		return jsonvalue.NewNull(), false
	}
	var ignored parserkit.Problems
	record, ok := readJSON(nil, candidate, &ignored)
	return record, ok && record.IsObject()
}

// findRecord returns the session record of the session dir at session, a
// path relative to the home, or false, never through a link: for a full
// name <name>.json in <org>/, then in <org>/agent/; for a short name the
// first of shortRecordPaths that recordAt takes.
func (p *Parser) findRecord(artifact *input.Artifact, session string) (jsonvalue.Value, bool) {
	home := artifact.Home
	if home == nil {
		return jsonvalue.NewNull(), false
	}
	parentRel := path.Dir(session)
	parent, parentFound := home.PathOf(parentRel)
	org, orgFound := parent, parentFound
	if textlines.EqualFoldASCII(filepath.Base(parent), "agent") {
		org, orgFound = home.PathOf(path.Dir(parentRel))
	}
	sessionPath, sessionFound := home.PathOf(session)
	name := filepath.Base(sessionPath)
	long := longDiskName.MatchString(name)
	if !parentFound || !orgFound || !sessionFound || !long && !shortName.MatchString(name) ||
		parserkit.IsLink(org) || parserkit.IsLink(parent) {
		return jsonvalue.NewNull(), false
	}
	paths := []string{org}
	if agent, ok := parserkit.Under(artifact, org, "agent"); ok {
		paths = append(paths, agent)
	}
	var directories []parserkit.Directory
	for _, path := range paths {
		directory, ok := parserkit.DirectoryAt(artifact, path)
		if !ok {
			continue
		}
		if !long {
			directories = append(directories, directory)
		} else if candidate, named := directory.Child(name + ".json"); named {
			if record, ok := recordAt(candidate); ok {
				return record, true
			}
		}
	}
	for _, candidate := range p.shortRecordPaths(directories, name) {
		if record, ok := recordAt(candidate); ok {
			return record, true
		}
	}
	return jsonvalue.NewNull(), false
}

// sessionRecord returns findRecord's answer for the session dir, looked up
// once per run, since every transcript and audit log of the session dir
// needs it and the lookup reads the record (and, for a short name, lists
// the org dir).
func (p *Parser) sessionRecord(artifact *input.Artifact, session string) (jsonvalue.Value, bool) {
	key := recordKey{session: session}
	if artifact.Home != nil {
		key.home = artifact.Home.DiskPath
	}
	if cached, ok := p.records[key]; ok {
		return cached.record, cached.found
	}
	p.Work.Add("record lookups", 1)
	record, found := p.findRecord(artifact, session)
	if p.records == nil {
		p.records = map[recordKey]foundRecord{}
	}
	p.records[key] = foundRecord{record: record, found: found}
	return record, found
}

// slugHolds reports whether the plain directory slug holds a regular file
// named name, or any regular .jsonl file when name is "", which lists it
// (counted in work).
func slugHolds(slug parserkit.Directory, name string, work parserkit.Work) bool {
	if name != "" {
		path, ok := slug.Child(name)
		return ok && parserkit.RegularFile(path)
	}
	work.Add("session directory listings", 1)
	files, err := parserkit.ReadDir(slug.Path())
	if err != nil {
		return false
	}
	for _, file := range files {
		if !textlines.HasSuffixFoldASCII(file.Name(), ".jsonl") {
			continue
		}
		if path, ok := slug.Child(file.Name()); ok && parserkit.RegularFile(path) {
			return true
		}
	}
	return false
}

// hasTranscriptFile reports whether a plain directory directly below the
// plain directory projects holds any regular .jsonl file, through no link,
// counting each directory it lists in work.
func hasTranscriptFile(artifact *input.Artifact, projects string, work parserkit.Work) bool {
	directory, ok := parserkit.DirectoryAt(artifact, projects)
	if !ok {
		return false
	}
	work.Add("session directory listings", 1)
	slugs, err := parserkit.ReadDir(projects)
	if err != nil {
		return false
	}
	for _, slug := range slugs {
		slugPath, ok := directory.Child(slug.Name())
		if !ok {
			continue
		}
		if slugDirectory, ok := parserkit.DirectoryAt(artifact, slugPath); ok && slugHolds(slugDirectory, "", work) {
			return true
		}
	}
	return false
}

// hasTranscript reports whether a session dir holds a transcript under
// .claude/projects/, counting the directories it lists in work.
func hasTranscript(artifact *input.Artifact, sessionDir parserkit.Directory, work parserkit.Work) bool {
	claude, ok := sessionDir.Child(".claude")
	if !ok {
		return false
	}
	claudeDirectory, ok := parserkit.DirectoryAt(artifact, claude)
	if !ok {
		return false
	}
	projects, ok := claudeDirectory.Child("projects")
	return ok && hasTranscriptFile(artifact, projects, work)
}

// folder returns the first folder the person chose for a session or task,
// or "".
func folder(record jsonvalue.Value) string {
	return parserkit.Text(record.Get("userSelectedFolders").Index(0))
}

// transcriptIndexOf returns the slug directories of the projects
// directory, each listed once, made on first use for the run, since every
// Code tab record looks for its transcript in each of them. A slug that
// could not be listed holds no transcript: a lookup stays quiet, as the
// transcript's own problems are reported where it is parsed.
func (p *Parser) transcriptIndexOf(artifact *input.Artifact, projects string) *parserkit.ChildListings {
	if index, ok := p.transcripts[projects]; ok {
		return index
	}
	if p.transcripts == nil {
		p.transcripts = map[string]*parserkit.ChildListings{}
	}
	index := &parserkit.ChildListings{}
	directory, ok := parserkit.DirectoryAt(artifact, projects)
	slugs, err := parserkit.ReadDir(projects)
	if ok && err == nil {
		names := make([]string, 0, len(slugs))
		for _, slug := range slugs {
			names = append(names, slug.Name())
		}
		index = parserkit.ListChildren(directory, names, textlines.LowerASCII, p.Work, "slug directory listings")
	}
	p.transcripts[projects] = index
	return index
}

// transcriptHeld reports whether a slug directory holds a regular file
// named name in any ASCII case, looking only in the slugs whose listing
// holds it, then at the file once more, never through a link.
func (p *Parser) transcriptHeld(artifact *input.Artifact, projects, name string) bool {
	index := p.transcriptIndexOf(artifact, projects)
	for _, place := range index.Holders(name) {
		p.Work.Add("transcript candidates", 1)
		if slugHolds(index.Directory(place), name, p.Work) {
			return true
		}
	}
	return false
}

// sessionDirHolds reports whether the session dir called name in directory
// is a plain directory holding an audit log or a transcript, answered once
// per entry for the run, since every record naming the dir asks and the
// answer lists each slug below it.
func (p *Parser) sessionDirHolds(artifact *input.Artifact, directory parserkit.Directory, name string) bool {
	path, ok := directory.Child(name)
	if !ok {
		return false
	}
	answers := p.sessionDirs.For(artifact.Home)
	key := parserkit.KeyOf(path)
	if holds, ok := answers[key]; ok {
		return holds
	}
	holds := false
	if session, ok := parserkit.DirectoryAt(artifact, path); ok {
		audit, ok := session.Child("audit.jsonl")
		holds = ok && parserkit.RegularFile(audit) || hasTranscript(artifact, session, p.Work)
	}
	answers[key] = holds
	return holds
}

// sessionCollected reports whether a transcript or audit log of a record's
// session is in the input: in the session dir (full or short name, beside
// the record or in its org dir), in the org's imported-staging/, or for the
// Code tab in ~/.claude/projects/*/. An id from the record that is not a
// plain file name names nothing collected.
func (p *Parser) sessionCollected(artifact *input.Artifact, record jsonvalue.Value) bool {
	recordDir, found := parserkit.Beside(artifact)
	if !found {
		return false
	}
	org, found := orgDir(artifact, recordDir)
	if !found {
		return false
	}
	sessionID := record.Get("sessionId").Text()
	if sessionID == "" {
		// The record's name ends in .json in some ASCII case (recordPattern).
		name := filepath.Base(artifact.Rel)
		sessionID = name[:len(name)-len(".json")]
	}
	var names []string
	if _, named := parserkit.Component(sessionID); named {
		names = append(names, sessionID)
	}
	if longName.MatchString(sessionID) {
		names = append(names, sessionID[len("local_"):len("local_")+8])
	}
	for _, path := range slices.Compact([]string{recordDir, org}) {
		directory, ok := parserkit.DirectoryAt(artifact, path)
		if !ok {
			continue
		}
		for _, name := range names {
			if p.sessionDirHolds(artifact, directory, name) {
				return true
			}
		}
	}
	cliID, named := parserkit.Component(record.Get("cliSessionId").Text())
	if !named {
		return false
	}
	if staged, ok := parserkit.Under(artifact, org, "imported-staging", cliID+".jsonl"); ok && parserkit.RegularFile(staged) {
		return true
	}
	claude, claudeFound := artifact.Home.PathOf(".claude")
	_, claudeIsDirectory := parserkit.DirectoryAt(artifact, claude)
	projects, projectsFound := artifact.Home.PathOf(".claude/projects")
	return claudeFound && projectsFound && claudeIsDirectory &&
		p.transcriptHeld(artifact, projects, cliID+".jsonl")
}
