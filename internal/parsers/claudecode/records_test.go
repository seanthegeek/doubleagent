package claudecode

import (
	"slices"
	"strings"
	"testing"
)

func TestABridgeSequenceNumberChangesByJSONEquality(t *testing.T) {
	const rel = ".claude/projects/-w-p/0b9e1c2d-3f4a-4b5c-8d6e-7f8091a2b3c4.jsonl"
	tests := []struct {
		name   string
		values []string
		want   []string
	}{
		{"one number written two ways", []string{"1", "1.0"}, []string{"1"}},
		{"a large number written two ways", []string{"1e400", "10e399"}, []string{"1e400"}},
		{"a number then true", []string{"1", "true"}, []string{"1", "true"}},
		{"false then zero", []string{"false", "0"}, []string{"false", "0"}},
		{"two numbers", []string{"1", "2"}, []string{"1", "2"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			var lines []string
			for _, value := range test.values {
				lines = append(lines, `{"type":"bridge-session","sessionId":"s1","bridgeSessionId":"b1","lastSequenceNum":`+
					value+`}`)
			}
			var got []string
			for _, text := range parsedTexts(t, rel, strings.Join(lines, "\n")+"\n") {
				if sequence, ok := strings.CutPrefix(text, "remote control: bridge session b1 lastSequenceNum="); ok {
					got = append(got, sequence)
				}
			}
			if !slices.Equal(got, test.want) {
				t.Errorf("bridge rows for %q, want %q", got, test.want)
			}
		})
	}
}
