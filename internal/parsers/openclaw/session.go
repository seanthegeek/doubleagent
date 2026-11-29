package openclaw

import (
	"cmp"
	"strings"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/parsers/pi"
	"github.com/seanthegeek/doubleagent/internal/timeline"
	"github.com/seanthegeek/doubleagent/internal/timeutil"
)

// attachedRow is a row of a table read before the transcripts, waiting for
// its generation's session-start row; parent is the stored row of a
// repeated id the row is its own, nil for any other.
type attachedRow struct {
	line                   int
	timestamp, text, model string
	parent                 *timeline.Parent
}

// databaseState is what the passes over one agent database share: the rows
// to attach after a generation's session-start row, the transcript entry
// ids already given (for the exact joins of the full-text index and the
// pending inputs), and each generation's working directory.
type databaseState struct {
	attached map[string][]attachedRow
	// order lists the generations with attached rows, first attach first.
	order []string
	ids   map[[2]string]bool
	cwds  map[string]string
}

// newDatabaseState returns an empty state.
func newDatabaseState() *databaseState {
	return &databaseState{attached: map[string][]attachedRow{}, ids: map[[2]string]bool{},
		cwds: map[string]string{}}
}

// attach adds a row to a generation's waiting rows.
func (d *databaseState) attach(sessionID string, line int, timestamp, text, model string) {
	if _, ok := d.attached[sessionID]; !ok {
		d.order = append(d.order, sessionID)
	}
	d.attached[sessionID] = append(d.attached[sessionID], attachedRow{line, timestamp, text, model, nil})
}

// attachOwn adds a row of parent, with no model, to a generation's waiting
// rows; a nil parent adds a plain row.
func (d *databaseState) attachOwn(sessionID string, parent *timeline.Parent, line int, timestamp,
	text string) {
	d.attach(sessionID, line, timestamp, text, "")
	rows := d.attached[sessionID]
	rows[len(rows)-1].parent = parent
}

// pop returns and forgets a generation's waiting rows.
func (d *databaseState) pop(sessionID string) []attachedRow {
	rows := d.attached[sessionID]
	delete(d.attached, sessionID)
	return rows
}

// session is the state carried across one transcript's entries.
type session struct {
	sessionID string
	key       string
	extra     string
	model     string
	provider  string
	cwd       string
	// headerID is set when the header's id replaces the session id.
	headerID bool
	started  bool
	// seen is the model in use, for the `model:` rows.
	seen parserkit.Tracker
	// store is the agent database's shared state, nil for a file; the
	// session-start row takes the rows attached to its generation.
	store *databaseState
	// repeat is the group of a window id stored more than once, nil for
	// any other; while lent is set no entry has named a model, and the rows
	// whose model is the window's take it from the stored row the group
	// goes with.
	repeat *windowRepeat
	lent   bool
	// problems are those met in the session's rows, reported after them.
	problems parserkit.Problems
}

// newSession returns the state of a transcript of the given session id.
func newSession(sessionID string) *session {
	return &session{sessionID: sessionID, seen: parserkit.Tracker{}}
}

// writer emits the rows of one artifact's transcripts.
type writer struct {
	*Parser
	artifact *input.Artifact
	options  parserkit.Options
	emit     parserkit.Emit
}

// row returns a row of the session with the text compacted.
func (w *writer) row(current *session, line int, timestamp, turnType, text string) timeline.Row {
	row := w.BaseRow(w.artifact)
	row.SourceLine = line
	row.SessionID = current.sessionID
	row.ProjectPath = current.cwd
	row.TimestampUTC = timestamp
	row.TurnType = turnType
	row.Text = timeline.Compact(text)
	return row
}

// system emits a system row of the session with the given model.
func (w *writer) system(current *session, line int, timestamp, text, model string) {
	row := w.row(current, line, timestamp, timeline.TurnSystem, text)
	row.Model = model
	w.emit(row)
}

// emitLent emits row, a member of the session's window group taking its
// model when lent is set.
func (w *writer) emitLent(current *session, row timeline.Row, lent bool) {
	if lent {
		current.repeat.group.Member(&row, timeline.TakeModel)
	}
	w.emit(row)
}

// emitAttached emits a row attached to the session's generation, a row of
// its parent when it has one.
func (w *writer) emitAttached(current *session, attached attachedRow) {
	row := w.row(current, attached.line, attached.timestamp, timeline.TurnSystem, attached.text)
	row.Model = attached.model
	if attached.parent != nil {
		attached.parent.Row(&row, timeline.Always)
	}
	w.emit(row)
}

// report emits the `parser:` rows of the session's problems and empties
// the list.
func (w *writer) report(current *session) {
	parserkit.EmitAll(w.emit, w.ErrorRows(w.artifact, current.problems, current.sessionID, current.cwd))
	current.problems = nil
}

// start emits the session-start row, then a `model:` row when the window
// names the model, then the rows attached to the generation.
func (w *writer) start(current *session, line int, timestamp string, header jsonvalue.Value) {
	current.started = true
	if identifier := header.Get("id"); !identifier.IsEmpty() && (current.headerID || current.sessionID == "") {
		current.sessionID = identifier.Text()
	}
	if cwd := header.Get("cwd"); cwd.IsString() {
		current.cwd = cwd.StringValue()
	}
	parts := []string{"session start:"}
	if current.key != "" {
		parts = append(parts, "key="+current.key)
	}
	if current.extra != "" {
		parts = append(parts, current.extra)
	}
	if version, ok := header.Lookup("version"); ok && !version.IsNull() {
		parts = append(parts, "version="+version.Text())
	}
	if parent := header.Get("parentSession"); !parent.IsEmpty() {
		parts = append(parts, "parent_session="+parent.Text())
	}
	timestamp = cmp.Or(timestamp, timeutil.FromValue(header.Get("timestamp")))
	start := w.row(current, line, timestamp, timeline.TurnSystem, strings.Join(parts, " "))
	start.Model = current.model
	w.emitLent(current, start, current.repeat != nil)
	if text := pi.ModelText(current.seen, current.sessionID, current.model, current.provider, ""); text != "" {
		w.system(current, line, timestamp, text, current.model)
	}
	if current.store == nil {
		return
	}
	if _, ok := current.store.cwds[current.sessionID]; !ok {
		current.store.cwds[current.sessionID] = current.cwd
	}
	for _, attached := range current.store.pop(current.sessionID) {
		w.emitAttached(current, attached)
	}
}

// entryText returns the text of the system row of an entry that is neither
// a message nor a model change.
func entryText(entryType, record jsonvalue.Value) string {
	field := func(key string) string { return parserkit.Text(record.Get(key)) }
	switch {
	case parserkit.IsText(entryType, "thinking_level_change"):
		return "thinking level: " + field("thinkingLevel")
	case parserkit.IsText(entryType, "compaction"):
		var tokens []string
		for _, pair := range [][2]string{{"tokens_before", "tokensBefore"}, {"tokens_after", "tokensAfter"}} {
			if value, ok := record.Lookup(pair[1]); ok && !value.IsNull() {
				tokens = append(tokens, pair[0]+"="+value.Text())
			}
		}
		label := "compaction"
		if len(tokens) > 0 {
			label += " (" + strings.Join(tokens, " ") + ")"
		}
		return label + ": " + field("summary")
	case parserkit.IsText(entryType, "reset"):
		return "reset: " + field("reason")
	case parserkit.IsText(entryType, "branch_summary"):
		return "branch summary: " + field("summary")
	case parserkit.IsText(entryType, "custom"):
		return "custom " + field("customType") + ": " + parserkit.JSONText(record.Get("data"))
	case parserkit.IsText(entryType, "custom_message"):
		return "custom message " + field("customType") + ": " + parserkit.TextOf(record.Get("content"))
	case parserkit.IsText(entryType, "label"):
		return "label: " + field("label") + " (entry " + field("targetId") + ")"
	case parserkit.IsText(entryType, "session_info"):
		return "session name: " + field("name")
	}
	var rest []jsonvalue.Member
	for _, member := range record.Members() {
		switch member.Key {
		case "type", "id", "parentId", "timestamp":
		default:
			rest = append(rest, member)
		}
	}
	return cmp.Or(parserkit.Text(entryType), "entry") + ": " + parserkit.JSONText(jsonvalue.NewObject(rest...))
}

// entry emits the rows of one transcript entry. createdAt is the time of
// the database row that held it, "" for a file.
func (w *writer) entry(current *session, line int, record jsonvalue.Value, createdAt string) {
	entryType := record.Get("type")
	message := record.Get("message")
	if !message.IsObject() {
		message = jsonvalue.NewObject()
	}
	timestamp := cmp.Or(timeutil.FromValue(record.Get("timestamp")),
		timeutil.FromValue(message.Get("timestamp")), createdAt)
	if parserkit.IsText(entryType, "session") {
		w.start(current, line, timestamp, record)
		return
	}
	if !current.started {
		w.start(current, line, timestamp, jsonvalue.NewObject())
	}
	if identifier := record.Get("id"); current.store != nil && parserkit.Present(identifier) {
		current.store.ids[[2]string{current.sessionID, identifier.Text()}] = true
	}
	if parserkit.IsText(entryType, "message") {
		w.message(current, line, timestamp, record, message)
		return
	}
	if parserkit.IsText(entryType, "model_change") {
		current.model, current.lent = parserkit.Text(record.Get("modelId")), false
		text := pi.SwitchText(current.seen, current.sessionID, current.model, parserkit.Text(record.Get("provider")))
		if text != "" {
			w.system(current, line, timestamp, text, current.model)
		}
		return
	}
	w.system(current, line, timestamp, entryText(entryType, record), "")
}
