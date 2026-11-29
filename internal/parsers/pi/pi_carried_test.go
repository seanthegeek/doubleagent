package pi

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

// carriedRows writes files under a new home and returns the row texts of
// the parse of rel.
func carriedRows(t *testing.T, rel string, files map[string]string) []string {
	t.Helper()
	home := t.TempDir()
	for name, text := range files {
		writeHomeFile(t, home, name, text)
	}
	artifact := &input.Artifact{DiskPath: filepath.Join(home, filepath.FromSlash(rel)), Rel: rel,
		Original: "/home/u/" + rel, Home: &input.Home{DiskPath: home, Original: "/home/u"}, Manifest: jsonvalue.NewNull()}
	var texts []string
	if err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) { texts = append(texts, row.Text) }); err != nil {
		t.Fatal(err)
	}
	return texts
}

// A fork's parent session path and a bug report's id are each written into
// two rows, so a long one is cut alike in both, with one problem row.
func TestAValueWrittenIntoTwoRowsIsCutAlikeInBoth(t *testing.T) {
	const directory = ".pi/agent/sessions/d/"
	fork := func(parent string) map[string]string {
		return map[string]string{
			directory + "parent.jsonl": sessionText("P", "", "e1"),
			directory + "fork.jsonl":   sessionText("F", parent, "e1", "own"),
		}
	}
	bug := func(identifier string) map[string]string {
		return map[string]string{"pi-bug-report-a.zip": string(zipOf(t,
			[2]string{"report.json", `{"id":"` + identifier + `","session":{"id":"s1"}}`},
			[2]string{"diagnostics.json", `{}`}, [2]string{"summary.md", "sum"}))}
	}
	longPath := "/home/u/" + strings.Repeat("a", 8192) + "/" + directory + "parent.jsonl"
	longID := strings.Repeat("r", 8192)
	tests := []struct {
		name, rel, value, problem string
		files                     map[string]string
		prefixes                  []string
	}{
		{"a short parent path", directory + "fork.jsonl", "/home/u/" + directory + "parent.jsonl", "",
			fork("/home/u/" + directory + "parent.jsonl"), []string{"session start:", "fork:"}},
		{"a long parent path", directory + "fork.jsonl", longPath,
			"parser: parentSession longer than 4096 bytes, cut to 4096 bytes (1 time)",
			fork(longPath), []string{"session start:", "fork:"}},
		{"a short bug report id", "pi-bug-report-a.zip", "r1", "", bug("r1"),
			[]string{"bug report: ", "bug report summary: "}},
		{"a long bug report id", "pi-bug-report-a.zip", longID,
			"parser: bug report id longer than 4096 bytes, cut to 4096 bytes (1 time)", bug(longID),
			[]string{"bug report: ", "bug report summary: "}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			texts := carriedRows(t, test.rel, test.files)
			shown := map[string]bool{}
			problems := 0
			for _, text := range texts {
				for _, prefix := range test.prefixes {
					if strings.HasPrefix(text, prefix) {
						shown[prefix] = true
						if whole := strings.Contains(text, test.value); whole != (test.problem == "") {
							t.Errorf("%q holds the whole value: %v", prefix, whole)
						}
					}
				}
				if strings.Contains(text, "longer than") {
					problems++
					if text != test.problem {
						t.Errorf("problem %q, want %q", text, test.problem)
					}
				}
			}
			if len(shown) != len(test.prefixes) || problems != min(1, len(test.problem)) {
				t.Errorf("rows %d of %d, problems %d", len(shown), len(test.prefixes), problems)
			}
		})
	}
}
