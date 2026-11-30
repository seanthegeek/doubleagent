package collect

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seanthegeek/doubleagent/internal/syspath"
)

func TestTheFirstStopRequestCancelsTheRunAndTheSecondEndsIt(t *testing.T) {
	cases := []struct {
		name                    string
		requests                int
		wantCancelled, wantEnds bool
	}{
		{"no stop request does neither", 0, false, false},
		{"one stop request cancels the run and leaves the process", 1, true, false},
		{"a second stop request ends the process", 2, true, true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			caught, released, relayed := make(chan os.Signal, 2), make(chan struct{}), make(chan struct{})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			ends := 0
			go func() {
				defer close(relayed)
				relayStops(caught, released, cancel, func() { ends++ })
			}()
			for range testCase.requests {
				caught <- os.Interrupt
			}
			if testCase.wantCancelled {
				select {
				case <-ctx.Done():
				case <-time.After(stallLimit):
					t.Fatal("the stop request did not cancel the run")
				}
			}
			if !testCase.wantEnds {
				close(released)
			}
			select {
			case <-relayed:
			case <-time.After(stallLimit):
				t.Fatal("the relay had not returned")
			}
			if cancelled := ctx.Err() != nil; cancelled != testCase.wantCancelled || (ends == 1) != testCase.wantEnds {
				t.Errorf("cancelled %v and ended %d times, want %v and %v", cancelled, ends,
					testCase.wantCancelled, testCase.wantEnds)
			}
		})
	}
}

// endedRun is what a second stop request found when it ended the process:
// the exit code it gave and the run's outputs and last log line then.
type endedRun struct {
	code     int
	names    []string
	lastLine string
}

// endRun records what the process would leave if it ended with code now, as
// a second stop request ends it from its own goroutine: the outputs in
// outDir but the staging directory, which the run may be removing, and the
// last line of the log.
func endRun(outDir string, code int) endedRun {
	ended := endedRun{code: code}
	entries, _ := os.ReadDir(outDir)
	for _, entry := range entries {
		if name := entry.Name(); !strings.HasPrefix(name, ".stage-") {
			ended.names = append(ended.names, name)
		}
	}
	text, _ := os.ReadFile(filepath.Join(outDir, runName()+".log"))
	lines := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
	ended.lastLine = lines[len(lines)-1]
	return ended
}

// renameStopped returns a move of the archive that calls requests during its
// first try and fails its first failures tries.
func renameStopped(failures int, requests func()) func(oldPath, newPath string) error {
	attempts := 0
	return func(oldPath, newPath string) error {
		if attempts++; attempts == 1 {
			requests()
		}
		if attempts <= failures {
			return &os.LinkError{Op: "rename", Old: syspath.ToNative(oldPath),
				New: syspath.ToNative(newPath), Err: errors.New("in use")}
		}
		return os.Rename(oldPath, newPath)
	}
}

// secondStopHost returns a test host whose second stop request comes once
// the sidecar is written (atSidecar) or during the archive's first move, of
// which failures fail; the request cancels the run first. It returns what
// the request found when it ended the process, and whether the move's hold
// was held as the request came.
func secondStopHost(t *testing.T, outDir string, cancel context.CancelFunc, failures int,
	atSidecar bool,
) (environment, <-chan endedRun, *bool) {
	ended := make(chan endedRun, 1)
	host := testHost(t)
	host.sleep = func(time.Duration) {}
	host.stops = newSecondStop(func(code int) { ended <- endRun(outDir, code) })
	// Before the move nothing holds the request, so it ends the process
	// there and then; during the move it waits on its own goroutine, as the
	// signal relay's does.
	host.reached = func(point string) {
		if point == sidecarWritten && atSidecar {
			cancel()
			host.stops.end()
		}
	}
	// The hold is taken before the move's first try, so it is held as the
	// request comes, however the goroutines are scheduled.
	held := true
	host.rename = renameStopped(failures, func() {
		cancel()
		if host.stops.moving.TryLock() {
			host.stops.moving.Unlock()
			held = false
		}
		go host.stops.end()
	})
	return host, ended, &held
}

func TestASecondStopRequestWaitsOnlyForTheArchivesMove(t *testing.T) {
	name := runName()
	stopped := []string{name + ".collection.json", name + ".log", name + ".manifest.jsonl",
		name + ".tar.gz.partial", name + ".tar.gz.sha256"}
	moved := []string{name + ".collection.json", name + ".log", name + ".manifest.jsonl",
		name + ".tar.gz", name + ".tar.gz.sha256"}
	cases := []struct {
		name string
		// failures is how many moves fail; the second request comes during
		// the first, or, with none made yet, once the sidecar is written.
		failures  int
		atSidecar bool
		want      endedRun
	}{
		{"a second request before the move ends the process at once with 130", 0, true,
			endedRun{ExitInterrupted, stopped, "Archiving"}},
		{"a second request during a move that is tried again ends it with 0 once the archive has its name",
			1, false, endedRun{ExitOK, moved, "done: "}},
		{"a second request during a move that fails ends it with 2 once the archive is kept complete",
			100, false, endedRun{ExitFatal, stopped, "FATAL: archive not moved to its name: "}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			outDir := longTempDir(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			host, ended, held := secondStopHost(t, outDir, cancel, testCase.failures, testCase.atSidecar)
			var stdout, stderr bytes.Buffer
			runCollection(ctx, testOptions(fixtureImage(t), outDir), host, &stdout, &stderr)
			var got endedRun
			select {
			case got = <-ended:
			case <-time.After(stallLimit):
				t.Fatal("the second stop request never ended the process")
			}
			if !testCase.atSidecar && !*held {
				t.Error("the second request came during the move with nothing holding it")
			}
			if got.code != testCase.want.code || strings.Join(got.names, " ") != strings.Join(testCase.want.names, " ") ||
				!strings.Contains(got.lastLine, " "+testCase.want.lastLine) {
				t.Errorf("the process ended with %d, outputs %v and the log ending %q; want %d, %v and %q",
					got.code, got.names, got.lastLine, testCase.want.code, testCase.want.names, testCase.want.lastLine)
			}
		})
	}
}

// runStopped runs a collection under ctx and returns its exit code, failing
// the test when the run has not returned within stopLimit.
func runStopped(t *testing.T, ctx context.Context, options Options, host environment, stderr stalledConsole) int {
	t.Helper()
	codes := make(chan int, 1)
	go func() { codes <- runCollection(ctx, options, host, &bytes.Buffer{}, stderr) }()
	select {
	case code := <-codes:
		return code
	case <-time.After(stopLimit):
		t.Fatalf("the stopped run had not returned after %v: it waits for its console", stopLimit)
	}
	return 0
}

// stopLimit bounds a run stopped over a stalled console, well inside the
// console wait of stallLimit the run is given.
const stopLimit = 10 * time.Second

func TestAStopRequestEndsTheRunWithoutWaitingForAStalledConsole(t *testing.T) {
	cases := []struct {
		name      string
		inventory bool
		stopPoint string
		wantCode  int
	}{
		{"a stop request as archiving starts", false, archiveStarted, ExitInterrupted},
		{"a stop request once the done line is logged", false, doneLogged, ExitOK},
		{"a stop request while the inventory waits for the console", true, consoleFlushing, ExitInterrupted},
	}
	for _, testCase := range cases {
		t.Run(testCase.name+" ends the run without the console's wait", func(t *testing.T) {
			stalled := stalledConsole{release: make(chan struct{})}
			defer close(stalled.release)
			options := testOptions(fixtureImage(t), longTempDir(t))
			options.Quiet, options.Inventory = false, testCase.inventory
			if testCase.inventory {
				options.OutDir = ""
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			host := testHost(t)
			host.consoleLimit = stallLimit
			host.reached = func(point string) {
				if point == testCase.stopPoint {
					cancel()
				}
			}
			if code := runStopped(t, ctx, options, host, stalled); code != testCase.wantCode {
				t.Errorf("exit code %d, want %d", code, testCase.wantCode)
			}
		})
	}
}
