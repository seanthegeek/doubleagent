package copilotcli

import (
	"maps"
	"path/filepath"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

// parseFiles writes each file of files at its path under home and returns
// the rows the parser gives the one at rel with options.
func parseFiles(t *testing.T, home, rel string, files map[string]string, options parserkit.Options) []timeline.Row {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(home, filepath.FromSlash(name))
		if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := osfile.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	artifact := &input.Artifact{DiskPath: filepath.Join(home, filepath.FromSlash(rel)), Original: "/h/" + rel,
		Rel: rel, Home: &input.Home{DiskPath: home}}
	var rows []timeline.Row
	if err := New().Parse(artifact, options, func(row timeline.Row) { rows = append(rows, row) }); err != nil {
		t.Fatal(err)
	}
	return rows
}

func TestAStandingGrantFileProblemRowHasNoTime(t *testing.T) {
	tests := []struct {
		name, rel, text, want string
	}{
		{"permissions-config.json that is not an object", ".copilot/permissions-config.json", `[]`,
			"parser: permissions-config.json is not a JSON object"},
		{"a locations of the wrong kind", ".copilot/permissions-config.json", `{"locations": []}`,
			"parser: locations is not a JSON object"},
		{"settings.json that is not an object", ".copilot/settings.json", `[]`,
			"parser: settings.json is not a JSON object"},
		{"a URL list of the wrong kind", ".copilot/settings.json", `{"allowedUrls": 5}`,
			"parser: allowedUrls is not a JSON array"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			rows := parseFiles(t, t.TempDir(), test.rel, map[string]string{test.rel: test.text}, parserkit.Options{})
			if len(rows) != 1 || rows[0].Text != test.want || rows[0].TimestampUTC != "" || rows[0].SourceLine != 1 {
				t.Errorf("rows %+v, want one %q at line 1 with no time", rows, test.want)
			}
		})
	}
	t.Run("a setting row keeps the file's time", func(t *testing.T) {
		const rel = ".copilot/settings.json"
		rows := parseFiles(t, t.TempDir(), rel, map[string]string{rel: `{"allowedUrls": ["https://a.example/"]}`},
			parserkit.Options{})
		if len(rows) != 1 || rows[0].TimestampUTC == "" {
			t.Errorf("rows %+v, want one setting row at the file's time", rows)
		}
	})
}

func TestARewindIndexProblemRowCarriesTheSessionAndItsProject(t *testing.T) {
	const rel = sessionDir + "rewind-file-snapshots/index.json"
	const sessionID = "0123456789abcdef0123456789abcdef0123"
	workspace := map[string]string{sessionDir + "workspace.yaml": "cwd: /srv/proj\n"}
	tests := []struct {
		name, text, want string
	}{
		{"an index that is not an object", `[]`, "parser: rewind snapshot index is not a JSON object"},
		{"a snapshots of the wrong kind", `{"snapshots": 5}`, "parser: snapshots is not a JSON array"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			files := map[string]string{rel: test.text}
			maps.Copy(files, workspace)
			rows := parseFiles(t, t.TempDir(), rel, files, parserkit.Options{})
			if len(rows) != 1 || rows[0].Text != test.want || rows[0].SessionID != sessionID ||
				rows[0].ProjectPath != "/srv/proj" || rows[0].SourceLine != 1 {
				t.Errorf("rows %+v, want one %q of session %s in /srv/proj", rows, test.want, sessionID)
			}
		})
	}
	t.Run("an index that cannot be read", func(t *testing.T) {
		home := t.TempDir()
		if err := osfile.MkdirAll(filepath.Join(home, filepath.FromSlash(rel)), 0o700); err != nil {
			t.Fatal(err)
		}
		rows := parseFiles(t, home, rel, workspace, parserkit.Options{})
		if len(rows) != 1 || rows[0].SessionID != sessionID || rows[0].ProjectPath != "/srv/proj" {
			t.Errorf("rows %+v, want one unreadable row of session %s in /srv/proj", rows, sessionID)
		}
	})
}
