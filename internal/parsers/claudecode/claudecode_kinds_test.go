package claudecode

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

// parsedRows writes text at rel under a new home and returns the rows the
// parser gives it.
func parsedRows(t *testing.T, rel, text string) []timeline.Row {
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
	var rows []timeline.Row
	if err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) { rows = append(rows, row) }); err != nil {
		t.Fatal(err)
	}
	return rows
}

// parsedTexts returns the texts of the rows parsedRows gives.
func parsedTexts(t *testing.T, rel, text string) []string {
	t.Helper()
	var texts []string
	for _, row := range parsedRows(t, rel, text) {
		texts = append(texts, row.Text)
	}
	return texts
}

func TestAWholeFileProblemRowHasNoTimeAndLineOne(t *testing.T) {
	const session = "0b9e1c2d-3f4a-4b5c-8d6e-7f8091a2b3c4"
	tests := []struct {
		name, rel, text, want, sessionID string
	}{
		{"a settings file that is an array", ".claude/settings.json", `[]`,
			"parser: settings file is not a JSON object", ""},
		{"a settings file whose permissions is an array", ".claude/settings.json", `{"permissions": []}`,
			"parser: permissions is not a JSON object", ""},
		{".claude.json that is an array", ".claude.json", `[]`, "parser: .claude.json is not a JSON object", ""},
		{".claude.json whose projects is an array", ".claude.json", `{"projects": []}`,
			"parser: projects is not a JSON object", ""},
		{"ccr-tip.json that is an array", ".claude/projects/-w-p/" + session + "/ccr-tip.json", `[]`,
			"parser: ccr-tip.json is not a JSON object", session},
		{"bridge-pointer.json that is an array", ".claude/projects/-w-p/bridge-pointer.json", `[]`,
			"parser: bridge-pointer.json is not a JSON object", ""},
		{"a registry file that is an array", ".claude/sessions/12.json", `[]`,
			"parser: session registry file is not a JSON object", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			rows := parsedRows(t, test.rel, test.text)
			if len(rows) != 1 {
				t.Fatalf("rows %+v, want one", rows)
			}
			row := rows[0]
			if row.Text != test.want || row.TimestampUTC != "" || row.SourceLine != 1 || row.SessionID != test.sessionID ||
				row.TurnType != timeline.TurnSystem {
				t.Errorf("row %+v, want %q at line 1, session %q, no time", row, test.want, test.sessionID)
			}
		})
	}
}

func TestASettingsPermissionsMemberOfTheWrongKindIsReported(t *testing.T) {
	const rel = ".claude/settings.json"
	const allowed = "permission setting: permissions.allow=Bash(ls) (from .claude/settings.json, file mtime)"
	tests := []struct {
		name, permissions string
		want              []string
	}{
		{"permissions as a string", `"x"`, []string{"parser: permissions is not a JSON object"}},
		{"permissions as a number", `3`, []string{"parser: permissions is not a JSON object"}},
		{"permissions as an array", `["Bash(ls)"]`, []string{"parser: permissions is not a JSON object"}},
		{"permissions null", `null`, nil},
		{"permissions empty", `{}`, nil},
		{"allow as a string", `{"allow": "Bash(ls)"}`, []string{"parser: permissions.allow is not a JSON array"}},
		{"deny as a number", `{"deny": 3}`, []string{"parser: permissions.deny is not a JSON array"}},
		{"ask as an object", `{"ask": {"a": 1}}`, []string{"parser: permissions.ask is not a JSON array"}},
		{"additionalDirectories as a string", `{"allow": ["Bash(ls)"], "additionalDirectories": "/q"}`,
			[]string{allowed, "parser: permissions.additionalDirectories is not a JSON array"}},
		{"lists null and empty", `{"allow": null, "deny": [], "ask": null, "additionalDirectories": []}`, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := parsedTexts(t, rel, `{"permissions": `+test.permissions+`}`); !slices.Equal(got, test.want) {
				t.Errorf("rows %q, want %q", got, test.want)
			}
		})
	}
	t.Run("permissions absent", func(t *testing.T) {
		if got := parsedTexts(t, rel, `{}`); len(got) != 0 {
			t.Errorf("rows %q, want none", got)
		}
	})
}

func TestAGlobalConfigProjectMemberOfTheWrongKindIsReported(t *testing.T) {
	const rel = ".claude.json"
	tests := []struct {
		name, projects string
		want           []string
	}{
		{"projects as a string", `"x"`, []string{"parser: projects is not a JSON object"}},
		{"projects as a number", `3`, []string{"parser: projects is not a JSON object"}},
		{"projects as an array", `[{"allowedTools": ["Bash"]}]`, []string{"parser: projects is not a JSON object"}},
		{"projects null", `null`, nil},
		{"projects empty", `{}`, nil},
		{"a project as a string", `{"/p": "x"}`, []string{"parser: projects./p is not a JSON object"}},
		{"a project as an array", `{"/p": []}`, []string{"parser: projects./p is not a JSON object"}},
		{"a project null", `{"/p": null}`, nil},
		{"allowedTools as a string", `{"/p": {"allowedTools": "Bash"}}`,
			[]string{"parser: projects./p.allowedTools is not a JSON array"}},
		{"allowedTools as a number", `{"/p": {"allowedTools": 3}}`,
			[]string{"parser: projects./p.allowedTools is not a JSON array"}},
		{"allowedTools as an object", `{"/p": {"allowedTools": {"a": 1}}}`,
			[]string{"parser: projects./p.allowedTools is not a JSON array"}},
		{"allowedTools null", `{"/p": {"allowedTools": null}}`, nil},
		{"allowedTools empty", `{"/p": {"allowedTools": []}}`, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := parsedTexts(t, rel, `{"projects": `+test.projects+`}`); !slices.Equal(got, test.want) {
				t.Errorf("rows %q, want %q", got, test.want)
			}
		})
	}
	t.Run("projects absent", func(t *testing.T) {
		if got := parsedTexts(t, rel, `{}`); len(got) != 0 {
			t.Errorf("rows %q, want none", got)
		}
	})
}

func TestContentBlocksThatAreNotObjectsAreReportedOncePerRecord(t *testing.T) {
	const rel = ".claude/projects/-w-p/0b9e1c2d-3f4a-4b5c-8d6e-7f8091a2b3c4.jsonl"
	transcript := `{"type": "user", "sessionId": "s1", "message": {"role": "user", ` +
		`"content": [{"type": "text", "text": "hi"}, "x"]}}` + "\n" +
		`{"type": "assistant", "sessionId": "s1", "message": {"role": "assistant", "model": "m", ` +
		`"content": [{"type": "text", "text": "ok"}, 1, 2]}}` + "\n"
	got := parsedTexts(t, rel, transcript)
	for _, want := range []string{"hi", "ok", "parser: message.content holds 1 entry that is not a JSON object",
		"parser: message.content holds 2 entries that are not JSON objects"} {
		if !slices.Contains(got, want) {
			t.Errorf("rows %q lack %q", got, want)
		}
	}
}
