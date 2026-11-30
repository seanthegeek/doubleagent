package collect

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/collect/imagetest"
	"github.com/seanthegeek/doubleagent/internal/follow"
	"github.com/seanthegeek/doubleagent/internal/fsmeta"
)

// stoppedRun is what one run over an image left: its exit code and
// standard output, its log lines and manifest rows (atime masked, since a
// read can move it between runs), its staged files under -k by archive
// path with their size and hash, how many times it asked the opener
// whether to stop, how many of those came after the stop, and the paths
// opened after the stop.
type stoppedRun struct {
	code       int
	stdout     string
	log        []string
	rows       []string
	staged     map[string]string
	checks     int
	lateChecks int
	openedLate []string
}

// stagedFiles returns the regular files and links under the staging
// directory's fs, by their path below the staging directory, each with its
// size and hash or its link target; nil when no staging directory is left.
func stagedFiles(t *testing.T, outDir string) map[string]string {
	t.Helper()
	stages, _ := filepath.Glob(filepath.Join(outDir, ".stage-*"))
	if len(stages) == 0 {
		return nil
	}
	staged := map[string]string{}
	err := filepath.WalkDir(filepath.Join(stages[0], "fs"), func(path string, entry fs.DirEntry,
		err error,
	) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, _ := filepath.Rel(stages[0], path)
		relative = filepath.ToSlash(relative)
		if entry.Type()&fs.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			staged[relative] = "link " + target
			return err
		}
		content, err := os.ReadFile(path)
		sum := sha256.Sum256(content)
		staged[relative] = strconv.Itoa(len(content)) + " " + hex.EncodeToString(sum[:])
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return staged
}

// readRunFiles fills run with the log, the manifest and the staging tree
// the run left in outDir.
func readRunFiles(t *testing.T, outDir string, run *stoppedRun) {
	t.Helper()
	for suffix, lines := range map[string]*[]string{".log": &run.log, ".manifest.jsonl": &run.rows} {
		names, _ := filepath.Glob(filepath.Join(outDir, "*"+suffix))
		if len(names) != 1 {
			t.Fatalf("the run left the %s files %v, want one", suffix, names)
		}
		text, err := os.ReadFile(names[0])
		if err != nil {
			t.Fatal(err)
		}
		if trimmed := strings.TrimSuffix(string(text), "\n"); trimmed != "" {
			*lines = strings.Split(trimmed, "\n")
		}
	}
	for i, row := range run.rows {
		var fields map[string]any
		if err := json.Unmarshal([]byte(row), &fields); err != nil {
			t.Fatalf("manifest row %d is not JSON: %v: %q", i, err, row)
		}
		fields["atime"] = 0
		masked, _ := json.Marshal(fields)
		run.rows[i] = string(masked)
	}
	run.staged = stagedFiles(t, outDir)
}

// runStoppingAt runs a collection over root into outDir, emptied first, with
// options and returns what it left; with stopAt above 0 the run is stopped
// at its stopAt-th question to the opener, as a stop request arriving at
// that moment would. Every open the opener makes is seen through its Admit,
// which the opener asks only after the system's open, so an open its own
// check let past a stop shows up there.
func runStoppingAt(t *testing.T, root, outDir string, options Options, stopAt int) stoppedRun {
	t.Helper()
	if err := os.RemoveAll(outDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(outDir, 0o700); err != nil {
		t.Fatal(err)
	}
	options.Root, options.OutDir = root, outDir
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var run stoppedRun
	host := testHost(t)
	host.confine = func(string, func(string)) (*follow.Confinement, error) { return nil, nil }
	host.watch = func(opener *fsmeta.Opener) {
		stop := opener.Stop
		opener.Stop = func() error {
			if run.checks++; stopAt > 0 && run.checks > stopAt {
				run.lateChecks++
			} else if stopAt > 0 && run.checks == stopAt {
				cancel()
			}
			return stop()
		}
		opener.Admit = func(path string, _ uintptr) error {
			if ctx.Err() != nil {
				run.openedLate = append(run.openedLate, path)
			}
			return nil
		}
	}
	var stdout, stderr bytes.Buffer
	run.code = runCollection(ctx, options, host, &stdout, &stderr)
	run.stdout = stdout.String()
	if !options.Inventory {
		readRunFiles(t, outDir, &run)
	}
	return run
}

// closingLine reports whether line, a log line with its time, is one a run
// writes as it ends whatever stopped it (runlog.Log.Final).
func closingLine(line string) bool {
	_, text, _ := strings.Cut(line, " ")
	return text == "interrupted" || strings.HasPrefix(text, "access times not held: ") ||
		strings.HasPrefix(text, "FATAL: ") || strings.HasPrefix(text, "staging directory not removed: ")
}

// stopSample returns the questions to stop a run of total questions at:
// each of the first ten, about forty spread over the rest, and the last two.
func stopSample(total int) []int {
	var sample []int
	for n := 1; n <= min(10, total); n++ {
		sample = append(sample, n)
	}
	for n := 11; n < total-1; n += max(1, total/40) {
		sample = append(sample, n)
	}
	for n := max(11, total-1); n <= total; n++ {
		sample = append(sample, n)
	}
	return sample
}

// requireStagedAgreesWithRows fails unless every staged file has a row with
// its archive path, size and hash, and every collected file row its staged
// file.
func requireStagedAgreesWithRows(t *testing.T, run stoppedRun) {
	t.Helper()
	rowFiles := map[string]string{}
	for _, row := range run.rows {
		var fields struct {
			ArchivePath string `json:"archive_path"`
			Type        string `json:"type"`
			Size        int64  `json:"size"`
			SHA256      string `json:"sha256"`
			Status      string `json:"status"`
		}
		_ = json.Unmarshal([]byte(row), &fields)
		if fields.ArchivePath != "" && fields.Status == "collected" && fields.Type == "file" {
			rowFiles[fields.ArchivePath] = strconv.FormatInt(fields.Size, 10) + " " + fields.SHA256
		} else if fields.ArchivePath != "" {
			rowFiles[fields.ArchivePath] = "link"
		}
	}
	for path, staged := range run.staged {
		want, found := rowFiles[path]
		if !found || (want != "link" && want != staged) || (want == "link") !=
			strings.HasPrefix(staged, "link ") {
			t.Errorf("staged %s (%s) has row %q", path, staged, want)
		}
	}
	for path, want := range rowFiles {
		if _, found := run.staged[path]; !found && want != "link" {
			t.Errorf("row of %s names no staged file", path)
		}
	}
}

// requireStoppedRun fails unless run, stopped at its stopAt-th question,
// exited 130 having opened nothing after the stop, with a log and manifest
// that the unstopped run's begin with, before the log's closing lines.
func requireStoppedRun(t *testing.T, full, run stoppedRun, stopAt int) {
	t.Helper()
	if run.code != ExitInterrupted || len(run.openedLate) != 0 {
		t.Errorf("stopped at %d of %d: exit %d, opened after the stop %q; want 130, none",
			stopAt, full.checks, run.code, run.openedLate)
	}
	logLines := run.log
	for len(logLines) > 0 && closingLine(logLines[len(logLines)-1]) {
		logLines = logLines[:len(logLines)-1]
	}
	if len(logLines) > len(full.log) || !slices.Equal(logLines, full.log[:len(logLines)]) {
		t.Errorf("stopped at %d: the log is no prefix of the unstopped run's:\n%s",
			stopAt, strings.Join(run.log, "\n"))
	}
	if len(run.rows) > len(full.rows) || !slices.Equal(run.rows, full.rows[:len(run.rows)]) {
		t.Errorf("stopped at %d: the manifest is no prefix of the unstopped run's:\n%s",
			stopAt, strings.Join(run.rows, "\n"))
	}
	requireStagedAgreesWithRows(t, run)
}

func TestAStopAtAnyCheckLeavesAPrefixOfTheRunAndOpensNothingAfter(t *testing.T) {
	img := imagetest.Build(t, t.TempDir())
	outDir := filepath.Join(t.TempDir(), "out")
	options := testOptions("", "")
	options.KeepStaging, options.EnvScanHome = true, true
	full := runStoppingAt(t, img.Root, outDir, options, 0)
	if full.code != ExitOK || full.checks == 0 || len(full.rows) == 0 {
		t.Fatalf("the unstopped run exited %d after %d questions with %d rows", full.code,
			full.checks, len(full.rows))
	}
	late := 0
	for _, stopAt := range stopSample(full.checks) {
		run := runStoppingAt(t, img.Root, outDir, options, stopAt)
		requireStoppedRun(t, full, run, stopAt)
		late = max(late, run.lateChecks)
	}
	t.Logf("the unstopped run asked the opener %d times; a stopped one at most %d times more",
		full.checks, late)
	inventory := testOptions("", "")
	inventory.Inventory = true
	total := runStoppingAt(t, img.Root, outDir, inventory, 0).checks
	for _, stopAt := range stopSample(total) {
		run := runStoppingAt(t, img.Root, outDir, inventory, stopAt)
		if run.code != ExitInterrupted || run.stdout != "" || len(run.openedLate) != 0 {
			t.Errorf("inventory stopped at %d of %d: exit %d, printed %.80q, opened after the "+
				"stop %q; want 130, nothing, none", stopAt, total, run.code, run.stdout, run.openedLate)
		}
	}
}
