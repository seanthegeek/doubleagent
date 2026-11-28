package copilotcli

import (
	"cmp"
	"os"
	"strings"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/textlines"
	"github.com/seanthegeek/doubleagent/internal/timeline"
	"github.com/seanthegeek/doubleagent/internal/timeutil"
)

// readFlatYAML returns the top-level "key: value" scalars of a YAML file:
// null and ~ are empty and quoted values are unquoted. workspace.yaml holds
// only scalars, so a nested or multi-line value is skipped. This reads that
// one shape; it is not a YAML parser. A file that cannot be read gives
// nothing and its unreadable problem.
func readFlatYAML(path string, problems *parserkit.Problems) map[string]string {
	values := map[string]string{}
	data, ok := parserkit.FileBytes(path, problems)
	if !ok {
		return values
	}
	for _, line := range textlines.Split(textlines.ValidUTF8(data)) {
		if line == "" || strings.IndexByte(" \t#-", line[0]) >= 0 || !strings.Contains(line, ":") {
			continue
		}
		name, value, _ := strings.Cut(line, ":")
		name, value = strings.TrimRight(name, textlines.SpaceOrTab), strings.Trim(value, textlines.SpaceOrTab)
		switch {
		case value == "" || value == "null" || value == "~":
			values[name] = ""
		case strings.HasPrefix(value, `"`):
			if decoded, err := jsonvalue.DecodeString(value); err == nil {
				values[name] = decoded.Text()
			} else {
				values[name] = strings.Trim(value, `"`)
			}
		case len(value) > 1 && strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'"):
			values[name] = strings.ReplaceAll(value[1:len(value)-1], "''", "'")
		default:
			values[name] = value
		}
	}
	return values
}

// readJSON returns the parsed file, or null when it cannot be read or
// parsed. A file that cannot be read adds its unreadable problem.
func readJSON(artifact *input.Artifact, path string, problems *parserkit.Problems) jsonvalue.Value {
	data, ok := parserkit.FileBytes(path, problems)
	if !ok {
		return jsonvalue.NewNull()
	}
	value, err := parserkit.DecodeJSONBytes(artifact, data)
	if err != nil {
		return jsonvalue.NewNull()
	}
	return value
}

// sidebarFiles is the working directory of each session id the sidebar
// files of one Copilot home name, with those ids as the files spell them.
type sidebarFiles struct {
	cwd map[string]string
	ids parserkit.EvidenceIDs
}

// session returns the session id and working directory of a session
// directory's name: a name the files spell in other ASCII capitals takes
// their spelling (parserkit.EvidenceIDs), and one they do not name keeps
// the disk's and has no directory.
func (s sidebarFiles) session(name string) (string, string) {
	if spelled, ok := s.ids.Spelling(name); ok {
		return spelled, s.cwd[spelled]
	}
	return name, ""
}

// sidebarJoin returns the sidebar files of the Copilot home the artifact is
// in, empty when there are none. Links are not read.
func (p *Parser) sidebarJoin(artifact *input.Artifact) sidebarFiles {
	match := p.homePrefix.FindStringSubmatch(artifact.Rel)
	if match == nil {
		return sidebarFiles{}
	}
	directory, ok := artifact.Home.PathOf(match[1] + "/sidebar-sessions-state")
	if !ok {
		return sidebarFiles{}
	}
	if held, ok := p.sidebarCache[directory]; ok {
		return held
	}
	found := sidebarFiles{cwd: map[string]string{}}
	listed, ok := parserkit.DirectoryAt(artifact, directory)
	var entries []os.DirEntry
	if ok {
		entries, _ = parserkit.ReadDir(directory)
	}
	for _, entry := range entries {
		path, named := listed.Child(entry.Name())
		if !textlines.HasSuffixFoldASCII(entry.Name(), ".json") || !named || !parserkit.RegularFile(path) {
			continue
		}
		// Each sidebar file is also an artifact parseSidebar reports.
		document := readJSON(nil, path, &parserkit.Problems{})
		cwd, sessions := document.Get("cwd").Text(), document.Get("sessionIds")
		if cwd == "" || !sessions.IsArray() {
			continue
		}
		for _, session := range sessions.Items() {
			if _, set := found.cwd[session.Text()]; !set {
				found.cwd[session.Text()] = cwd
				found.ids.Add(session.Text())
			}
		}
	}
	p.sidebarCache[directory] = found
	return found
}

// directorySession returns the session id of a session directory's name
// (sidebarFiles.session) and the session's working directory from its
// workspace.yaml, else from the sidebar files. The session's directory lies
// levels above the artifact's own directory.
func (p *Parser) directorySession(artifact *input.Artifact, levels int, name string) (string, string) {
	sessionID, project := p.sidebarJoin(artifact).session(name)
	path, found := parserkit.Above(artifact, levels, "workspace.yaml")
	if found && parserkit.RegularFile(path) {
		// The file is also an artifact parseWorkspace reads in full and reports.
		if cwd := readFlatYAML(path, &parserkit.Problems{})["cwd"]; cwd != "" {
			return sessionID, cwd
		}
	}
	return sessionID, project
}

// parseWorkspace emits the rows of a session's workspace.yaml.
func (p *Parser) parseWorkspace(artifact *input.Artifact, name string, emit parserkit.Emit) {
	var problems parserkit.Problems
	metadata := readFlatYAML(artifact.DiskPath, &problems)
	sessionID, project := p.sidebarJoin(artifact).session(name)
	if len(problems) > 0 {
		parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, sessionID, ""))
		return
	}
	if metadata["id"] != "" {
		sessionID = metadata["id"]
		_, project = p.sidebarJoin(artifact).session(sessionID)
	}
	set := columns{timestamp: timeutil.FromText(metadata["created_at"]), sessionID: sessionID,
		project: cmp.Or(metadata["cwd"], project)}
	if metadata["name"] != "" {
		emit(p.row(artifact, 1, timeline.TurnSystem, "session name: "+metadata["name"], set))
	}
	emit(p.row(artifact, 1, timeline.TurnSystem, "session metadata: user_named="+
		cmp.Or(metadata["user_named"], "-")+" forks="+cmp.Or(metadata["fork_count"], "-")+" compactions="+
		cmp.Or(metadata["summary_count"], "-")+" client="+metadata["client_name"], set))
	// A session the app pre-created and never prompted (Copilot Desktop's pool
	// and probe sessions) has no events.jsonl; its cwd is the agent's, not a
	// project.
	events, found := parserkit.Beside(artifact, "events.jsonl")
	if _, err := osfile.Lstat(events); (!found || err != nil) && metadata["cwd"] != "" {
		emit(p.row(artifact, 1, timeline.TurnSystem, timeline.ScratchPrefix+" "+metadata["cwd"]+
			" (working directory of a session the app pre-created and never prompted: no events.jsonl)", set))
	}
	if metadata["mc_session_id"] != "" {
		set.timestamp = parserkit.FileMtime(artifact)
		emit(p.row(artifact, 1, timeline.TurnSystem, "session synced: remote session "+
			cmp.Or(metadata["mc_session_id"], "-")+" task "+cmp.Or(metadata["mc_task_id"], "-")+" last event "+
			cmp.Or(metadata["mc_last_event_id"], "-")+" remote_steerable="+cmp.Or(metadata["remote_steerable"], "-")+
			" (from workspace.yaml, file mtime)", set))
	}
}

// countText returns a count as text, "0" when empty.
func countText(value jsonvalue.Value) string {
	return cmp.Or(value.Text(), "0")
}

// parseSnapshots emits the rows of a session's rewind snapshot index; a
// snapshots that is not a JSON array is a problem. Every row, a problem row
// too, carries the session and its project.
func (p *Parser) parseSnapshots(artifact *input.Artifact, name string, emit parserkit.Emit) {
	sessionID, project := p.directorySession(artifact, 1, name)
	var wrong parserkit.Problems
	document := readJSON(artifact, artifact.DiskPath, &wrong)
	if len(wrong) == 0 && !document.IsObject() {
		wrong.Add(0, "rewind snapshot index is not a JSON object")
	}
	if len(wrong) > 0 {
		parserkit.EmitAll(emit, p.ErrorRows(artifact, wrong, sessionID, project))
		return
	}
	for i, snapshot := range parserkit.ArrayMember(document.Get("snapshots"), "snapshots", 0, &wrong) {
		number := i + 1
		set := columns{timestamp: timeutil.FromValue(snapshot.Get("timestamp")), sessionID: sessionID,
			project: project}
		if message := snapshot.Get("userMessage"); parserkit.Present(message) {
			emit(p.row(artifact, number, timeline.TurnUser, message.Text(), set))
		}
		var paths []string
		for _, entry := range snapshot.Get("files").Members() {
			if path := entry.Value.Get("path"); !path.IsEmpty() {
				paths = append(paths, path.Text())
			}
		}
		line := "rewind snapshot: " + countText(snapshot.Get("fileCount")) + " files +" +
			countText(snapshot.Get("linesAdded")) + " -" + countText(snapshot.Get("linesRemoved"))
		if len(paths) > 0 {
			line += ": " + strings.Join(paths, ", ")
		}
		emit(p.row(artifact, number, timeline.TurnSystem, line, set))
	}
	parserkit.EmitAll(emit, p.ErrorRows(artifact, wrong, sessionID, project))
}

// parseHistory emits one user row per prompt of command-history-state.json;
// a commandHistory that is not a JSON array is a problem.
func (p *Parser) parseHistory(artifact *input.Artifact, emit parserkit.Emit) {
	var problems parserkit.Problems
	document := readJSON(artifact, artifact.DiskPath, &problems)
	if len(problems) > 0 {
		parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, "", ""))
		return
	}
	if !document.IsObject() {
		emit(p.ProblemRow(artifact, "command history is not a JSON object"))
		return
	}
	var wrong parserkit.Problems
	for i, entry := range parserkit.EntriesOfKind(document.Get("commandHistory"), "commandHistory", jsonvalue.String, 0,
		&wrong) {
		if strings.TrimSpace(entry.StringValue()) != "" {
			emit(p.row(artifact, i+1, timeline.TurnUser, entry.StringValue(), columns{}))
		}
	}
	parserkit.EmitAll(emit, p.ErrorRows(artifact, wrong, "", ""))
}

// settingRow returns the "permission setting:" row of one standing grant.
func (p *Parser) settingRow(artifact *input.Artifact, timestamp, key string, value jsonvalue.Value,
	project string) timeline.Row {
	return p.row(artifact, 1, timeline.TurnSystem, "permission setting: "+key+"="+
		parserkit.SettingValue(value)+" (from "+artifact.Rel+", file mtime)",
		columns{timestamp: timestamp, project: project})
}

// parsePermissions emits one row per standing grant of
// permissions-config.json; a locations, location or grant list of the
// wrong kind is a problem.
func (p *Parser) parsePermissions(artifact *input.Artifact, emit parserkit.Emit) {
	var problems parserkit.Problems
	document := readJSON(artifact, artifact.DiskPath, &problems)
	if len(problems) > 0 {
		parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, "", ""))
		return
	}
	if !document.IsObject() {
		emit(p.ProblemRow(artifact, "permissions-config.json is not a JSON object"))
		return
	}
	timestamp := parserkit.FileMtime(artifact)
	var wrong parserkit.Problems
	carried := parserkit.NewCarried(artifact)
	for _, location := range parserkit.ObjectMember(document.Get("locations"), "locations", 0, &wrong) {
		member := "locations." + location.Key
		parserkit.ObjectMember(location.Value, member, 0, &wrong)
		// Each grant's row repeats its location's key.
		shown := "locations." + carried.Cut("locations key", location.Key)
		for _, key := range []string{"tool_approvals", "allowed_directories"} {
			for _, item := range parserkit.ArrayMember(location.Value.Get(key), member+"."+key, 0, &wrong) {
				emit(p.settingRow(artifact, timestamp, shown+"."+key, item, location.Key))
			}
		}
	}
	carried.Report(0, &wrong)
	parserkit.EmitAll(emit, p.ErrorRows(artifact, wrong, "", ""))
}

// parseSettings emits one row per allowed or denied URL of settings.json,
// which is JSON with comments; a list that
// is not a JSON array, or entries that are not strings, are a problem.
func (p *Parser) parseSettings(artifact *input.Artifact, emit parserkit.Emit) {
	var problems parserkit.Problems
	data, ok := parserkit.FileBytes(artifact.DiskPath, &problems)
	if !ok {
		parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, "", ""))
		return
	}
	document, err := parserkit.DecodeJSON(artifact, parserkit.StripJSONC(textlines.ValidUTF8(data)))
	if err != nil || !document.IsObject() {
		emit(p.ProblemRow(artifact, "settings.json is not a JSON object"))
		return
	}
	timestamp := parserkit.FileMtime(artifact)
	var wrong parserkit.Problems
	for _, key := range []string{"allowedUrls", "deniedUrls"} {
		for _, item := range parserkit.EntriesOfKind(document.Get(key), key, jsonvalue.String, 0, &wrong) {
			emit(p.settingRow(artifact, timestamp, key, item, ""))
		}
	}
	parserkit.EmitAll(emit, p.ErrorRows(artifact, wrong, "", ""))
}

// parseLog emits a "signed in:" row per sign-in line of a process log.
func (p *Parser) parseLog(artifact *input.Artifact, emit parserkit.Emit) {
	var problems parserkit.Problems
	data, ok := parserkit.FileBytes(artifact.DiskPath, &problems)
	if !ok {
		parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, "", ""))
		return
	}
	lines := textlines.Split(textlines.ValidUTF8(data))
	sessions := map[string]bool{}
	for _, line := range lines {
		if match := p.workspaceLine.FindStringSubmatch(line); match != nil {
			sessions[match[1]] = true
		}
	}
	sessionID := ""
	if len(sessions) == 1 {
		for only := range sessions {
			sessionID = only
		}
	}
	for i, line := range lines {
		match := p.signedIn.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		timestamp := ""
		if stamp := p.logTime.FindStringSubmatch(line); stamp != nil {
			timestamp = timeutil.FromText(stamp[1])
		}
		emit(p.row(artifact, i+1, timeline.TurnSystem, "signed in: "+match[1]+" as "+match[2],
			columns{timestamp: timestamp, sessionID: sessionID}))
	}
}

// parseSidebar emits the problem row of a sidebar file that cannot be
// read or is not a JSON object, else nothing: a sidebar file gives no rows
// of its own, since sidebarJoin reads it as a join, and one it cannot read
// is a join lost.
func (p *Parser) parseSidebar(artifact *input.Artifact, emit parserkit.Emit) {
	var problems parserkit.Problems
	document := readJSON(artifact, artifact.DiskPath, &problems)
	if len(problems) > 0 {
		parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, "", ""))
		return
	}
	if !document.IsObject() {
		emit(p.ProblemRow(artifact, "sidebar file is not a JSON object"))
	}
}
