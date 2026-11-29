package opencode

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

// problemTexts returns the texts of the rows that start with "parser:".
func problemTexts(rows []timeline.Row) []string {
	var texts []string
	for _, row := range rows {
		if strings.HasPrefix(row.Text, parserkit.ProblemPrefix) {
			texts = append(texts, row.Text)
		}
	}
	return texts
}

// checkProblemPlaces fails the test for a "parser:" row with a time or at
// a source line other than line.
func checkProblemPlaces(t *testing.T, rows []timeline.Row, line int) {
	t.Helper()
	for _, row := range rows {
		if strings.HasPrefix(row.Text, parserkit.ProblemPrefix) && (row.TimestampUTC != "" || row.SourceLine != line) {
			t.Errorf("row %q at %q line %d, want no time and line %d", row.Text, row.TimestampUTC,
				row.SourceLine, line)
		}
	}
}

// assistantProblems returns the "parser:" rows of a 2.x assistant record
// with the given data, which the database fixtures cannot give since a
// session_message table is built by a fixture script.
func assistantProblems(t *testing.T, data string) []string {
	t.Helper()
	value, err := jsonvalue.DecodeString(data)
	if err != nil {
		t.Fatal(err)
	}
	var rows []timeline.Row
	New().recordRows(&input.Artifact{Rel: databaseRel}, newScope("s", ""), "assistant", value, 3,
		"2026-01-01T00:00:00.000Z", parserkit.Options{}, itemRows{}, func(row timeline.Row) { rows = append(rows, row) })
	checkProblemPlaces(t, rows, 3)
	return problemTexts(rows)
}

func TestAnAssistantContentThatIsNotAnArrayIsReported(t *testing.T) {
	const wrong = "parser: content is not a JSON array"
	tests := []struct {
		name, content string
		want          []string
	}{
		{"a string", `"x"`, []string{wrong}},
		{"a number", `7`, []string{wrong}},
		{"an object", `{"type": "text", "text": "hi"}`, []string{wrong}},
		{"null", `null`, nil},
		{"an empty array", `[]`, nil},
		{"items that are not objects", `[{"type": "text", "text": "hi"}, "x", 7]`,
			[]string{"parser: content holds 2 entries that are not JSON objects"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := assistantProblems(t, `{"content": `+test.content+`}`); !slices.Equal(got, test.want) {
				t.Errorf("rows %q, want %q", got, test.want)
			}
		})
	}
	t.Run("absent", func(t *testing.T) {
		if got := assistantProblems(t, `{}`); len(got) != 0 {
			t.Errorf("rows %q, want none", got)
		}
	})
}

func TestAToolStateContentThatIsNotAnArrayIsReported(t *testing.T) {
	const wrong = "parser: state.content is not a JSON array"
	tests := []struct {
		name, content string
		want          []string
	}{
		{"a string", `"x"`, []string{wrong}},
		{"a number", `7`, []string{wrong}},
		{"an object", `{"text": "out"}`, []string{wrong}},
		{"null", `null`, nil},
		{"an empty array", `[]`, nil},
		{"chunks that are not objects", `[{"text": "out"}, 7]`,
			[]string{"parser: state.content holds 1 entry that is not a JSON object"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			data := `{"content": [{"type": "tool", "id": "c", "name": "bash", "state": ` +
				`{"status": "completed", "input": {"command": "ls"}, "content": ` + test.content + `}}]}`
			if got := assistantProblems(t, data); !slices.Equal(got, test.want) {
				t.Errorf("rows %q, want %q", got, test.want)
			}
		})
	}
	t.Run("absent", func(t *testing.T) {
		data := `{"content": [{"type": "tool", "id": "c", "name": "bash", "state": {"status": "completed"}}]}`
		if got := assistantProblems(t, data); len(got) != 0 {
			t.Errorf("rows %q, want none", got)
		}
	})
}

func TestAToolStateContentOfTheWrongKindInManyToolItemsIsOneProblem(t *testing.T) {
	item := `{"type": "tool", "id": "c", "name": "bash", "state": {"status": "completed", "content": 7}}`
	data := `{"content": [` + item + `, ` + item + `, ` + item + `]}`
	want := []string{"parser: state.content is not a JSON array in 3 entries"}
	if got := assistantProblems(t, data); !slices.Equal(got, want) {
		t.Errorf("rows %q, want %q", got, want)
	}
}

func TestAPinnedListThatIsNotAnArrayIsReported(t *testing.T) {
	const rel = ".local/state/opencode/session.json"
	const wrong = "parser: pinned is not a JSON array"
	tests := []struct {
		name, pinned string
		want         []string
	}{
		{"a string", `"ses_1"`, []string{wrong}},
		{"a number", `7`, []string{wrong}},
		{"an object", `{"id": "ses_1"}`, []string{wrong}},
		{"null", `null`, nil},
		{"an empty array", `[]`, nil},
		{"absent", ``, nil},
		{"ids that are not text", `["ses_1", 7, {}]`, []string{"parser: pinned holds 2 entries that are not JSON strings"}},
		{"a file that is not an object", `-`, []string{"parser: " + rel + " is not a JSON object"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			text := `{}`
			switch test.pinned {
			case "-":
				text = `[]`
			case "":
			default:
				text = `{"pinned": ` + test.pinned + `}`
			}
			home := t.TempDir()
			path := filepath.Join(home, filepath.FromSlash(rel))
			if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := osfile.WriteFile(path, []byte(text), 0o600); err != nil {
				t.Fatal(err)
			}
			artifact := &input.Artifact{DiskPath: path, Original: "/h/" + rel, Rel: rel, Agent: "opencode",
				Home: &input.Home{DiskPath: home, Original: "/h"}, Manifest: jsonvalue.NewNull()}
			var rows []timeline.Row
			if err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) { rows = append(rows, row) }); err != nil {
				t.Fatal(err)
			}
			if got := problemTexts(rows); !slices.Equal(got, test.want) {
				t.Errorf("rows %q, want %q", got, test.want)
			}
			checkProblemPlaces(t, rows, 0)
		})
	}
}

func TestTheProblemsOfARepeatedIdKeepTheirPlaceInItsGroup(t *testing.T) {
	item, err := jsonvalue.DecodeString(`{"type": "tool", "id": "c", "name": "bash", "state": ` +
		`{"status": "completed", "content": 7}}`)
	if err != nil {
		t.Fatal(err)
	}
	data, err := jsonvalue.DecodeString(`{"content": 7}`)
	if err != nil {
		t.Fatal(err)
	}
	var rows []timeline.Row
	New().recordRows(&input.Artifact{Rel: databaseRel}, newScope("s", "/srv/proj"), "assistant", data, 3,
		"2026-01-01T00:00:00.000Z", parserkit.Options{},
		itemRows{repeated: newRepeat("session_message", 2), items: []jsonvalue.Value{item}},
		func(row timeline.Row) { rows = append(rows, row) })
	member := map[string]bool{}
	for _, row := range rows {
		if strings.HasPrefix(row.Text, parserkit.ProblemPrefix+"state.content") ||
			strings.HasPrefix(row.Text, parserkit.ProblemPrefix+"content") {
			checkProblemPlaces(t, []timeline.Row{row}, 3)
			if row.Group == nil || row.Group.TakesField("timestamp_utc") || row.Group.TakesField("model") {
				t.Errorf("row %q is not grouped without a time and a model", row.Text)
				continue
			}
			member[row.Text] = row.Group.TakesField("session_id")
		}
	}
	want := map[string]bool{"parser: state.content is not a JSON array": true,
		"parser: content is not a JSON array": false}
	if !maps.Equal(member, want) {
		t.Errorf("rows taken as members %v, want %v", member, want)
	}
}
