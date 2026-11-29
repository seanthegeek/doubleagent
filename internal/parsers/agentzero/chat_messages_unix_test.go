//go:build unix

package agentzero

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/input"
	"github.com/seanthegeek/doubleagent/internal/jsonvalue"
	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

func TestAMessageFileThatCannotBeLookedAtIsReportedAndTheChatStillRead(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a directory of mode 000")
	}
	home := t.TempDir()
	const rel = "agent-zero/usr/chats/ctx/chat.json"
	const history = `{"_cls": "History", "current": {"_cls": "Topic", "messages": [` +
		`{"_cls": "Message", "id": "t0", "ai": false, "content": {"tool_name": "x", "file": "1.txt"}}, ` +
		`{"_cls": "Message", "id": "t1", "ai": false, "content": {"tool_name": "y", "tool_result": "SECOND"}}]}}`
	writeFile(t, home, rel, `{"id": "ctx", "agents": [{"number": 0, "history": `+
		jsonvalue.NewString(history).JSON()+`}], "log": {"logs": [{"type": "tool", "id": "t0", "content": ""}, `+
		`{"type": "tool", "id": "t1", "content": "second item"}, {"type": "user", "id": "u2", "content": "THIRD"}]}}`)
	writeFile(t, home, "agent-zero/usr/chats/ctx/messages/1.txt", "FILE TEXT")
	messages := filepath.Join(home, "agent-zero", "usr", "chats", "ctx", "messages")
	if err := os.Chmod(messages, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(messages, 0o755) })
	if _, err := os.Lstat(filepath.Join(messages, "1.txt")); !os.IsPermission(err) {
		t.Skipf("the platform looked inside a directory of mode 000: %v", err)
	}
	artifact := &input.Artifact{DiskPath: filepath.Join(home, filepath.FromSlash(rel)), Rel: rel,
		Home: &input.Home{DiskPath: home}}
	var texts []string
	err := New().Parse(artifact, parserkit.Options{}, func(row timeline.Row) { texts = append(texts, row.Text) })
	want := []string{"chat start", "{}", "", "{}", "SECOND", "THIRD",
		"parser: 1.txt could not be read (permission denied)"}
	if err != nil || !slices.Equal(texts, want) {
		t.Errorf("rows %q, error %v; want %q", texts, err, want)
	}
}

func TestAMessageFileIsNeverReadThroughALinkedMessagesDirectory(t *testing.T) {
	tests := []struct {
		name, want string
		linked     bool
	}{
		{"a messages directory beside the chat is read", "kept", false},
		{"a link to a directory outside the home reads nothing", "", true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := t.TempDir()
			const rel = "usr/chats/ctx/chat.json"
			writeFile(t, home, rel, "{}")
			if test.linked {
				outside := t.TempDir()
				writeFile(t, outside, "1.txt", "kept")
				if err := os.Symlink(outside, filepath.Join(home, "usr", "chats", "ctx", "messages")); err != nil {
					t.Fatal(err)
				}
			} else {
				writeFile(t, home, "usr/chats/ctx/messages/1.txt", "kept")
			}
			artifact := &input.Artifact{DiskPath: filepath.Join(home, filepath.FromSlash(rel)), Rel: rel,
				Home: &input.Home{DiskPath: home}}
			state := &chat{messages: messagesBeside(artifact)}
			content := jsonvalue.NewObject(jsonvalue.Member{Key: "file", Value: jsonvalue.NewString("1.txt")})
			if got := namedFileText(state, content); got != test.want || len(state.problems) > 0 {
				t.Errorf("got %q, problems %v; want %q", got, state.problems, test.want)
			}
		})
	}
}
