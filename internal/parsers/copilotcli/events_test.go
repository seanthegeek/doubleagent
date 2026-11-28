package copilotcli

import (
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/parserkit"
)

func TestAToolStartGivesOneRowPerCallID(t *testing.T) {
	const (
		start = `{"type":"tool.execution_start","data":{"toolName":"bash","arguments":{"command":"ls"}}}` + "\n"
		named = `{"type":"tool.execution_start","data":{"toolCallId":"c1","toolName":"bash",` +
			`"arguments":{"command":"ls"}}}` + "\n"
		request = `{"type":"assistant.message","data":{"toolRequests":[{"toolCallId":"c1","name":"bash",` +
			`"arguments":{"command":"ls"}}]}}` + "\n"
	)
	tests := []struct {
		name, text string
		want       []string
	}{
		{"two starts with no call id give two rows", start + start, []string{"ls", "ls"}},
		{"two starts of one call id give one row", named + named, []string{"ls"}},
		{"a start of a requested call id gives none", request + named, []string{"ls"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := parseWith(t, sessionDir+"events.jsonl", test.text, parserkit.Options{})
			if !slices.Equal(got, test.want) {
				t.Errorf("rows %q, want %q", got, test.want)
			}
		})
	}
}
