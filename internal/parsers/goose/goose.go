package goose

import (
	"regexp"
	"strings"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/textlines"
	"github.com/seanthegeek/doubleagent/internal/timeline"
	"github.com/seanthegeek/doubleagent/internal/timeutil"
)

// The directories a Goose path starts in.
const (
	dataDirectory   = `(?:\.local/share/goose|AppData/Roaming/Block/goose/data)`
	stateDirectory  = `(?:\.local/state/goose|AppData/Roaming/Block/goose/data)`
	configDirectory = `(?:\.config/goose|AppData/Roaming/Block/goose/config)`
)

// llmTolerance is the matching window of a request log's rows, in seconds:
// the log stamps each streamed chunk when it arrives, while sessions.db
// stamps the assembled message with the later of its first chunk's time and
// the session's newest stored message.
const llmTolerance = 600.0

// Parser reads Goose's session database, legacy sessions, request logs,
// histories and settings.
type Parser struct {
	parserkit.Base
	database, legacy, llm, history, permission, trust, schedule *parserkit.RelPattern
	gateway                                                     *regexp.Regexp
}

// New returns the parser.
func New() *Parser {
	return &Parser{
		Base:       parserkit.NewBase("goose", "goose"),
		database:   parserkit.MustRelPattern(`\A` + dataDirectory + `/sessions/sessions\.db\z`),
		legacy:     parserkit.MustRelPattern(`\A` + dataDirectory + `/sessions/([^/]+)\.jsonl\z`),
		llm:        parserkit.MustRelPattern(`\A` + stateDirectory + `/logs/llm_request\.[^/]+\.jsonl\z`),
		history:    parserkit.MustRelPattern(`\A(?:` + stateDirectory + `|\.config/goose)/history\.txt\z`),
		permission: parserkit.MustRelPattern(`\A` + configDirectory + `/permission\.yaml\z`),
		trust:      parserkit.MustRelPattern(`\A` + configDirectory + `/roaming_trust\.json\z`),
		schedule:   parserkit.MustRelPattern(`\A` + dataDirectory + `/schedule\.json\z`),
		// A gateway session's working directory,
		// <config>/gateway/<platform>/<user_id>; the end may follow a line feed.
		gateway: regexp.MustCompile(`[/\\]gateway[/\\]([^/\\]+)[/\\]([^/\\]+)[/\\]?\n?\z`),
	}
}

// Marks says the parser records sessions relayed through a gateway.
func (p *Parser) Marks() parserkit.Marks {
	return parserkit.Marks{Relay: true}
}

// Kinds returns the session database, the legacy sessions, the LLM
// request logs, the history, the permissions, the roaming trust and the
// schedule.
func (p *Parser) Kinds() []parserkit.Kind {
	return []parserkit.Kind{parserkit.PatternKind("sessions.db", p.database), parserkit.PatternKind("legacy session", p.legacy),
		parserkit.PatternKind("llm request log", p.llm), parserkit.PatternKind("history.txt", p.history),
		parserkit.PatternKind("permission.yaml", p.permission), parserkit.PatternKind("roaming_trust.json", p.trust),
		parserkit.PatternKind("schedule.json", p.schedule)}
}

// Wants reports whether the artifact is one of the files the parser reads.
func (p *Parser) Wants(artifact *input.Artifact) bool {
	return parserkit.WantsAny(p.Kinds(), artifact)
}

// Secondary reports whether the artifact is a prompt history or a request
// log, which repeat sessions.db.
func (p *Parser) Secondary(artifact *input.Artifact) bool {
	return p.history.MatchString(artifact.Rel) || p.llm.MatchString(artifact.Rel)
}

// SecondaryTolerance returns the request log's wider window, else the
// default one.
func (p *Parser) SecondaryTolerance(artifact *input.Artifact) float64 {
	if p.llm.MatchString(artifact.Rel) {
		return llmTolerance
	}
	return parserkit.DefaultTolerance
}

// row returns a row of the artifact with its attribution.
func (p *Parser) row(artifact *input.Artifact, line int, sessionID, projectPath, model,
	timestamp string) timeline.Row {
	row := p.BaseRow(artifact)
	row.SourceLine = line
	row.SessionID = sessionID
	row.ProjectPath = projectPath
	row.Model = model
	row.TimestampUTC = timestamp
	return row
}

// unescapeHistory undoes the backslash escapes of a "#V2" history line: \n
// is a line feed and a backslash takes the character after it as it is.
func unescapeHistory(line string) string {
	var out strings.Builder
	for i := 0; i < len(line); i++ {
		if line[i] == '\\' && i+1 < len(line) {
			i++
			if line[i] == 'n' {
				out.WriteByte('\n')
				continue
			}
		}
		out.WriteByte(line[i])
	}
	return out.String()
}

// parseHistory emits one user row per line of a prompt history.
func (p *Parser) parseHistory(artifact *input.Artifact, emit parserkit.Emit) {
	var problems parserkit.Problems
	for number, raw := range parserkit.Lines(artifact.DiskPath, &problems) {
		line := strings.TrimRight(textlines.ValidUTF8(raw), "\r\n")
		if line == "" || number == 1 && strings.HasPrefix(line, "#V") {
			continue
		}
		row := p.row(artifact, number, "", "", "", "")
		row.TurnType = timeline.TurnUser
		row.Text = timeline.Compact(unescapeHistory(line))
		emit(row)
	}
	parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, "", ""))
}

// epochJSON returns a decoded created time: a number above
// millisecondsAbove as epochNumber reads it, any other value as timeutil
// reads it.
func epochJSON(value jsonvalue.Value) string {
	if number, ok := value.Float(); ok && number > millisecondsAbove {
		return epochNumber(number)
	}
	return timeutil.FromValue(value)
}

// userVisible reports whether a message's metadata leaves it visible: only
// a userVisible of JSON false hides it.
func userVisible(metadata jsonvalue.Value) bool {
	flag, isBool := metadata.Get("userVisible").Bool()
	return !metadata.IsObject() || !isBool || flag
}

// parseLegacy emits the rows of a legacy session file: a header line
// gives the session start, every other line a message's blocks; a content
// that is neither text nor an array adds a problem.
func (p *Parser) parseLegacy(artifact *input.Artifact, options parserkit.Options, emit parserkit.Emit) {
	var problems parserkit.Problems
	sessionID := p.legacy.FindStringSubmatch(artifact.Rel)[1]
	projectPath := ""
	reader := &blockReader{parser: p, artifact: artifact, options: options,
		toolNames: map[string]string{}}
	for number, record := range parserkit.JSONLines(artifact.DiskPath, &problems) {
		if !record.Has("role") && !record.Has("content") {
			if recorded := parserkit.Text(record.Get("id")); recorded != "" {
				sessionID = recorded
			}
			projectPath = parserkit.Text(record.Get("working_dir"))
			count := ""
			if value, ok := record.Lookup("message_count"); ok {
				count = value.Text() + " messages"
			}
			row := p.row(artifact, number, sessionID, projectPath, "",
				timeutil.FromValue(record.Get("created_at")))
			row.TurnType = timeline.TurnSystem
			row.Text = timeline.Compact(parserkit.JoinNonEmpty(" | ", "session start (legacy)",
				parserkit.Text(record.Get("description")), count))
			emit(row)
			continue
		}
		if content := record.Get("content"); !content.IsString() {
			parserkit.ArrayMember(content, "content", number, &problems)
		}
		base := p.row(artifact, number, sessionID, projectPath, "", epochJSON(record.Get("created")))
		reader.blocks(base, parserkit.Text(record.Get("role")), record.Get("content"),
			userVisible(record.Get("metadata")), nil, &problems, emit)
	}
	parserkit.EmitAll(emit, p.ErrorRows(artifact, problems, sessionID, projectPath))
}

// Parse emits the rows of one file.
func (p *Parser) Parse(artifact *input.Artifact, options parserkit.Options, emit parserkit.Emit) error {
	switch rel := artifact.Rel; {
	case p.database.MatchString(rel):
		p.parseDatabase(artifact, options, emit)
	case p.legacy.MatchString(rel):
		p.parseLegacy(artifact, options, emit)
	case p.llm.MatchString(rel):
		p.parseLLMLog(artifact, options, emit)
	case p.permission.MatchString(rel):
		p.parsePermissionYAML(artifact, emit)
	case p.trust.MatchString(rel):
		p.parseRoamingTrust(artifact, emit)
	case p.schedule.MatchString(rel):
		p.parseSchedule(artifact, emit)
	default:
		p.parseHistory(artifact, emit)
	}
	return nil
}

// systemCopy returns a system row with base's attribution, time and model,
// no tool, and the text as it is.
func systemCopy(base timeline.Row, text string) timeline.Row {
	base.TurnType = timeline.TurnSystem
	base.ToolName, base.ToolUseID = "", ""
	base.Text = text
	return base
}

// modelName returns "<provider>/<name>", or the name alone when the
// provider is unknown.
func modelName(provider, name string) string {
	if provider != "" && name != "" {
		return provider + "/" + name
	}
	return name
}

// millisecondsAbove is the created time above which Goose reads the number
// as milliseconds, since some clients write them; timeutil's own threshold
// is 1e11.
const millisecondsAbove = 10_000_000_000

// epochNumber returns a created timestamp in seconds, or in milliseconds
// above millisecondsAbove, as a timeline time.
func epochNumber(value float64) string {
	if value > millisecondsAbove {
		return timeutil.FromEpoch(value / 1000.0)
	}
	return timeutil.FromEpoch(value)
}

// The interfaces the registry looks for, checked when the package builds.
var (
	_ parserkit.Parser          = (*Parser)(nil)
	_ parserkit.SecondaryReader = (*Parser)(nil)
	_ parserkit.ToleranceSetter = (*Parser)(nil)
	_ parserkit.Marker          = (*Parser)(nil)
)
