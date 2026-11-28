package codex

import (
	"path/filepath"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

func TestEveryRowOfAProjectsOwnConfigCarriesTheProject(t *testing.T) {
	homes := []struct {
		name    string
		project bool
		want    string
	}{
		{"a project's own config", true, "/srv/proj"},
		{"a home's config", false, ""},
	}
	documents := []struct{ name, text string }{
		{"a setting", "approval_policy = \"never\"\n"},
		{"a file that is not TOML", "x = \n"},
	}
	for _, home := range homes {
		for _, document := range documents {
			t.Run(home.name+" holding "+document.name, func(t *testing.T) {
				directory := t.TempDir()
				path := filepath.Join(directory, ".codex", "config.toml")
				if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := osfile.WriteFile(path, []byte(document.text), 0o600); err != nil {
					t.Fatal(err)
				}
				artifact := &input.Artifact{DiskPath: path, Original: "/srv/proj/.codex/config.toml",
					Rel: ".codex/config.toml", Home: &input.Home{DiskPath: directory, Original: "/srv/proj",
						Project: home.project}}
				var rows []timeline.Row
				if err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) {
					rows = append(rows, row)
				}); err != nil {
					t.Fatal(err)
				}
				if len(rows) != 1 || rows[0].ProjectPath != home.want {
					t.Errorf("got %+v, want one row with project %q", rows, home.want)
				}
			})
		}
	}
}
