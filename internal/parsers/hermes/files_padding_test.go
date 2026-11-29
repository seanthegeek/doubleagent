package hermes

import (
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/parserkit/parsertest"
)

func TestATrajectoryLinePaddedWithAFormFeedOrVerticalTabGivesItsRows(t *testing.T) {
	for name, padding := range map[string]string{"form feed": "\f", "vertical tab": "\v"} {
		t.Run(name, func(t *testing.T) {
			line := padding + `{"timestamp":"2026-01-02T03:04:05","model":"m","completed":true,` +
				`"conversations":[{"from":"human","value":"padded hello"}]}` + padding + "\n"
			rows := parsertest.RowsAt(t, New(), "trajectory_samples.jsonl", line)
			for _, row := range rows {
				if strings.Contains(row.Text, "padded hello") && !strings.HasPrefix(row.Text, "parser:") {
					return
				}
			}
			t.Errorf("no row holds the padded entry: %+v", rows)
		})
	}
}
