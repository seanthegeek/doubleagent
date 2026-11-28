package copilotcli

import (
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/parserkit"
)

func TestASessionDirectoryTakesTheSidebarsSpellingOfItsSessionID(t *testing.T) {
	const lower = "0a1b2c3d-aaaa-4bbb-8ccc-0123456789ab"
	upper, mixed := strings.ToUpper(lower), "0A1b2c3d-aaaa-4bbb-8ccc-0123456789ab"
	sidebar := func(ids ...string) string {
		return `{"cwd":"/srv/proj","sessionIds":["` + strings.Join(ids, `","`) + `"]}`
	}
	sidebarName := ".copilot/sidebar-sessions-state/" + strings.Repeat("a", 64) + ".json"
	routes := []struct{ name, file, text string }{
		{"events.jsonl", "events.jsonl", `{"type":"user.message","data":{"content":"hi"}}` + "\n{\n"},
		{"workspace.yaml without an id", "workspace.yaml", "name: nm\n"},
		{"rewind snapshot index", "rewind-file-snapshots/index.json",
			`{"snapshots":[{"userMessage":"hi","timestamp":"2026-01-01T00:00:00Z"}]}`},
		{"rewind snapshot index that is not an object", "rewind-file-snapshots/index.json", `[]`},
	}
	tests := []struct {
		name, directory, sidebar, wantSession, wantProject string
	}{
		{"named in another case takes the sidebar's spelling", upper, sidebar(lower), lower, "/srv/proj"},
		{"named in the same case is unchanged", lower, sidebar(lower), lower, "/srv/proj"},
		{"named in no sidebar file keeps the disk's", upper, "", upper, ""},
		{"named by two ids differing in case joins neither", mixed, sidebar(lower, upper), mixed, ""},
	}
	for _, route := range routes {
		for _, test := range tests {
			t.Run(route.name+": "+test.name, func(t *testing.T) {
				t.Parallel()
				rel := ".copilot/session-state/" + test.directory + "/" + route.file
				files := map[string]string{rel: route.text}
				if test.sidebar != "" {
					files[sidebarName] = test.sidebar
				}
				rows := parseFiles(t, t.TempDir(), rel, files, parserkit.Options{})
				if len(rows) == 0 {
					t.Fatal("no rows")
				}
				for _, row := range rows {
					if row.SessionID != test.wantSession || row.ProjectPath != test.wantProject ||
						!strings.Contains(row.SourceFile, test.directory) {
						t.Errorf("row %+v, want session %s in %q from directory %s", row, test.wantSession,
							test.wantProject, test.directory)
					}
				}
			})
		}
	}
}

func TestAWorkspaceIDOfItsOwnIsKeptBesideARespelledDirectory(t *testing.T) {
	const lower = "0a1b2c3d-aaaa-4bbb-8ccc-0123456789ab"
	rel := ".copilot/session-state/" + strings.ToUpper(lower) + "/workspace.yaml"
	rows := parseFiles(t, t.TempDir(), rel, map[string]string{
		rel: "id: own-id\n",
		".copilot/sidebar-sessions-state/" + strings.Repeat("a", 64) + ".json": `{"cwd":"/srv/proj","sessionIds":["` +
			lower + `","own-id"]}`,
	}, parserkit.Options{})
	if len(rows) != 1 || rows[0].SessionID != "own-id" || rows[0].ProjectPath != "/srv/proj" {
		t.Errorf("rows %+v, want one of session own-id in /srv/proj", rows)
	}
}
