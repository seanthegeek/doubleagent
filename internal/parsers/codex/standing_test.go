package codex

import (
	"path/filepath"
	"slices"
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

func TestConfigSettingsComeInByteOrderOfKeyWithinEachPath(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, ".codex", "config.toml")
	if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	text := "approval_policy = \"never\"\n[projects.\"/srv/zeta\"]\ntrust_level = \"trusted\"\n" +
		"[projects.\"/srv/alpha\"]\ntrust_level = \"untrusted\"\n" +
		"[mcp_servers.zulu.tools.write_file]\napproval_mode = \"approve\"\n" +
		"[mcp_servers.zulu.tools.delete_file]\napproval_mode = \"prompt\"\n"
	if err := osfile.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	artifact := &input.Artifact{DiskPath: path, Original: "/home/alice/.codex/config.toml",
		Rel: ".codex/config.toml", Home: &input.Home{DiskPath: directory, Original: "/home/alice"}}
	var got []string
	if err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) {
		got = append(got, row.Text)
	}); err != nil {
		t.Fatal(err)
	}
	const source = " (from .codex/config.toml, file mtime)"
	want := []string{
		"permission setting: approval_policy=never" + source,
		"permission setting: projects./srv/alpha.trust_level=untrusted" + source,
		"permission setting: projects./srv/zeta.trust_level=trusted" + source,
		"permission setting: mcp_servers.zulu.tools.delete_file.approval_mode=prompt" + source,
		"permission setting: mcp_servers.zulu.tools.write_file.approval_mode=approve" + source,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %q\nwant %q", got, want)
	}
}
