package openclaw

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
	"github.com/seanthegeek/doubleagent/internal/zstdframe"
)

// describedRows returns each row New gives the file at rel under home as
// "<time>|<session>|<project>|<line>|<text>".
func describedRows(t *testing.T, home, rel string) []string {
	t.Helper()
	artifact := &input.Artifact{DiskPath: filepath.Join(home, filepath.FromSlash(rel)), Original: "/home/u/" + rel,
		Rel: rel, Agent: "openclaw", Home: &input.Home{DiskPath: home, Original: "/home/u", User: "u", Host: "h"},
		Manifest: jsonvalue.NewNull()}
	var rows []string
	if err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) {
		rows = append(rows, row.TimestampUTC+"|"+row.SessionID+"|"+row.ProjectPath+"|"+
			strconv.Itoa(row.SourceLine)+"|"+row.Text)
	}); err != nil {
		t.Fatal(err)
	}
	return rows
}

// A transcript file that starts as a zstd frame and does not decode is one
// whole-file row, worded as a database blob that does not decode is.
func TestATranscriptThatDoesNotDecompressIsOneWholeFileRow(t *testing.T) {
	const rel = ".openclaw/sessions/x.jsonl.reset.2026-01-01T00-00-00.000Z.zst"
	home := t.TempDir()
	writeHomeFile(t, home, rel, zstdframe.Magic+"garbagegarbage")
	want := []string{"|x||0|parser: could not be decompressed (zstd: corrupt data (unknown dictionary))"}
	if got := describedRows(t, home, rel); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// A transcript's name is looked up among the sessionId values of
// sessions.json ignoring ASCII case, and its rows take the spelling the
// file gives, unless two values differ only in case; the header's id, when
// there is one, replaces it.
func TestATranscriptNameFindsItsSessionKeyInAnyCase(t *testing.T) {
	const user = `{"type":"message","timestamp":"2026-01-01T00:00:00Z","message":{"role":"user","content":"hi"}}`
	tests := []struct {
		name, file, index, lines, want string
	}{
		{"the same spelling", "abc", `{"k":{"sessionId":"abc"}}`, user, "abc|session start: key=k"},
		{"a name in upper case", "ABC", `{"k":{"sessionId":"abc"}}`, user, "abc|session start: key=k"},
		{"a sessionId in upper case", "abc", `{"k":{"sessionId":"ABC"}}`, user, "ABC|session start: key=k"},
		{"two sessionIds differing in case", "Abc", `{"k":{"sessionId":"abc"},"j":{"sessionId":"ABC"}}`, user,
			"Abc|session start:"},
		{"a header naming the id", "ABC", `{"k":{"sessionId":"abc"}}`,
			`{"type":"session","id":"abc","timestamp":"2026-01-01T00:00:00Z"}`, "abc|session start: key=k"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			writeHomeFile(t, home, ".openclaw/sessions/sessions.json", test.index)
			writeHomeFile(t, home, ".openclaw/sessions/"+test.file+".jsonl", test.lines+"\n")
			fields := strings.Split(describedRows(t, home, ".openclaw/sessions/"+test.file+".jsonl")[0], "|")
			if got := fields[1] + "|" + fields[4]; got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}
