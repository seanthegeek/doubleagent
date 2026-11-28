package qwencode

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

func TestATodoFilesSessionIsItsSessionIDElseItsNameAndDefaultNamesNone(t *testing.T) {
	const item = `"todos": [{"content": "x", "status": "pending", "id": "1"}]`
	tests := []struct{ name, file, text string }{
		{"s", "Other.json", `{"sessionId": "s", ` + item + `}`},
		{"Other", "Other.json", `{` + item + `}`},
		{"", "default.json", `{` + item + `}`},
		{"", "Default.json", `{` + item + `}`},
		{"", "default.json", `{"sessionId": "default", ` + item + `}`},
		{"", "Default.json", `[]`},
		{"Other", "Other.json", `[]`},
	}
	for _, test := range tests {
		t.Run(test.file+" holding "+test.text, func(t *testing.T) {
			rel := ".qwen/todos/" + test.file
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
				got = append(got, row.SessionID)
			}); err != nil {
				t.Fatal(err)
			}
			if want := []string{test.name}; !slices.Equal(got, want) {
				t.Errorf("session ids %q, want %q", got, want)
			}
		})
	}
}
