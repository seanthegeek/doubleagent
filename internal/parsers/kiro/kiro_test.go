package kiro

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

// The rows of every file are checked by the golden output of the analysis
// commands (internal/analyze), over inputs that hold every parsed agent;
// these tests cover the salvage of a damaged conversation, the history
// escapes and the result text.

func TestSalvageKeepsTheEntriesBeforeTheDamage(t *testing.T) {
	tests := []struct {
		name      string
		text      string
		want      string
		wantError bool
	}{
		{"a whole object is the state", `{"a": 1}`, `{"a":1}`, false},
		{"an array is no state", `[1]`, "", true},
		{"text that is not JSON is no state", "garbage", "", true},
		{"a cut entry is dropped and an escaped id decoded",
			`{"conversation_id": "c\"1", "history": [{"x": 1}, {"y": `,
			`{"history":[{"x":1}],"conversation_id":"c\"1"}`, true},
		{"entries that are not objects and stray commas are skipped",
			`{"history": [1, {"a":1} , ,{"b":2}]x`, `{"history":[{"a":1},{"b":2}]}`, true},
		{"an id with a bad escape is left out", `{"conversation_id": "bad\q", "history": [`,
			`{"history":[]}`, true},
		{"an unclosed array keeps its entries", `{"history":[{"a":1}`, `{"history":[{"a":1}]}`, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state, ok, err := New().salvage(nil, test.text)
			got := ""
			if ok {
				got = state.JSON()
			}
			if got != test.want || (err != nil) != test.wantError {
				t.Errorf("got %s, %v; want %s, error %v", got, err, test.want, test.wantError)
			}
		})
	}
}

func TestSalvageTakesJSONWhitespaceOnly(t *testing.T) {
	template := func(first, second, third, fourth string) string {
		return `{"conversation_id"` + first + ":" + second + `"c1", "history"` + third + ":" +
			fourth + `[{"a": 1}, {"b`
	}
	state, _, _ := New().salvage(nil, template(" ", "\n", "\r\n", "\t"))
	if got := state.Get("conversation_id"); !got.IsString() || got.StringValue() != "c1" {
		t.Errorf("got %v", got)
	}
	for _, space := range []string{"\u00a0", "\u2028", "\u0085"} {
		state, _, _ := New().salvage(nil, template(space, "", space, ""))
		if state.Has("conversation_id") {
			t.Errorf("%q: the id was read", space)
		}
	}
}

func TestHistoryEscapesAreOnlyLineFeedAndBackslash(t *testing.T) {
	tests := []struct{ line, want string }{
		{`a\nb\\c`, "a\nb\\c"},
		{`C:\tmp\nx`, `C:\tmp\nx`},
		{`trailing\`, `trailing\`},
	}
	for _, test := range tests {
		t.Run(test.line, func(t *testing.T) {
			if got := unescapeHistory(test.line); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestDecisionTextNamesWhoRefusedTheCall(t *testing.T) {
	rule := " was rejected because the arguments supplied were forbidden"
	tests := []struct {
		prompt jsonvalue.Value
		want   string
	}{
		{jsonvalue.NewNull(), "permission decision: cancelled"},
		{jsonvalue.NewString(""), "permission decision: cancelled"},
		{jsonvalue.NewInt(5), "permission decision: cancelled"},
		{jsonvalue.NewString(denyText), "permission decision: denied by=n"},
		{jsonvalue.NewString(interruptText), "permission decision: cancelled by=interrupt"},
		{jsonvalue.NewString("Tool use with fs_write" + rule), "permission decision: denied by=deny-rule tool=fs_write"},
		{jsonvalue.NewString("Tool use with a\nb" + rule + "\n"), "permission decision: denied by=deny-rule tool=a\nb"},
		{jsonvalue.NewString("Tool use with x" + rule + "\n\n"), "permission decision: denied by=user-text"},
		{jsonvalue.NewString("no thanks"), "permission decision: denied by=user-text"},
	}
	for _, test := range tests {
		t.Run(test.want, func(t *testing.T) {
			if got := New().decisionText(test.prompt, func(tool string) string { return tool }); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestResultTextJoinsTheBlocksAndAddsTheStatus(t *testing.T) {
	tests := []struct{ result, want string }{
		{`{"content": [{"Text": "a"}, {"Json": {"b": 1, "a": 2}}, {"x": 1}, "s", 3], "status": "Success"}`,
			"a\n{\"b\":1,\"a\":2}\n{\"x\":1}\ns\n3 [Success]"},
		{`{"content": [], "status": "Error"}`, "[Error]"},
		{`{"content": "ab"}`, "ab"},
		{`{"content": "ab", "status": "Error"}`, "ab [Error]"},
		{`{"content": null}`, ""},
		{`{"content": {"k": 1}, "status": 0}`, ""},
	}
	for _, test := range tests {
		t.Run(test.result, func(t *testing.T) {
			result, err := jsonvalue.DecodeString(test.result)
			if err != nil {
				t.Fatal(err)
			}
			if got := resultText(result); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestAJSONFileIsWantedWhenItStartsLikeAnExport(t *testing.T) {
	tests := []struct {
		name    string
		content string
		write   bool
		want    bool
	}{
		{"an export", "  \n{\"conversation_id\": \"c\", \"history\": []}", true, true},
		{"another object", `{"name": "x"}`, true, false},
		{"an array naming the key", `["conversation_id"]`, true, false},
		{"a missing file is offered", "", false, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "chat.json")
			if test.write {
				if err := osfile.WriteFile(path, []byte(test.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			artifact := &input.Artifact{DiskPath: path, Rel: "exports/chat.json"}
			if got := New().Wants(artifact); got != test.want {
				t.Errorf("got %v, want %v", got, test.want)
			}
		})
	}
}

// fileRows writes text at rel in a new home and returns the parser's rows.
func fileRows(t *testing.T, rel, text string) []timeline.Row {
	t.Helper()
	home := t.TempDir()
	path := filepath.Join(home, filepath.FromSlash(rel))
	if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := osfile.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	artifact := &input.Artifact{DiskPath: path, Original: "/home/u/" + rel, Rel: rel,
		Home: &input.Home{DiskPath: home, Original: "/home/u"}, Manifest: jsonvalue.NewNull()}
	var rows []timeline.Row
	if err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) { rows = append(rows, row) }); err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestASettingsFileThatIsNotAnObjectGivesOneRowWithNoTime(t *testing.T) {
	const agent, delegate = ".aws/amazonq/cli-agents/a.json", ".amazonq/.subagents/d.json"
	tests := []struct {
		name, rel, text, want string
		timed                 bool
		line                  int
	}{
		{"an agent configuration that is an array", agent, `[]`, "parser: agent configuration is not a JSON object",
			false, 0},
		{"a delegate record that does not parse", delegate, `{`, "parser: delegate record is not a JSON object", false, 0},
		{"an agent configuration's setting keeps the file's time", agent, `{"allowedTools": ["x"]}`,
			"permission setting: allowedTools=x (from " + agent + ", file mtime)", true, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rows := fileRows(t, test.rel, test.text)
			if len(rows) != 1 || rows[0].Text != test.want || rows[0].SourceLine != test.line {
				t.Fatalf("rows %+v, want one row %q at line %d", rows, test.want, test.line)
			}
			if timed := rows[0].TimestampUTC != ""; timed != test.timed {
				t.Errorf("row at %q, want a time: %v", rows[0].TimestampUTC, test.timed)
			}
		})
	}
}

func TestAToolKeyCutInAnAgentConfigurationIsReportedAtLineZero(t *testing.T) {
	const rel = ".aws/amazonq/cli-agents/a.json"
	key := strings.Repeat("a", parserkit.CarriedLimit+1)
	rows := fileRows(t, rel, `{"toolsSettings": {"`+key+`": {"allowedPaths": ["/srv"]}}}`)
	last := rows[len(rows)-1]
	if !strings.HasPrefix(last.Text, parserkit.ProblemPrefix) || last.SourceLine != 0 || last.TimestampUTC != "" {
		t.Errorf("last row %+v, want the cut's problem row at line 0 with no time", last)
	}
}
