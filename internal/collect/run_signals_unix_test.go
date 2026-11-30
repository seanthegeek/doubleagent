//go:build unix

package collect_test

import (
	"bufio"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/seanthegeek/doubleagent/internal/collect"
)

// signalledImage builds an image whose one home holds a Claude Code
// settings file and returns its root.
func signalledImage(test *testing.T) string {
	test.Helper()
	root := test.TempDir()
	home := filepath.Join(root, "home", "alice")
	if err := os.MkdirAll(home, 0o755); err != nil {
		test.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte("{}\n"), 0o644); err != nil {
		test.Fatal(err)
	}
	return root
}

// signalHelper is a running TestSignalHelperProcess: its process, the lines
// it writes when it pauses, and the pipe whose close ends the pause.
type signalHelper struct {
	command *exec.Cmd
	paused  *bufio.Reader
	release *os.File
}

// waitFor reads the helper's next line and fails the test unless it is line.
func (helper signalHelper) waitFor(test *testing.T, line string) {
	test.Helper()
	if got, err := helper.paused.ReadString('\n'); err != nil || got != line+"\n" {
		helper.command.Wait()
		test.Fatalf("the run wrote %q (%v), want %q", got, err, line)
	}
}

// startSignalHelper starts collect over root into outDir as the test binary's
// TestSignalHelperProcess, through sh with the signals ignored names ignored
// (trap) and with environment added, and returns it once the run pauses
// after finding its homes. The test's end closes the pipes, and a run still
// going after signalledLimit is killed.
func startSignalHelper(test *testing.T, root, outDir, ignored string, environment ...string) signalHelper {
	test.Helper()
	releaseReader, releaseWriter, err := os.Pipe()
	if err != nil {
		test.Fatal(err)
	}
	pausedReader, pausedWriter, err := os.Pipe()
	if err != nil {
		test.Fatal(err)
	}
	test.Cleanup(func() { pausedReader.Close(); releaseWriter.Close() })
	// exec keeps an ignored signal ignored in the program it starts.
	script := `exec "$0" "$@"`
	if ignored != "" {
		script = `trap '' ` + ignored + "; " + script
	}
	command := exec.Command("/bin/sh", "-c", script, os.Args[0], "-test.run=^TestSignalHelperProcess$")
	command.Env = append(os.Environ(), collect.SignalHelperRoot+"="+root, collect.SignalHelperOutDir+"="+outDir)
	command.Env = append(command.Env, environment...)
	command.ExtraFiles = []*os.File{releaseReader, pausedWriter}
	if err := command.Start(); err != nil {
		test.Fatal(err)
	}
	releaseReader.Close()
	pausedWriter.Close()
	limit := time.AfterFunc(signalledLimit, func() { _ = command.Process.Kill() })
	test.Cleanup(func() { limit.Stop() })
	helper := signalHelper{command: command, paused: bufio.NewReader(pausedReader), release: releaseWriter}
	helper.waitFor(test, "paused")
	return helper
}

// runSignalled runs collect over root into outDir (startSignalHelper), sends
// it signal while the run pauses after finding its homes, and returns its
// exit code. The pause ends when the run is told to stop; when stops is
// false the test also ends the pause, after the signal.
func runSignalled(test *testing.T, root, outDir, ignored string, signal syscall.Signal, stops bool) int {
	test.Helper()
	helper := startSignalHelper(test, root, outDir, ignored)
	if err := helper.command.Process.Signal(signal); err != nil {
		test.Fatal(err)
	}
	if !stops {
		helper.release.Close()
	}
	return exitCode(test, helper.command.Wait())
}

// signalledLimit bounds a signalled run, so a run the signal did not stop
// while it waits for one fails the test instead of hanging it.
const signalledLimit = 2 * time.Minute

// checkInterruptedOutput fails the test unless outDir holds a log ending with
// the interrupted line and the manifest, and nothing else: no archive, no
// partial archive or sidecar, no collection.json and no staging directory.
func checkInterruptedOutput(test *testing.T, outDir string) {
	test.Helper()
	entries, err := os.ReadDir(outDir)
	if err != nil {
		test.Fatal(err)
	}
	var logs []string
	for _, entry := range entries {
		switch name := entry.Name(); {
		case strings.HasSuffix(name, "_agent-artifacts.log"):
			logs = append(logs, name)
		case !strings.HasSuffix(name, "_agent-artifacts.manifest.jsonl"):
			test.Errorf("the interrupted run left %s", name)
		}
	}
	if len(logs) != 1 {
		test.Fatalf("the run left the logs %v, want one", logs)
	}
	text, err := os.ReadFile(filepath.Join(outDir, logs[0]))
	if err != nil {
		test.Fatal(err)
	}
	if !strings.HasSuffix(string(text), " interrupted\n") {
		test.Errorf("the log does not end with the interrupted line:\n%s", text)
	}
}

func TestASignalMidRunStopsTheRunOnlyWhenItAsksTheRunToStop(t *testing.T) {
	root := signalledImage(t)
	cases := []struct {
		name string
		// ignored names the signals the run is started with ignored, as
		// nohup or a background job of a shell starts it.
		ignored  string
		signal   syscall.Signal
		wantCode int
	}{
		{"a terminal hangup lets the run finish its archive", "", syscall.SIGHUP, 0},
		{"a broken pipe signal sent by another program, which Go drops, lets the run finish its archive",
			"", syscall.SIGPIPE, 0},
		{"a user signal Go drops lets the run finish its archive", "", syscall.SIGUSR1, 0},
		{"an interrupt stops the run and removes its staging", "", syscall.SIGINT, 130},
		{"a termination request stops the run and removes its staging", "", syscall.SIGTERM, 130},
		{"an interrupt ignored when the run started stays ignored and the run finishes its archive",
			"INT", syscall.SIGINT, 0},
		{"a hangup ignored when the run started lets the run finish its archive", "HUP", syscall.SIGHUP, 0},
		{"a termination request still stops a run started with interrupts and hangups ignored",
			"INT HUP", syscall.SIGTERM, 130},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			outDir := t.TempDir()
			code := runSignalled(t, root, outDir, testCase.ignored, testCase.signal, testCase.wantCode != 0)
			if code != testCase.wantCode {
				t.Fatalf("the run exited %d, want %d", code, testCase.wantCode)
			}
			if testCase.wantCode == 0 {
				checkFinishedOutput(t, outDir)
				return
			}
			checkInterruptedOutput(t, outDir)
		})
	}
}

// largeCopyImage builds an image whose one home holds a sparse .claude.json
// of size bytes, a catalog match of its own, and returns its root.
func largeCopyImage(test *testing.T, size int64) string {
	test.Helper()
	root := test.TempDir()
	home := filepath.Join(root, "home", "alice")
	if err := os.MkdirAll(home, 0o755); err != nil {
		test.Fatal(err)
	}
	file, err := os.Create(filepath.Join(home, ".claude.json"))
	if err != nil {
		test.Fatal(err)
	}
	if err := file.Truncate(size); err != nil {
		test.Fatal(err)
	}
	if err := file.Close(); err != nil {
		test.Fatal(err)
	}
	return root
}

// requireNoFailureAndNoCopy fails the test unless the manifest in outDir
// holds no error_copy or error_read row and no row of a .claude.json, and
// the staging directory holds no .claude.json.
func requireNoFailureAndNoCopy(test *testing.T, outDir string) {
	test.Helper()
	manifests, _ := filepath.Glob(filepath.Join(outDir, "*_agent-artifacts.manifest.jsonl"))
	if len(manifests) != 1 {
		test.Fatalf("the run left the manifests %v, want one", manifests)
	}
	text, err := os.ReadFile(manifests[0])
	if err != nil {
		test.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSuffix(string(text), "\n"), "\n") {
		var row struct{ Path, Status string }
		if line == "" {
			continue
		}
		if err := json.Unmarshal([]byte(line), &row); err != nil {
			test.Fatalf("manifest line %q: %v", line, err)
		}
		if row.Status == "error_copy" || row.Status == "error_read" ||
			strings.HasSuffix(row.Path, "/.claude.json") {
			test.Errorf("the stopped run wrote the row %s", line)
		}
	}
	stages, _ := filepath.Glob(filepath.Join(outDir, ".stage-*"))
	for _, stage := range stages {
		_ = filepath.WalkDir(stage, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && entry.Name() == ".claude.json" {
				test.Errorf("the stopped copy left %s staged", path)
			}
			return nil
		})
	}
}

func TestATerminationRequestDuringALargeCopyLeavesNeitherAPartFileNorAFailure(t *testing.T) {
	binary := buildBinary(t)
	// A gibibyte takes long enough to copy that the request, sent as the
	// file's match line is read, comes while the copy is still reading.
	root := largeCopyImage(t, 1<<30)
	outDir := t.TempDir()
	command := exec.Command(binary, "collect", "-r", root, "-o", outDir, "-k",
		"--max-file-size", "0", "--no-projects")
	stderr, err := command.StderrPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	limit := time.AfterFunc(signalledLimit, func() { _ = command.Process.Kill() })
	defer limit.Stop()
	lines := bufio.NewScanner(stderr)
	for lines.Scan() {
		if strings.HasSuffix(lines.Text(), "/.claude.json") {
			if err := command.Process.Signal(syscall.SIGTERM); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	for lines.Scan() {
	}
	if code := exitCode(t, command.Wait()); code != 130 {
		t.Fatalf("the run exited %d, want 130", code)
	}
	logs, _ := filepath.Glob(filepath.Join(outDir, "*_agent-artifacts.log"))
	if len(logs) != 1 {
		t.Fatalf("the run left the logs %v, want one", logs)
	}
	text, err := os.ReadFile(logs[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(text), " interrupted\n") || strings.Contains(string(text), "copy failed") {
		t.Errorf("the log does not end with the interrupted line alone:\n%s", text)
	}
	requireNoFailureAndNoCopy(t, outDir)
}

func TestASecondStopRequestEndsARunStillBusyWithTheFirstAtOnce(t *testing.T) {
	root := signalledImage(t)
	cases := []struct {
		name          string
		first, second syscall.Signal
	}{
		{"a second termination request", syscall.SIGTERM, syscall.SIGTERM},
		{"an interrupt after a termination request", syscall.SIGTERM, syscall.SIGINT},
		{"a termination request after an interrupt", syscall.SIGINT, syscall.SIGTERM},
	}
	for _, testCase := range cases {
		t.Run(testCase.name+" ends the run with 130 and leaves what a killed run leaves", func(t *testing.T) {
			t.Parallel()
			outDir := t.TempDir()
			helper := startSignalHelper(t, root, outDir, "", collect.SignalHelperHold+"=1")
			if err := helper.command.Process.Signal(testCase.first); err != nil {
				t.Fatal(err)
			}
			helper.waitFor(t, "stopped")
			if err := helper.command.Process.Signal(testCase.second); err != nil {
				t.Fatal(err)
			}
			if code := exitCode(t, helper.command.Wait()); code != collect.ExitInterrupted {
				t.Fatalf("the run exited %d, want %d", code, collect.ExitInterrupted)
			}
			entries, err := os.ReadDir(outDir)
			if err != nil {
				t.Fatal(err)
			}
			var names []string
			for _, entry := range entries {
				names = append(names, entry.Name())
			}
			if len(names) != 3 || !strings.HasPrefix(names[0], ".stage-") ||
				!strings.HasSuffix(names[1], ".log") || !strings.HasSuffix(names[2], ".manifest.jsonl") {
				t.Fatalf("the run left %v, want its staging directory, log and manifest", names)
			}
			if text, err := os.ReadFile(filepath.Join(outDir, names[1])); err != nil ||
				strings.Contains(string(text), " interrupted\n") {
				t.Errorf("the log of a run ended at once holds a closing line (%v):\n%s", err, text)
			}
		})
	}
}
