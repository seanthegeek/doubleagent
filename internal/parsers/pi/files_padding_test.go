package pi

import (
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/parserkit/parsertest"
)

func TestADebugMessageLinePaddedWithAFormFeedOrVerticalTabGivesItsRow(t *testing.T) {
	for name, padding := range map[string]string{"form feed": "\f", "vertical tab": "\v"} {
		t.Run(name, func(t *testing.T) {
			log := "Debug output at 2026-01-02T03:04:05.000Z\n=== Agent messages (JSONL) ===\n" +
				padding + `{"role":"user","content":"padded hello"}` + padding + "\n"
			rows := parsertest.RowsAt(t, New(), ".pi/agent/pi-debug.log", log)
			for _, row := range rows {
				if strings.Contains(row.Text, "padded hello") && !strings.HasPrefix(row.Text, "parser:") {
					return
				}
			}
			t.Errorf("no row holds the padded message: %+v", rows)
		})
	}
}
