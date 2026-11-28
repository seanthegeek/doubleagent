package ollama

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/parserkit/parsertest"
	"github.com/seanthegeek/doubleagent/internal/secrets"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

const profileRel = "Library/Application Support/Claude-3p/configLibrary/00000000-0000-4000-8000-000000000114.json"

// parseWithSetting writes text at rel in a new home and returns the text of
// the rows one parse gives, written under setting by the output stage.
func parseWithSetting(t *testing.T, setting secrets.Setting, rel, text string) []string {
	t.Helper()
	home := t.TempDir()
	path := filepath.Join(home, filepath.FromSlash(rel))
	if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := osfile.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	artifact := &input.Artifact{DiskPath: path, Original: "/home/u/" + rel, Rel: rel, Agent: "ollama",
		Home:     &input.Home{DiskPath: home, Original: "/home/u", User: "u", Host: "h", Secrets: secrets.NewRecorder(setting)},
		Manifest: jsonvalue.NewNull()}
	var texts []string
	err := parsertest.Parse(t, New(), artifact, parserkit.Options{}, func(row timeline.Row) { texts = append(texts, row.Text) })
	if err != nil {
		t.Fatal(err)
	}
	return texts
}

func TestAProfileThatIsNotJSONGivesTheReadersDetailUnlessWithheld(t *testing.T) {
	const position = "parser: " + profileRel + " is not readable JSON (invalid JSON at line 1, column 33"
	const detail = "invalid character 'Q' after object key:value pair"
	tests := []struct {
		name    string
		setting secrets.Setting
		want    string
	}{
		{"shown by default", secrets.Setting{}, position + ": " + detail + ")"},
		{"withheld as REDACTED", secrets.Setting{Withhold: true, Placeholder: secrets.DefaultPlaceholder},
			position + ": REDACTED)"},
		{"withheld as an empty placeholder", secrets.Setting{Withhold: true}, position + ")"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := parseWithSetting(t, test.setting, profileRel, `{"inferenceGatewayApiKey":"sk-x"Q}`)
			if !slices.Equal(got, []string{test.want}) {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestASettingsFileWithABytePastUTF8StillGivesItsRows(t *testing.T) {
	got := parseFile(t, ".ollama/config.json", "{\"integrations\":{\"x\":{\"automode\":true}},\"n\":\"\xff\"}")
	want := "permission setting: integrations.x.automode=true (from .ollama/config.json, file mtime)"
	if !slices.Equal(got, []string{want}) {
		t.Errorf("got %q, want %q", got, []string{want})
	}
	got = parseFile(t, profileRel, "{\"autoModeEnabled\":false,\"n\":\"\xff\"}")
	if len(got) != 1 || got[0][:len("permission setting: autoModeEnabled=false")] != "permission setting: autoModeEnabled=false" {
		t.Errorf("got %q, want the autoModeEnabled row", got)
	}
}

func TestASettingsFileThatCannotBeReadGivesItsReasonRow(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, ".ollama", "config.json")
	if err := osfile.MkdirAll(path, 0o700); err != nil {
		t.Fatal(err)
	}
	artifact := &input.Artifact{DiskPath: path, Original: "/h/.ollama/config.json", Rel: ".ollama/config.json",
		Agent: "ollama", Home: &input.Home{DiskPath: home}, Manifest: jsonvalue.NewNull()}
	var texts []string
	if err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) { texts = append(texts, row.Text) }); err != nil {
		t.Fatal(err)
	}
	if len(texts) != 1 || texts[0][:len(parserkit.ProblemPrefix+"config.json could not be read")] !=
		parserkit.ProblemPrefix+"config.json could not be read" {
		t.Errorf("got %q, want one could-not-be-read row", texts)
	}
}
