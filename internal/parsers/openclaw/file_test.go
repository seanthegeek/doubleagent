package openclaw

import (
	"path/filepath"
	"slices"
	"strconv"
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
