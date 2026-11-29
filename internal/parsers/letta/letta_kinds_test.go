package letta

import (
	"path/filepath"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

// parseRows writes text at rel under a new home, the project /srv/proj when
// inProject is set, and returns the rows the parser gives it.
func parseRows(t *testing.T, rel, text string, inProject bool) []timeline.Row {
	t.Helper()
	home := t.TempDir()
	path := filepath.Join(home, filepath.FromSlash(rel))
	if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := osfile.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	artifact := &input.Artifact{DiskPath: path, Original: "/h/" + rel, Rel: rel, Agent: "letta",
		Home: &input.Home{DiskPath: home, Original: "/srv/proj", Project: inProject}, Manifest: jsonvalue.NewNull()}
	var rows []timeline.Row
	if err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) { rows = append(rows, row) }); err != nil {
		t.Fatal(err)
	}
	return rows
}

// parseFile writes text at rel under a new home and returns the texts of
// the rows the parser gives it.
func parseFile(t *testing.T, rel, text string) []string {
	t.Helper()
	var texts []string
	for _, row := range parseRows(t, rel, text, false) {
		texts = append(texts, row.Text)
	}
	return texts
}

// countOf returns how many of the rows have exactly the given text.
func countOf(rows []string, text string) int {
	total := 0
	for _, row := range rows {
		if row == text {
			total++
		}
	}
	return total
}

// checkKind parses a file built around each value of a member and checks
// that the problem row appears once for a string, a number and a value of
// the other container kind, and not for null, an empty value or an absent
// member. The empty value is empty, given by the caller.
func checkKind(t *testing.T, rel, member string, kind jsonvalue.Kind, other, empty string, build func(value string) string) {
	t.Helper()
	problem := parserkit.ProblemPrefix + parserkit.WrongKind(member, kind)
	tests := []struct {
		name, json string
		want       int
	}{
		{"a string", `"oops"`, 1}, {"a number", `7`, 1}, {"the other kind", other, 1},
		{"null", `null`, 0}, {"empty", empty, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := countOf(parseFile(t, rel, build(test.json)), problem); got != test.want {
				t.Errorf("%d rows %q, want %d", got, problem, test.want)
			}
		})
	}
	t.Run("absent", func(t *testing.T) {
		if got := countOf(parseFile(t, rel, build("")), problem); got != 0 {
			t.Errorf("%d rows %q, want none", got, problem)
		}
	})
}

// member returns the JSON member `"name": value`, or nothing for no value,
// with a trailing comma.
func member(name, value string) string {
	if value == "" {
		return ""
	}
	return `"` + name + `": ` + value + `, `
}

func TestASettingsMemberThatIsNotAnObjectIsReported(t *testing.T) {
	for _, name := range []string{"sessionsByServer", "permissions", "env"} {
		t.Run(name, func(t *testing.T) {
			checkKind(t, ".letta/settings.json", name, jsonvalue.Object, `[1]`, `{}`,
				func(value string) string { return `{` + member(name, value) + `"x": 1}` })
		})
	}
}

func TestACronsTasksThatIsNotAnArrayIsReported(t *testing.T) {
	checkKind(t, ".letta/crons.json", "tasks", jsonvalue.Array, `{"id": "a"}`, `[]`,
		func(value string) string { return `{` + member("tasks", value) + `"x": 1}` })
}

func TestAnInterruptedTurnsResultsThatIsNotAnArrayIsReported(t *testing.T) {
	checkKind(t, ".letta/listener-state/0123456789abcdef01234567/a_c.json", "results", jsonvalue.Array,
		`{"tool_call_id": "a"}`, `[]`,
		func(value string) string { return `{` + member("results", value) + `"agentId": "a"}` })
}

func TestEntriesThatAreNotObjectsAreReportedOncePerList(t *testing.T) {
	tests := []struct {
		name, rel, text, want string
	}{
		{"routes", ".letta/channels/telegram/routing.json", `{"routes": [{"chatId": "1"}, 7]}`,
			"parser: routes holds 1 entry that is not a JSON object"},
		{"tasks", ".letta/crons.json", `{"tasks": [{"id": "a"}, "x", 7]}`,
			"parser: tasks holds 2 entries that are not JSON objects"},
		{"results", ".letta/listener-state/0123456789abcdef01234567/a_c.json",
			`{"agentId": "a", "results": [{"tool_call_id": "a"}, 7]}`,
			"parser: results holds 1 entry that is not a JSON object"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := countOf(parseFile(t, test.rel, test.text), test.want); got != 1 {
				t.Errorf("%q given %d times, want once", test.want, got)
			}
		})
	}
}

func TestAProblemRowHasNoTimeAndNoLineAndComesLast(t *testing.T) {
	const listener = ".letta/listener-state/0123456789abcdef01234567/a_c.json"
	tests := []struct {
		name, rel, text, want, session, project string
	}{
		{"a project's settings file", ".letta/settings.local.json", `{"env": 7}`,
			"parser: env is not a JSON object", "", "/srv/proj"},
		{"a settings file that is not an object", ".letta/settings.json", `[1]`,
			"parser: .letta/settings.json is not a JSON object", "", ""},
		{"a settings member", ".letta/settings.json", `{"permissions": 7, "env": {"LETTA_HOME": "/x"}}`,
			"parser: permissions is not a JSON object", "", ""},
		{"a routing file without routes", ".letta/channels/telegram/routing.json", `{"x": 1}`,
			"parser: .letta/channels/telegram/routing.json is not a JSON object with a routes list", "", ""},
		{"a route", ".letta/channels/telegram/routing.json", `{"routes": [7, {"chatId": "1"}]}`,
			"parser: routes holds 1 entry that is not a JSON object", "", ""},
		{"a crons file that is not an object", ".letta/crons.json", `[1]`,
			"parser: .letta/crons.json is not a JSON object", "", ""},
		{"a task", ".letta/crons.json", `{"tasks": [7, {"id": "a"}]}`,
			"parser: tasks holds 1 entry that is not a JSON object", "", ""},
		{"an interrupted turn that is not an object", listener, `[1]`,
			"parser: " + listener + " is not a JSON object", "", ""},
		{"a result", listener, `{"conversationId": "c1", "workingDirectory": "/srv/proj", "results": 7}`,
			"parser: results is not a JSON array", "c1", "/srv/proj"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rows := parseRows(t, test.rel, test.text, test.project != "")
			last := rows[len(rows)-1]
			if last.Text != test.want || last.TimestampUTC != "" || last.SourceLine != 0 ||
				last.SessionID != test.session || last.ProjectPath != test.project {
				t.Errorf("last row %q at %q line %d session %q project %q, want %q with no time, line 0, "+
					"session %q project %q", last.Text, last.TimestampUTC, last.SourceLine, last.SessionID,
					last.ProjectPath, test.want, test.session, test.project)
			}
		})
	}
}

func TestAFileLedByAByteOrderMarkGivesItsRows(t *testing.T) {
	const bom = "\xef\xbb\xbf"
	tests := []struct {
		name, rel, text, want string
	}{
		{"settings", ".letta/settings.json", bom + `{"permissions": {"mode": "ask"}}`,
			"permission setting: permissions.mode=ask (from .letta/settings.json, file mtime)"},
		{"routing", ".letta/channels/telegram/routing.json", bom + `{"routes": [{"chatId": "1"}]}`,
			"session relayed: telegram chat 1 type - thread - account - agent - enabled=- outbound=- " +
				"detached=- updated=- (from .letta/channels/telegram/routing.json, file mtime)"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := parseFile(t, test.rel, test.text); len(got) != 1 || got[0] != test.want {
				t.Errorf("rows %q, want only %q", got, test.want)
			}
		})
	}
}
