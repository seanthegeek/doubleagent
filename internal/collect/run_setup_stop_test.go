package collect

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/runlog"
)

func TestAfterAStopRequestTheOutputsTakeOnlyTheClosingLines(t *testing.T) {
	outDir := t.TempDir()
	root := fixtureImage(t)
	state, err := prepareRun(testOptions(root, outDir), testHost(t), io.Discard,
		runlog.NewConsole(io.Discard, io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	if err := state.openOutputs(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	state.watchStop(ctx)
	if err := state.log.Line("copy failed: x"); !errors.Is(err, context.Canceled) {
		t.Errorf("a step line after the stop gave %v, want the stop's error", err)
	}
	home := state.options.Root + "/home/alice"
	err = state.collector.WriteReadError("alice", home, home, "permission denied")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("an error_read row after the stop gave %v, want the stop's error", err)
	}
	state.line("interrupted")
	state.cleanup(ctx)
	logText, err := os.ReadFile(state.logPath)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := os.ReadFile(state.manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Split(strings.TrimSuffix(string(logText), "\n"), "\n"); len(lines) != 1 ||
		!strings.HasSuffix(lines[0], " interrupted") || len(rows) != 0 {
		t.Errorf("log %q and manifest %q, want the interrupted line alone and no row", logText, rows)
	}
}
