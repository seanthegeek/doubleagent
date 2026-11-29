//go:build unix

package agentzero

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

func TestAChatThatCannotBeLookedForIsReportedAndTheOtherChatsStillRead(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a directory of mode 000")
	}
	home := t.TempDir()
	const rel = "plugins/_telegram_integration/state.json"
	writeFile(t, home, rel, `{"chats": {"bot:u1:c1": "hidden", "bot:u2:c2": "gone", "bot:u3:c3": "kept"}}`)
	writeFile(t, home, "chats/hidden/chat.json", `{"id": "hidden"}`)
	writeFile(t, home, "chats/kept/chat.json", `{"id": "kept"}`)
	hidden := filepath.Join(home, "chats", "hidden")
	if err := os.Chmod(hidden, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(hidden, 0o700) })
	if _, err := os.Lstat(filepath.Join(hidden, "chat.json")); !os.IsPermission(err) {
		t.Skipf("the platform looked inside a directory of mode 000: %v", err)
	}
	artifact := &input.Artifact{DiskPath: filepath.Join(home, filepath.FromSlash(rel)),
		Original: "/alice/" + rel, Rel: rel, Home: &input.Home{DiskPath: home, User: "alice"}}
	var texts []string
	err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) { texts = append(texts, row.Text) })
	want := []string{"session deleted: telegram bot bot chat c2 user u2 ctxid gone " +
		"(from state.json, no chat.json in the input, file mtime)",
		"parser: chat.json could not be read (permission denied)"}
	if err != nil || !slices.Equal(texts, want) {
		t.Errorf("rows %q, error %v; want %q", texts, err, want)
	}
}
