package chatgptdesktop

import (
	"cmp"
	"errors"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/sqlitefile"
)

// The database's path relative to the home, and the table read.
const (
	databaseRel  = ".codex/sqlite/codex-dev.db"
	catalogTable = "local_thread_catalog"
)

// Parser reads the conversation list of the ChatGPT desktop app.
type Parser struct {
	parserkit.Base
}

// New returns the parser.
func New() *Parser {
	return &Parser{Base: parserkit.NewBase("chatgpt-desktop", "chatgpt-desktop")}
}

// ReadsAgents names codex-cli, the agent the catalog gives .codex to.
func (p *Parser) ReadsAgents() []string {
	return []string{"codex-cli"}
}

// Marks says the parser records synced sessions and sessions of remote
// origin.
func (p *Parser) Marks() parserkit.Marks {
	return parserkit.Marks{Sync: true, Origin: true}
}

// Kinds returns the app database.
func (p *Parser) Kinds() []parserkit.Kind {
	return []parserkit.Kind{parserkit.RelKind("app database", databaseRel)}
}

// Wants reports whether the artifact is .codex/sqlite/codex-dev.db.
func (p *Parser) Wants(artifact *input.Artifact) bool {
	return parserkit.WantsAny(p.Kinds(), artifact)
}

// readCatalog returns every row of the catalog table in rowid order, or an
// error whose text is the message of the problem row that replaces them.
func readCatalog(artifact *input.Artifact, path string) ([]sqlitefile.Row, error) {
	database, err := parserkit.OpenDatabase(artifact, path)
	if err != nil {
		return nil, parserkit.WrapDatabaseError(err)
	}
	defer database.Close()
	names, err := parserkit.TablesOf(database)
	if err != nil {
		return nil, parserkit.WrapDatabaseError(err)
	}
	if !names.Has(catalogTable) {
		return nil, errors.New("no " + catalogTable + " table")
	}
	table, err := database.Table(catalogTable)
	if err != nil {
		return nil, parserkit.WrapDatabaseError(err)
	}
	records, err := table.Select().OrderBy("rowid").All()
	if err != nil {
		return nil, parserkit.WrapDatabaseError(err)
	}
	return records, nil
}

// conversationRows emits the three rows of one conversation, the thread
// id in two of the texts passing through carried.
func (p *Parser) conversationRows(artifact *input.Artifact, record sqlitefile.Row, carried *parserkit.Carried,
	emit parserkit.Emit) {
	threadID := parserkit.NonEmptyColumn(record.Get("thread_id"))
	shownID := carried.Cut("thread_id", cmp.Or(threadID, "-"))
	created := parserkit.ColumnTime(record.Get("source_created_at"))
	updated := parserkit.ColumnTime(record.Get("source_updated_at"))
	texts := []string{
		"account conversation: " + parserkit.ColumnOrDash(record.Get("display_title")) +
			" origin=" + parserkit.ColumnOrDash(record.Get("conversation_origin")) +
			" created=" + cmp.Or(created, "-") + " updated=" + cmp.Or(updated, "-") +
			" host=" + parserkit.ColumnOrDash(record.Get("host_id")) +
			" (from " + databaseRel + " " + catalogTable + ")",
		"session origin: remote chatgpt.com conversation " + shownID +
			" (listed at sign-in; its transcript is server-side)",
		"session synced: chatgpt.com holds conversation " + shownID +
			", no local transcript",
	}
	for _, text := range texts {
		row := p.SystemRow(artifact, text)
		row.SessionID = threadID
		row.TimestampUTC = cmp.Or(updated, created)
		emit(row)
	}
}

// Parse emits three system rows per ChatGPT conversation of the table,
// then one problem row for the thread ids cut in their texts.
func (p *Parser) Parse(artifact *input.Artifact, _ parserkit.Options, emit parserkit.Emit) error {
	records, err := readCatalog(artifact, artifact.DiskPath)
	if err != nil {
		emit(p.ProblemRow(artifact, err.Error()))
		return nil
	}
	carried := parserkit.NewCarried(artifact)
	for _, record := range records {
		if parserkit.TextColumn(record.Get("source_kind")) == "chatgpt" {
			p.conversationRows(artifact, record, carried, emit)
		}
	}
	var problems parserkit.Problems
	carried.Report(0, &problems)
	parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, "", ""))
	return nil
}

// The interfaces the registry looks for, checked when the package builds.
var (
	_ parserkit.Parser      = (*Parser)(nil)
	_ parserkit.AgentReader = (*Parser)(nil)
	_ parserkit.Marker      = (*Parser)(nil)
)
