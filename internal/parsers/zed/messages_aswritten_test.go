package zed

import (
	"slices"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/parserkit"
	"github.com/seanthegeek/doubleagent/internal/timeline"
)

func TestAMessageIsShownAsWrittenAndItsRoleChoosesTheTurnInAnyCase(t *testing.T) {
	tests := []struct {
		name, message string
		want          item
	}{
		{"a Resume message keeps its spelling", `"Resume"`, item{turnType: timeline.TurnSystem, text: "Resume"}},
		{"an unknown role is shown as written", `{"role": "Tool", "text": "t"}`,
			item{turnType: timeline.TurnSystem, text: "Tool: t"}},
		{"a capitalised user role is the user's", `{"role": "User", "text": "u"}`,
			item{turnType: timeline.TurnUser, text: "u"}},
		{"a capitalised assistant role is the assistant's", `{"role": "ASSISTANT", "text": "a"}`,
			item{turnType: timeline.TurnAssistant, text: "a"}},
		{"a lower-case role is unchanged", `{"role": "system", "text": "s"}`,
			item{turnType: timeline.TurnSystem, text: "system: s"}},
		{"a segment type in another case is read", `{"role": "user", "segments": [{"type": "TEXT", "text": "x"}]}`,
			item{turnType: timeline.TurnUser, text: "x"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var problems parserkit.Problems
			got := New().messages(decoded(t, `{"messages": [`+test.message+`]}`), 1, &problems)
			if !slices.Equal(got, []item{test.want}) || len(problems) > 0 {
				t.Errorf("items %+v, problems %v; want %+v", got, problems, test.want)
			}
		})
	}
}
