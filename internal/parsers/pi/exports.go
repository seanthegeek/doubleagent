package pi

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/textlines"
	"github.com/seanthegeek/doubleagent/internal/timeline"
	"github.com/seanthegeek/doubleagent/internal/timeutil"
)

// The element of export-html/template.html that holds the session data as
// base64.
const (
	sessionDataOpen  = `<script id="session-data" type="application/json">`
	sessionDataClose = "</script>"
)

// decodeBase64 decodes standard base64 with its padding and nothing else:
// a line break inside the text is an error, though the decoder would skip
// it, so that only what pi writes is read.
func decodeBase64(text []byte) ([]byte, error) {
	if found := bytes.IndexAny(text, "\r\n"); found >= 0 {
		return nil, fmt.Errorf("invalid base64 data at byte %d", found)
	}
	decoded, err := base64.StdEncoding.DecodeString(string(text))
	if err != nil {
		var corrupt base64.CorruptInputError
		if errors.As(err, &corrupt) {
			return nil, fmt.Errorf("invalid base64 data at byte %d", int64(corrupt))
		}
		return nil, err
	}
	return decoded, nil
}

// The reasons an HTML export's session data cannot be read.
var (
	errNoSessionData = errors.New("holds no session data")
	errNoClosingTag  = errors.New("session data has no closing tag")
	errNotUTF8       = errors.New("session data is not JSON (not UTF-8 text)")
	errNotObject     = errors.New("session data is not a JSON object")
	errNoHeader      = errors.New("session data has no session header")
)

// htmlSessionData returns the session data an HTML export embeds, or the
// error that says why it could not be read: the base64 text of the
// session-data element, UTF-8 JSON once decoded, an object.
func htmlSessionData(artifact *input.Artifact, data []byte) (jsonvalue.Value, error) {
	start := bytes.Index(data, []byte(sessionDataOpen))
	if start < 0 {
		return jsonvalue.NewNull(), errNoSessionData
	}
	start += len(sessionDataOpen)
	end := bytes.Index(data[start:], []byte(sessionDataClose))
	if end < 0 {
		return jsonvalue.NewNull(), errNoClosingTag
	}
	decoded, err := decodeBase64(bytes.Trim(data[start:start+end], textlines.JSONSpace))
	if err != nil {
		return jsonvalue.NewNull(), fmt.Errorf("session data is not base64 (%w)", err)
	}
	if !utf8.Valid(decoded) {
		return jsonvalue.NewNull(), errNotUTF8
	}
	value, err := parserkit.DecodeJSON(artifact, string(decoded))
	if err != nil {
		return jsonvalue.NewNull(), fmt.Errorf("session data is not JSON (%w)", err)
	}
	if !value.IsObject() {
		return jsonvalue.NewNull(), errNotObject
	}
	return value, nil
}

// copyRows emits the entry rows of an export's session, as copies of its
// session file's. No `model:` row is given: its place depends on which
// entries a branch holds, and the session file gives it; each row keeps
// its model.
func (p *Parser) copyRows(artifact *input.Artifact, session *Session, options parserkit.Options,
	emit parserkit.Emit) {
	header := session.Header
	sessionID, cwd := parserkit.Text(header.Get("id")), parserkit.Text(header.Get("cwd"))
	entryRows(p.Base, artifact, session, options, sessionID, cwd, nil, func(row timeline.Row) {
		if !(row.TurnType == timeline.TurnSystem && strings.HasPrefix(row.Text, "model: ")) {
			emit(row)
		}
	})
}

// parseHTMLExport emits an HTML export's `session exported:` row, its
// header's start row and the rows of every entry of every branch. A row's
// source line is the entry's 1-based position in the embedded entries.
func (p *Parser) parseHTMLExport(artifact *input.Artifact, options parserkit.Options, emit parserkit.Emit) {
	var problems parserkit.Problems
	data, ok := parserkit.FileBytes(artifact.DiskPath, &problems)
	if !ok {
		parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, "", ""))
		return
	}
	sessionData, failure := htmlSessionData(artifact, data)
	header := sessionData.Get("header")
	if failure == nil && !(header.IsObject() && parserkit.IsText(header.Get("type"), "session")) {
		failure = errNoHeader
	}
	if failure != nil {
		problems.Add(0, artifact.Rel+" "+failure.Error())
		parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, "", ""))
		return
	}
	session := &Session{Header: header, Problems: problems}
	entries := sessionData.Get("entries")
	if !entries.IsArray() {
		session.Problems.Add(0, artifact.Rel+" session data has no entries array")
	}
	for i, record := range entries.Items() {
		if record.IsObject() {
			session.Entries = append(session.Entries, Entry{Line: i + 1, Record: record})
		} else {
			session.Problems.AddRaw(i+1, parserkit.NotObjectRecord(i+1), parserkit.JSONText(record))
		}
	}
	sessionID, cwd := parserkit.Text(header.Get("id")), parserkit.Text(header.Get("cwd"))
	emit(p.systemRow(artifact, 0, parserkit.FileMtime(artifact), sessionID, cwd,
		"session exported: HTML /export of session "+sessionID+", "+strconv.Itoa(len(session.Entries))+
			" entries of every branch, leaf "+parserkit.SettingOrDash(sessionData.Get("leafId"))+
			" (from "+artifact.Rel+", file mtime)"))
	emit(p.systemRow(artifact, 0, timeutil.FromValue(header.Get("timestamp")), sessionID, cwd,
		sessionStartText(header, parserkit.Text(header.Get("parentSession")))))
	p.copyRows(artifact, session, options, emit)
	parserkit.EmitAll(emit, p.ErrorRows(artifact, session.Problems, sessionID, cwd))
}

// parseJSONLExport emits a JSONL export's `session exported:` row and the
// rows of its branch. Its header's timestamp is the export time, so it
// gives no `session start:` row.
func (p *Parser) parseJSONLExport(artifact *input.Artifact, options parserkit.Options, emit parserkit.Emit) {
	session := ReadSession(artifact.DiskPath)
	if !session.HasHeader() {
		parserkit.EmitAll(emit, p.ErrorRows(artifact, session.headerless(artifact.Rel), "", ""))
		return
	}
	header := session.Header
	sessionID, cwd := parserkit.Text(header.Get("id")), parserkit.Text(header.Get("cwd"))
	emit(p.systemRow(artifact, session.HeaderLine, timeutil.FromValue(header.Get("timestamp")),
		sessionID, cwd, "session exported: JSONL /export of the current branch of session "+sessionID+
			", "+strconv.Itoa(len(session.Entries))+" entries (from "+artifact.Rel+", header timestamp)"))
	p.copyRows(artifact, session, options, emit)
	parserkit.EmitAll(emit, p.ErrorRows(artifact, session.Problems, sessionID, cwd))
}

// bugCrashRows emits one `crash:` row per crash record of a bug report's
// diagnostics, at the record's own time.
func (p *Parser) bugCrashRows(artifact *input.Artifact, crashes []jsonvalue.Value, source string,
	emit parserkit.Emit) {
	for _, record := range crashes {
		text, crashSession := p.crashText(record, source)
		emit(p.systemRow(artifact, 0, timeutil.FromValue(record.Get("timestamp")), crashSession,
			parserkit.Text(record.Get("cwd")), text))
	}
}

// either returns first when it is not empty (jsonvalue.Value.IsEmpty),
// else second.
func either(first, second jsonvalue.Value) jsonvalue.Value {
	if !first.IsEmpty() {
		return first
	}
	return second
}

// bugJSONMember returns a JSON member of a bug report zip as an object,
// null when the member is absent; a member that is not a UTF-8 JSON object
// adds a problem and gives null.
func bugJSONMember(artifact *input.Artifact, rel string, members map[string][]byte, name string,
	problems *parserkit.Problems) jsonvalue.Value {
	data, ok := members[name]
	if !ok {
		return jsonvalue.NewNull()
	}
	if utf8.Valid(data) {
		if value, err := parserkit.DecodeJSON(artifact, string(data)); err == nil && value.IsObject() {
			return value
		}
	}
	problems.Add(0, rel+" member "+name+" is not a JSON object")
	return jsonvalue.NewNull()
}

// bugReportRowText returns the `bug report:` row text of a zip's
// report.json and diagnostics.json: a first line naming the report
// (reportID), its session and environment, then one line per failed
// assistant turn. The hint and the redacted settings are not written. A
// diagnostics assistant that is not an array adds a problem.
func bugReportRowText(report, diagnostics jsonvalue.Value, reportID, source string, problems *parserkit.Problems) string {
	dash := parserkit.SettingOrDash
	session, environment, model := report.Get("session"), report.Get("environment"), report.Get("model")
	var text strings.Builder
	text.WriteString("bug report: " + reportID +
		" session=" + dash(either(session.Get("id"), diagnostics.Get("sessionId"))) +
		" transcript=" + dash(session.Get("included")) + " summary=" + dash(session.Get("summaryIncluded")) +
		" messages=" + dash(session.Get("messageCount")) + " entries=" + dash(diagnostics.Get("entryCount")) +
		" version=" + dash(environment.Get("version")) +
		" platform=" + dash(environment.Get("platform")) + "/" + dash(environment.Get("arch")) +
		" model=" + dash(model.Get("provider")) + "/" + dash(model.Get("id")) + " " + source)
	for _, turn := range parserkit.EntriesOfKind(diagnostics.Get("assistant"), "diagnostics.assistant", jsonvalue.Object, 0,
		problems) {
		text.WriteString("\nfailed assistant turn " + dash(turn.Get("entryId")) + " at " +
			dash(turn.Get("timestamp")) + ": stopReason=" + dash(turn.Get("stopReason")) + " " +
			dash(turn.Get("errorMessage")))
	}
	return text.String()
}

// parseBugZip emits a bug report zip's `bug report:` row, its crash and
// summary rows and its session's rows, which carry that member's line
// numbers. A diagnostics crashes or assistant that is not an array adds a
// problem.
func (p *Parser) parseBugZip(artifact *input.Artifact, options parserkit.Options, emit parserkit.Emit) {
	var problems parserkit.Problems
	members := bugZipMembers(artifact, &problems)
	report := bugJSONMember(artifact, artifact.Rel, members, "report.json", &problems)
	diagnostics := bugJSONMember(artifact, artifact.Rel, members, "diagnostics.json", &problems)
	reportSession := report.Get("session")
	sessionID := parserkit.Text(either(reportSession.Get("id"), diagnostics.Get("sessionId")))
	cwd := parserkit.Text(reportSession.Get("cwd"))
	created := timeutil.FromValue(report.Get("createdAt"))
	source := func(member, what string) string {
		return "(from " + artifact.Rel + " " + member + ", " + what + ")"
	}
	carried := parserkit.NewCarried(artifact)
	reportID := carried.Cut("bug report id", parserkit.SettingOrDash(report.Get("id")))
	if report.Len() > 0 || diagnostics.Len() > 0 {
		emit(p.systemRow(artifact, 0, created, sessionID, cwd,
			bugReportRowText(report, diagnostics, reportID, source("report.json", "createdAt"), &problems)))
	}
	p.bugCrashRows(artifact, parserkit.ListOfKind(diagnostics.Get("crashes"), "diagnostics.crashes", jsonvalue.Object, 0,
		&problems),
		source("diagnostics.json", "record timestamp"), emit)
	if summary, ok := members["summary.md"]; ok {
		emit(p.systemRow(artifact, 0, created, sessionID, cwd, "bug report summary: "+
			reportID+" "+source("summary.md", "report.json createdAt")+
			"\n"+textlines.ValidUTF8(summary)))
	}
	if data, ok := members["session.jsonl"]; ok {
		session := readSessionBytes(data)
		if session.HasHeader() {
			if identifier := session.Header.Get("id"); !identifier.IsEmpty() {
				sessionID = identifier.Text()
			}
			if path := session.Header.Get("cwd"); !path.IsEmpty() {
				cwd = path.Text()
			}
			p.copyRows(artifact, session, options, emit)
		}
		problems = append(problems, session.headerless(artifact.Rel+" member session.jsonl")...)
	}
	carried.Report(0, &problems)
	parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, sessionID, cwd))
}
