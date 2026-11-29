package openclaw

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

// writeHomeFile writes text at rel under home.
func writeHomeFile(t *testing.T, home, rel, text string) {
	t.Helper()
	path := filepath.Join(home, filepath.FromSlash(rel))
	if err := osfile.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := osfile.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// parseInHome returns the texts of the rows subject gives the file at rel
// under home.
func parseInHome(t *testing.T, subject *Parser, home *input.Home, rel string) []string {
	t.Helper()
	artifact := &input.Artifact{DiskPath: filepath.Join(home.DiskPath, filepath.FromSlash(rel)),
		Original: "/home/u/" + rel, Rel: rel, Agent: "openclaw", Home: home, Manifest: jsonvalue.NewNull()}
	var texts []string
	if err := subject.Parse(artifact, parserkit.Options{}, func(row timeline.Row) { texts = append(texts, row.Text) }); err != nil {
		t.Fatal(err)
	}
	return texts
}

// parseHomeFile returns the texts of the rows subject gives the file at
// rel under the directory home, read as a home of its own.
func parseHomeFile(t *testing.T, subject *Parser, home, rel string) []string {
	t.Helper()
	return parseInHome(t, subject, &input.Home{DiskPath: home, Original: "/home/u", User: "u", Host: "h"}, rel)
}

// Every transcript beside a legacy sessions.json asks it for its session
// key, so the file is read once per home, not once per transcript; a new
// collection's home reads it again.
func TestALegacySessionsFileIsReadOncePerHome(t *testing.T) {
	const transcripts = 12
	directory := t.TempDir()
	var members []string
	for i := range transcripts {
		members = append(members, `"agent:main:k`+strconv.Itoa(i)+`": {"sessionId": "s`+strconv.Itoa(i)+`"}`)
		writeHomeFile(t, directory, ".openclaw/sessions/s"+strconv.Itoa(i)+".jsonl",
			`{"type":"session","id":"s`+strconv.Itoa(i)+`","timestamp":"2026-01-02T03:04:05.000Z"}`+"\n")
	}
	writeHomeFile(t, directory, ".openclaw/sessions/sessions.json", "{"+strings.Join(members, ", ")+"}")
	subject := New()
	subject.Work = parserkit.CountingWork()
	home := &input.Home{DiskPath: directory, Original: "/home/u", User: "u", Host: "h"}
	for i := range transcripts {
		rows := parseInHome(t, subject, home, ".openclaw/sessions/s"+strconv.Itoa(i)+".jsonl")
		if key := "key=agent:main:k" + strconv.Itoa(i); !strings.Contains(strings.Join(rows, "\n"), key) {
			t.Errorf("transcript %d gave %q, want its session's %s", i, rows, key)
		}
	}
	if reads := subject.Work.Count("sessions.json reads"); reads != 1 {
		t.Errorf("sessions.json read %d times for %d transcripts, want once", reads, transcripts)
	}
	writeHomeFile(t, directory, ".openclaw/sessions/sessions.json", "[]")
	got := parseHomeFile(t, subject, directory, ".openclaw/sessions/s0.jsonl")
	if reads := subject.Work.Count("sessions.json reads"); reads != 2 {
		t.Errorf("a new home gave %d reads in all, want 2", reads)
	}
	if want := "parser: sessions.json is not a JSON object"; !strings.Contains(strings.Join(got, "\n"), want) {
		t.Errorf("rows %q, want the new home's %q", got, want)
	}
}

func TestTranscriptEntriesOfTheWrongKindAreReported(t *testing.T) {
	tests := []struct {
		name, line, want string
	}{
		{"content blocks that are not objects",
			`{"type": "message", "message": {"role": "assistant", "content": [{"type": "text", "text": "ok"}, 7]}}`,
			"parser: content holds 1 entry that is not a JSON object"},
		{"an assistant content that is an object",
			`{"type": "message", "message": {"role": "assistant", "content": {"type": "text", "text": "hi"}}}`,
			"parser: content is not a JSON array"},
		{"an assistant content that is a number",
			`{"type": "message", "message": {"role": "assistant", "content": 5}}`, "parser: content is not a JSON array"},
		{"a cold archive event whose row is not an object", `{"kind": "event", "row": 7}`,
			"parser: row is not a JSON object"},
		{"a cold archive event whose event_json is not an object",
			`{"kind": "event", "row": {"seq": 1, "event_json": "[1]"}}`, "parser: event_json is not a JSON object"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			writeHomeFile(t, home, ".openclaw/sessions/s1.jsonl", test.line+"\n")
			rows := parseHomeFile(t, New(), home, ".openclaw/sessions/s1.jsonl")
			if !slices.Contains(rows, test.want) {
				t.Errorf("rows %q lack %q", rows, test.want)
			}
		})
	}
}

func TestAnAssistantContentThatIsTextNullOrAbsentIsNoProblem(t *testing.T) {
	for _, content := range []string{`, "content": "hi"`, `, "content": null`, ``} {
		home := t.TempDir()
		writeHomeFile(t, home, ".openclaw/sessions/s1.jsonl",
			`{"type": "message", "message": {"role": "assistant"`+content+`}}`+"\n")
		for _, row := range parseHomeFile(t, New(), home, ".openclaw/sessions/s1.jsonl") {
			if strings.HasPrefix(row, "parser:") {
				t.Errorf("content%s gave %q", content, row)
			}
		}
	}
}
