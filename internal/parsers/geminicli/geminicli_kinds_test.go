package geminicli

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

// problemRows writes text at rel under a new home, parses it and returns
// the parser's problem rows as "<source line> <text>".
func problemRows(t *testing.T, rel, text string) []string {
	t.Helper()
	home := t.TempDir()
	path := filepath.Join(home, filepath.FromSlash(rel))
	if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := osfile.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	artifact := &input.Artifact{DiskPath: path, Original: "/h/" + rel, Rel: rel, Home: &input.Home{DiskPath: home}}
	var rows []string
	err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) {
		if strings.HasPrefix(row.Text, parserkit.ProblemPrefix) {
			rows = append(rows, strconv.Itoa(row.SourceLine)+" "+row.Text)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// kindCase is one member the format gives a kind: the file it is in, the
// file's text with the member's value in place of "@", the text with the
// member left out, the problem row a wrong kind gives, the values of the
// wrong kind and the empty value of the right kind.
type kindCase struct {
	name, rel, document, absent, want string
	wrong                             []string
	empty                             string
}

// sessionKindCases are the members of a session file's records.
func sessionKindCases() []kindCase {
	const rel = ".gemini/tmp/proj/chats/session-1.jsonl"
	const header = `{"sessionId": "s", "projectHash": "h", "startTime": "2026-01-01T00:00:00Z"}` + "\n"
	const message = `{"id": "m1", "type": "gemini", "content": "hi"`
	wrongArrays := []string{`"x"`, `7`, `{"a": 1}`}
	return []kindCase{
		{"toolCalls", rel, header + message + `, "toolCalls": @}`, header + message + `}`,
			"2 parser: toolCalls is not a JSON array", wrongArrays, `[]`},
		{"thoughts", rel, header + message + `, "thoughts": @}`, header + message + `}`,
			"2 parser: thoughts is not a JSON array", wrongArrays, `[]`},
		{"$patch.updates", rel, header + message + "}\n" + `{"$patch": {"updates": @}}`,
			header + message + "}\n" + `{"$patch": {}}`,
			"3 parser: $patch.updates is not a JSON array", wrongArrays, `[]`},
		{"$patch.removeIds", rel, header + message + "}\n" + `{"$patch": {"removeIds": @}}`,
			header + message + "}\n" + `{"$patch": {}}`,
			"3 parser: $patch.removeIds is not a JSON array", wrongArrays, `[]`},
		{"$patch.orderIds", rel, header + message + "}\n" + `{"$patch": {"orderIds": @}}`,
			header + message + "}\n" + `{"$patch": {}}`,
			"3 parser: $patch.orderIds is not a JSON array", wrongArrays, `[]`},
		{"$patch.toolCalls", rel, header + message + "}\n" + `{"$patch": {"id": "m1", "toolCalls": @}}`,
			header + message + "}\n" + `{"$patch": {"id": "m1"}}`,
			"3 parser: $patch.toolCalls is not a JSON array", wrongArrays, `[]`},
		{"an update's toolCalls", rel,
			header + message + "}\n" + `{"$patch": {"updates": [{"id": "m1", "toolCalls": @}]}}`,
			header + message + "}\n" + `{"$patch": {"updates": [{"id": "m1"}]}}`,
			"3 parser: $patch.updates[].toolCalls is not a JSON array", wrongArrays, `[]`},
		{"$set.messages", rel, header + `{"$set": {"messages": @}}`, header + `{"$set": {}}`,
			"2 parser: $set.messages is not a JSON array", wrongArrays, `[]`},
		{"legacy messages", ".gemini/tmp/proj/chats/session-1.json", `{"sessionId": "s", "messages": @}`,
			`{"sessionId": "s"}`, "1 parser: messages is not a JSON array", wrongArrays, `[]`},
	}
}

// copyKindCases are the history lists of a tool checkpoint and an error
// report.
func copyKindCases() []kindCase {
	const checkpoint = ".gemini/tmp/proj/checkpoints/2026-10-01T09-00-21_500Z-util.ts-replace.json"
	const report = ".gemini/gemini-client-error-Turn.run-2026-10-01T09-00-21-500Z.json"
	const reportStart = `{"error": {"message": "boom"}`
	wrongArrays := []string{`"x"`, `7`, `{"a": 1}`}
	return []kindCase{
		{"clientHistory", checkpoint, `{"messageId": "m", "clientHistory": @}`, `{"messageId": "m"}`,
			"0 parser: clientHistory is not a JSON array", wrongArrays, `[]`},
		// An object context is the form that holds requestContents.
		{"context", report, reportStart + `, "context": @}`, reportStart + `}`,
			"0 parser: context is not a JSON array", []string{`"x"`, `7`, `true`}, `[]`},
		{"context.requestContents", report, reportStart + `, "context": {"requestContents": @}}`,
			reportStart + `, "context": {}}`, "0 parser: context.requestContents is not a JSON array",
			wrongArrays, `[]`},
	}
}

func TestAMemberThatIsNotAnArrayIsReported(t *testing.T) {
	for _, test := range slices.Concat(sessionKindCases(), copyKindCases()) {
		t.Run(test.name, func(t *testing.T) {
			for _, value := range test.wrong {
				got := problemRows(t, test.rel, strings.ReplaceAll(test.document, "@", value))
				if want := []string{test.want}; !slices.Equal(got, want) {
					t.Errorf("as %s: problem rows %q, want %q", value, got, want)
				}
			}
			for _, document := range []string{strings.ReplaceAll(test.document, "@", "null"),
				strings.ReplaceAll(test.document, "@", test.empty), test.absent} {
				if got := problemRows(t, test.rel, document); len(got) != 0 {
					t.Errorf("%s: problem rows %q, want none", document, got)
				}
			}
		})
	}
}

func TestASandboxTableOfTheWrongKindIsReported(t *testing.T) {
	tests := []struct {
		name, text string
		want       []string
	}{
		{"tables", "[modes.plan]\nnetwork = false\n[commands.git]\nallow_network = true\n", nil},
		{"empty tables", "[modes]\n[commands]\n", nil},
		{"no tables", "", nil},
		{"modes as a string", "modes = \"x\"\n", []string{"0 parser: " + sandboxPolicy + " modes is not a table"}},
		{"commands as an array", "commands = [1]\n", []string{"0 parser: " + sandboxPolicy + " commands is not a table"}},
		{"a grant as a number", "[commands]\ngit = 1\n",
			[]string{"0 parser: " + sandboxPolicy + " commands.git is not a table"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := problemRows(t, sandboxPolicy, test.text); !slices.Equal(got, test.want) {
				t.Errorf("rows %q, want %q", got, test.want)
			}
		})
	}
}

func TestEntriesOfTheWrongKindAreReportedOncePerList(t *testing.T) {
	for _, test := range sessionKindCases() {
		t.Run(test.name, func(t *testing.T) {
			entries, kind := `[7, "x"]`, "objects"
			if strings.HasSuffix(test.name, "Ids") {
				entries, kind = `[{}, 7]`, "strings"
			}
			want := []string{strings.Replace(test.want, " is not a JSON array",
				" holds 2 entries that are not JSON "+kind, 1)}
			if got := problemRows(t, test.rel, strings.ReplaceAll(test.document, "@", entries)); !slices.Equal(got, want) {
				t.Errorf("problem rows %q, want %q", got, want)
			}
		})
	}
	t.Run("logs.json", func(t *testing.T) {
		got := problemRows(t, ".gemini/tmp/proj/logs.json", `[{"sessionId": "s", "message": "hi"}, "x"]`)
		if want := []string{"0 parser: logs.json holds 1 entry that is not a JSON object"}; !slices.Equal(got, want) {
			t.Errorf("problem rows %q, want %q", got, want)
		}
	})
}

func TestALogsJSONKeepsTheRecordsBeforeItsDamage(t *testing.T) {
	const rel = ".gemini/tmp/proj/logs.json"
	const first = `{"sessionId": "s", "type": "user", "message": "a"}`
	tests := []struct {
		name, text string
		want       []string
	}{
		{"whole", `[` + first + `]`, []string{"1 a"}},
		{"cut after its first record", `[` + first + `, {"sessionId": "s"`,
			[]string{"1 a", `2 parser: unparseable record 2 (invalid JSON at line 1, column 71: ` +
				`unexpected end of JSON input): {"sessionId": "s"`}},
		{"with no comma after its first record", `[` + first + ` ` + first + `]`,
			[]string{"1 a", "2 parser: array cut off after record 1"}},
		{"an object", first, []string{"1 parser: not a JSON array"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			path := filepath.Join(home, filepath.FromSlash(rel))
			if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := osfile.WriteFile(path, []byte(test.text), 0o600); err != nil {
				t.Fatal(err)
			}
			artifact := &input.Artifact{DiskPath: path, Original: "/h/" + rel, Rel: rel, Home: &input.Home{DiskPath: home}}
			var got []string
			if err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) {
				got = append(got, strconv.Itoa(row.SourceLine)+" "+row.Text)
			}); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("rows %q, want %q", got, test.want)
			}
		})
	}
}

func TestPolicyRulesThatAreNotTablesAreReportedOncePerArray(t *testing.T) {
	const rel = ".gemini/policies/p.toml"
	tests := []struct {
		name, text string
		want       []string
	}{
		{"tables only", "[[rule]]\ndecision = \"allow\"\n", nil},
		{"one entry that is not a table", "rule = [{decision = \"allow\"}, 7]\n",
			[]string{"0 parser: " + rel + " rule holds 1 entry that is not a table"}},
		{"two entries that are not tables", "rule = [\"x\", {decision = \"deny\"}, 7]\n",
			[]string{"0 parser: " + rel + " rule holds 2 entries that are not tables"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := problemRows(t, rel, test.text); !slices.Equal(got, test.want) {
				t.Errorf("rows %q, want %q", got, test.want)
			}
		})
	}
}

func TestAMemberOfTheWrongKindInManyMessagesOfOneLineIsOneProblem(t *testing.T) {
	const jsonl = ".gemini/tmp/proj/chats/session-1.jsonl"
	const header = `{"sessionId": "s", "projectHash": "h", "startTime": "2026-01-01T00:00:00Z"}` + "\n"
	message := func(messageID, member string) string {
		return `{"id": "` + messageID + `", "type": "gemini", "content": "hi", "` + member + `": 7}`
	}
	tests := []struct {
		name, rel, document, want string
	}{
		{"the messages of a legacy file", ".gemini/tmp/proj/chats/session-1.json",
			`{"sessionId": "s", "messages": [` + message("a", "toolCalls") + `, ` + message("b", "toolCalls") +
				`, ` + message("c", "toolCalls") + `]}`, "1 parser: toolCalls is not a JSON array in 3 entries"},
		{"the messages of one $set record", jsonl, header + `{"$set": {"messages": [` + message("a", "thoughts") +
			`, ` + message("b", "thoughts") + `]}}`, "2 parser: thoughts is not a JSON array in 2 entries"},
		{"the updates of one $patch record", jsonl, header + `{"id": "m1", "type": "gemini", "content": "hi"}` +
			"\n" + `{"$patch": {"updates": [{"id": "m1", "toolCalls": 7}, {"id": "m2", "toolCalls": "x"}]}}`,
			"3 parser: $patch.updates[].toolCalls is not a JSON array in 2 entries"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := problemRows(t, test.rel, test.document); !slices.Equal(got, []string{test.want}) {
				t.Errorf("problem rows %q, want %q", got, test.want)
			}
		})
	}
}

func TestAStandingFilesProblemRowsCarryNoTimeAndItsSettingRowsTheFiles(t *testing.T) {
	tests := []struct{ rel, text, want string }{
		{".gemini/settings.json", `[]`, "0 parser: .gemini/settings.json is not a JSON object"},
		{".gemini/trustedFolders.json", `[]`, "0 parser: .gemini/trustedFolders.json is not a JSON object"},
		{".gemini/trusted_hooks.json", `7`, "0 parser: .gemini/trusted_hooks.json is not a JSON object"},
		{".gemini/policies/a.toml", "rule = 1\n", "0 parser: .gemini/policies/a.toml rule is not an array"},
		{".gemini/policies/a.toml", "rule = [7]\n", "0 parser: .gemini/policies/a.toml rule holds 1 entry that is not a table"},
		{".gemini/policies/a.toml", "rule = \n", "0 parser: unreadable .gemini/policies/a.toml: " +
			"invalid TOML at line 1, column 8: expected value but found '\\n' instead"},
		{sandboxPolicy, "modes = 1\n", "0 parser: " + sandboxPolicy + " modes is not a table"},
		{".gemini/settings.json", `{"tools": {"core": ["x"]}}`,
			"1 timed permission setting: tools.core=x (from .gemini/settings.json, file mtime)"},
	}
	for _, test := range tests {
		t.Run(test.rel+" holding "+test.text, func(t *testing.T) {
			home := t.TempDir()
			path := filepath.Join(home, filepath.FromSlash(test.rel))
			if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := osfile.WriteFile(path, []byte(test.text), 0o600); err != nil {
				t.Fatal(err)
			}
			artifact := &input.Artifact{DiskPath: path, Original: "/h/" + test.rel, Rel: test.rel,
				Home: &input.Home{DiskPath: home}}
			var got []string
			err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) {
				timed := ""
				if row.TimestampUTC != "" {
					timed = "timed "
				}
				got = append(got, strconv.Itoa(row.SourceLine)+" "+timed+row.Text)
			})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got, []string{test.want}) {
				t.Errorf("rows %q, want %q", got, test.want)
			}
		})
	}
}

func TestAProjectsStandingFileProblemRowCarriesTheProject(t *testing.T) {
	tests := []struct{ rel, text string }{
		{".gemini/settings.json", `[]`},
		{".gemini/policies/a.toml", "rule = 1\n"},
	}
	for _, test := range tests {
		for _, project := range []bool{true, false} {
			t.Run(test.rel+" of a project: "+strconv.FormatBool(project), func(t *testing.T) {
				home := t.TempDir()
				path := filepath.Join(home, filepath.FromSlash(test.rel))
				if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := osfile.WriteFile(path, []byte(test.text), 0o600); err != nil {
					t.Fatal(err)
				}
				artifact := &input.Artifact{DiskPath: path, Original: "/srv/proj/" + test.rel, Rel: test.rel,
					Home: &input.Home{DiskPath: home, Original: "/srv/proj", Project: project}}
				want := ""
				if project {
					want = "/srv/proj"
				}
				var got []string
				err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) {
					got = append(got, row.ProjectPath+" "+row.Text)
				})
				if err != nil {
					t.Fatal(err)
				}
				if len(got) != 1 || !strings.HasPrefix(got[0], want+" "+parserkit.ProblemPrefix) {
					t.Errorf("rows %q, want one problem row in project %q", got, want)
				}
			})
		}
	}
}
