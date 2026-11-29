package opencode

import (
	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/textlines"
)

// treeIndex holds what the legacy tree files of one home share, each read
// once: every message file of a session looks at its directory's listing
// and at the session's file, so reading them per message file would cost
// the square of a session's length. The side files read are kept by the
// entry they open, so sessions naming one file in several spellings the
// disk opens alike read it once; looks holds the entry of each side file
// path looked at, nil when the look failed.
type treeIndex struct {
	messages     map[string][]string
	projects     map[string]*parserkit.ChildListings
	sessions     map[sessionKey]jsonvalue.Value
	projectPaths map[projectKey]string
	projectFiles map[parserkit.EntryKey]*sideRead
	quietSides   map[parserkit.EntryKey]jsonvalue.Value
	looks        map[string]*parserkit.EntryKey
	// partsShown holds the message file that first showed each part
	// directory, by the directory's entry, since a message id names one
	// directory of parts.
	partsShown map[parserkit.EntryKey]shownBy
}

// shownBy is the message file that showed a part directory: its path on
// disk, which tells it from a later file, and its source path, which a
// later file's problem row names.
type shownBy struct {
	disk, original string
}

// sideRead is a side file read once: its decoded value, the error saying
// why it is not an object, and the problems reading it added.
type sideRead struct {
	value    jsonvalue.Value
	err      error
	problems parserkit.Problems
}

// projectKey names a session looked up under one tree root and layout.
type projectKey struct {
	root, sessionID string
	old             bool
}

// sessionKey names a session looked up under one session directory.
type sessionKey struct {
	directory, sessionID string
}

// newTreeIndex returns an empty index.
func newTreeIndex() *treeIndex {
	return &treeIndex{messages: map[string][]string{}, projects: map[string]*parserkit.ChildListings{},
		sessions: map[sessionKey]jsonvalue.Value{}, projectPaths: map[projectKey]string{},
		projectFiles: map[parserkit.EntryKey]*sideRead{}, quietSides: map[parserkit.EntryKey]jsonvalue.Value{},
		looks: map[string]*parserkit.EntryKey{}, partsShown: map[parserkit.EntryKey]shownBy{}}
}

// messageNames returns the sorted JSON file names of a message directory,
// listed on first use.
func (x *treeIndex) messageNames(artifact *input.Artifact, directory string, work parserkit.Work) []string {
	names, ok := x.messages[directory]
	if !ok {
		work.Add("directory listings", 1)
		if listed, found := parserkit.DirectoryAt(artifact, directory); found {
			names = children(listed)
		}
		x.messages[directory] = names
	}
	return names
}

// listProjects lists the project directories of a session directory and
// each of them once, their file names filed in any ASCII case; one that
// could not be read holds no session file.
func listProjects(artifact *input.Artifact, directory string, work parserkit.Work) *parserkit.ChildListings {
	sessions, _ := parserkit.DirectoryAt(artifact, directory)
	return parserkit.ListChildren(sessions, subdirectories(directory), textlines.LowerASCII, work,
		"project directory listings")
}

// session returns the session file <project>/<id>.json under the session
// directory, from the first project directory in name order where it is a
// regular file that decodes, or null, looked up on first use. A file
// spelled exactly as the id is taken before one in another ASCII case,
// across all project directories, since ids differing in case are distinct
// sessions; only when no project directory holds the exact spelling is
// another case looked for. A project directory that could not be listed is
// not looked in: the lookups stay quiet, as the session file's own
// problems are reported where it is parsed.
func (x *treeIndex) session(artifact *input.Artifact, directory, sessionID string, work parserkit.Work,
) jsonvalue.Value {
	key := sessionKey{directory: directory, sessionID: sessionID}
	if found, ok := x.sessions[key]; ok {
		return found
	}
	files, ok := x.projects[directory]
	if !ok {
		work.Add("directory listings", 1)
		files = listProjects(artifact, directory, work)
		x.projects[directory] = files
	}
	session := jsonvalue.NewNull()
	name := sessionID + ".json"
	places := files.HoldersExactly(name)
	if len(places) == 0 {
		places = files.Holders(name)
	}
	for _, place := range places {
		work.Add("session file candidates", 1)
		candidate, ok := files.Directory(place).Child(name)
		if !ok {
			continue
		}
		if decoded, ok := quietObject(nil, candidate, true); ok {
			session = decoded
			break
		}
	}
	x.sessions[key] = session
	return session
}

// sideEntry returns the entry of the side file at path, the key of what is
// read from it once, or false when the path cannot be reached or looked
// at: such a file is neither a regular file nor readable, so it gives
// null. A path is looked at once for the home however many sessions name
// it.
func (x *treeIndex) sideEntry(path string, found bool, work parserkit.Work) (parserkit.EntryKey, bool) {
	if !found {
		return parserkit.EntryKey{}, false
	}
	entry, looked := x.looks[path]
	if !looked {
		if _, err := osfile.Lstat(path); err != nil {
			work.Add("failed side looks", 1)
		} else {
			key := parserkit.KeyOf(path)
			entry = &key
		}
		x.looks[path] = entry
	}
	if entry == nil {
		return parserkit.EntryKey{}, false
	}
	return *entry, true
}

// projectFile returns the project file at path decoded as an object, with
// an error saying why it is not one, or null when it is not a regular file
// (parserkit.ReadText). It is read once for the home, whatever spelling
// opens it (sideEntry); the problems of that read are added for each
// lookup.
func (x *treeIndex) projectFile(path string, found bool, problems *parserkit.Problems,
	work parserkit.Work) (jsonvalue.Value, error) {
	key, looked := x.sideEntry(path, found, work)
	if !looked {
		return jsonvalue.NewNull(), nil
	}
	held, ok := x.projectFiles[key]
	if !ok {
		work.Add("project file reads", 1)
		held = &sideRead{}
		if text, read := parserkit.ReadText(path, &held.problems); read {
			held.value, held.err = decodeText(nil, text)
		}
		x.projectFiles[key] = held
	}
	*problems = append(*problems, held.problems...)
	return held.value, held.err
}

// quietSide returns the side file at path decoded as an object as
// quietObject does, null when it is not one, read once for the home,
// whatever spelling opens it (sideEntry).
func (x *treeIndex) quietSide(path string, found bool, work parserkit.Work) jsonvalue.Value {
	key, looked := x.sideEntry(path, found, work)
	if !looked {
		return jsonvalue.NewNull()
	}
	value, ok := x.quietSides[key]
	if !ok {
		work.Add("quiet side reads", 1)
		value, _ = quietObject(nil, path, true)
		x.quietSides[key] = value
	}
	return value
}
