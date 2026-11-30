package collect

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/seanthegeek/doubleagent/internal/catalog"
	"github.com/seanthegeek/doubleagent/internal/follow"
	"github.com/seanthegeek/doubleagent/internal/fsmeta"
	"github.com/seanthegeek/doubleagent/internal/glob"
	"github.com/seanthegeek/doubleagent/internal/hostcmd"
	"github.com/seanthegeek/doubleagent/internal/osfile"
	"github.com/seanthegeek/doubleagent/internal/runlog"
	"github.com/seanthegeek/doubleagent/internal/syspath"
	"github.com/seanthegeek/doubleagent/internal/users"
	"github.com/seanthegeek/doubleagent/internal/version"
)

// Exit codes of `collect` and of the top-level command line; the analysis
// commands use analyze's own.
const (
	ExitOK          = 0
	ExitUsage       = 1
	ExitFatal       = 2
	ExitInterrupted = 130
)

// canonicalGetwd returns the current directory in canonical form.
func canonicalGetwd() (string, error) {
	cwd, err := os.Getwd()
	return syspath.FromNative(cwd), err
}

// systemHost is what a real run takes from the host: the system clock, the
// host programs, the current directory, the user enumeration, the platform's
// access-time behaviour and the image run's confinement.
func systemHost() environment {
	return environment{now: time.Now, runner: hostcmd.System(), getwd: canonicalGetwd,
		findUsers: users.Find, lastAccess: lastAccessUpdates, confine: follow.NewConfinement}
}

// notIgnored returns the signals of signals that are not ignored now.
func notIgnored(signals ...os.Signal) []os.Signal {
	var kept []os.Signal
	for _, each := range signals {
		if !signal.Ignored(each) {
			kept = append(kept, each)
		}
	}
	return kept
}

// relayStops cancels the run on the first stop request caught and calls end
// on the second, until released is closed.
func relayStops(caught <-chan os.Signal, released <-chan struct{}, cancel context.CancelFunc, end func()) {
	select {
	case <-caught:
		cancel()
	case <-released:
		return
	}
	select {
	case <-caught:
		end()
	case <-released:
	}
}

// CatchSignals returns ctx cancelled by SIGINT or SIGTERM, calls end on a
// second one, whatever the run is doing, and returns a release that removes
// the handlers; each of dropped is caught and dropped. A signal is caught,
// not ignored, so the programs a run starts keep their defaults, except one
// ignored when the program started, which stays ignored: nohup and a
// background job of a shell ignore SIGHUP or SIGINT on purpose. Go keeps
// that state, and signal.Ignored sees it, for SIGHUP and SIGINT only.
func CatchSignals(ctx context.Context, end func(), dropped ...os.Signal) (stopped context.Context, release func()) {
	stopped, cancel := context.WithCancel(ctx)
	release = cancel
	// Notify with no signals would relay every signal.
	if stopping := notIgnored(os.Interrupt, syscall.SIGTERM); len(stopping) > 0 {
		// Room for both requests, so the second is kept while the first
		// is acted on; the relay ends, and is waited for, at release.
		caught, released, relayed := make(chan os.Signal, 2), make(chan struct{}), make(chan struct{})
		signal.Notify(caught, stopping...)
		go func() {
			defer close(relayed)
			relayStops(caught, released, cancel, end)
		}()
		release = func() { signal.Stop(caught); close(released); <-relayed; cancel() }
	}
	// Notify never blocks on a full channel: this one, never read, keeps one
	// signal and the rest are dropped, with no goroutine waiting on it.
	if dropped = notIgnored(dropped...); len(dropped) > 0 {
		caught, removeStops := make(chan os.Signal, 1), release
		signal.Notify(caught, dropped...)
		release = func() { signal.Stop(caught); removeStops() }
	}
	return stopped, release
}

// secondStop ends the process on a second stop request, with exit 130, or,
// once the archive's move to its name has begun, when the move and its done
// or FATAL line are over, with the code of that outcome: the move is the one
// point that ignores a stop, so no second request leaves it half done or
// exits 130 with an archive in place.
type secondStop struct {
	moving sync.Mutex
	code   int
	exit   func(code int)
}

// newSecondStop returns the secondStop that ends the process through exit.
func newSecondStop(exit func(code int)) *secondStop {
	return &secondStop{code: ExitInterrupted, exit: exit}
}

// end waits for a move under way to finish, then ends the process.
func (stops *secondStop) end() {
	stops.moving.Lock()
	defer stops.moving.Unlock()
	stops.exit(stops.code)
}

// hold makes a second stop request wait from the start of the archive's
// move until settle; a nil secondStop, a test's run without handlers, holds
// nothing.
func (stops *secondStop) hold() {
	if stops != nil {
		stops.moving.Lock()
	}
}

// settle gives the code of the move's outcome to a second stop request and
// lets it end the process.
func (stops *secondStop) settle(code int) {
	if stops != nil {
		stops.code = code
		stops.moving.Unlock()
	}
}

// catchSignals sets a run's signal handlers: a run ends before its archive
// is written only when told to stop or on a fatal error, and both remove the
// staging directory unless -k is given; losing its terminal or the reader of
// its output is neither, so the run continues, its log file the record. So
// SIGINT and SIGTERM cancel the returned context, a second one ends the
// process (secondStop.end), and continueSignals are dropped (CatchSignals);
// every other signal keeps Go's default (Signals in docs/internals.md);
// release removes the handlers.
func catchSignals(ctx context.Context, stops *secondStop) (stopped context.Context, release func()) {
	return CatchSignals(ctx, stops.end, continueSignals()...)
}

// waitForConsole returns the wait for the console at the end of a run.
func (host environment) waitForConsole() time.Duration {
	if host.consoleLimit > 0 {
		return host.consoleLimit
	}
	return consoleWait
}

// exitCode maps a run's outcome to its exit code: 0 when it finished,
// whatever ctx says by then; 130 after logging `interrupted` when it failed
// with ctx cancelled before the archive's move began, removing the
// collection.json beside the archive so only the log and manifest are left;
// 2 after logging any other failure.
func (state *runState) exitCode(ctx context.Context, err error) int {
	switch {
	case err == nil:
		return ExitOK
	case ctx.Err() != nil && !state.moving:
		state.line("interrupted")
		if state.summaryMade {
			_ = osfile.Remove(state.summaryPath)
		}
		return ExitInterrupted
	}
	var logged *loggedError
	if errors.As(err, &logged) {
		return ExitFatal
	}
	state.line("FATAL: " + err.Error())
	return ExitFatal
}

// environment is what a run takes from the host, injected so tests can pin
// it: the time, the host programs, the canonical current directory, the user
// enumeration, whether the system updates last-access times, and the
// confinement of an image run's opens.
type environment struct {
	now       func() time.Time
	runner    hostcmd.Runner
	getwd     func() (string, error)
	findUsers func(context.Context, bool, string, string, users.Runner, glob.Check,
		*fsmeta.Opener, func(string) string) users.Report
	lastAccess func() accessUpdates
	confine    func(root string, report func(path string)) (*follow.Confinement, error)
	// markCaseSensitive marks the empty staging fs directory case-sensitive
	// on Windows (stage.MarkCaseSensitive); nil marks it the same way.
	markCaseSensitive func(dir string) error
	// rename and sleep move the archive to its name and pause between tries
	// (osfile.Rename and time.Sleep when nil), and reached, when set, is told
	// each point of the archive and inventory steps a test stops a run at.
	rename  func(oldPath, newPath string) error
	sleep   func(time.Duration)
	reached func(point string)
	// consoleLimit is how long the run waits at its end for its console
	// (consoleWait when zero).
	consoleLimit time.Duration
	// watch, when set, is given the run's opener once its stop check is set,
	// before the first step, so a test can stop the run at any of its checks.
	watch func(opener *fsmeta.Opener)
	// stops is what a second stop request does (nil in a test that sets no
	// handlers).
	stops *secondStop
}

// consoleWait is how long a run waits at its end for its console to write
// what is queued: long enough for a slow console that still reads to take
// the last lines and the summary, short enough that one that has stopped
// reading adds only this to the run, after its archive and log are complete.
// A run told to stop waits only while the console keeps taking lines
// (runlog.Console.Finish).
const consoleWait = 5 * time.Second

// runSteps runs the steps that read the evidence, stopping at the first
// failure or when ctx is cancelled.
func (state *runState) runSteps(ctx context.Context) error {
	steps := []func(context.Context) error{
		state.startLog, state.confine, state.findHomes, state.collectHomes, state.collectVolumes,
		state.collectProjects, state.searchRelocation,
	}
	for _, step := range steps {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := step(ctx); err != nil {
			return err
		}
	}
	return nil
}

// fatalError is a fatal condition met before the log exists; its text is
// the message printed on standard error.
type fatalError struct{ message string }

// execute runs the steps after the outputs are open, in order, stopping at
// the first failure or when ctx is cancelled. Then, whatever the outcome and
// before the archive copies the log, it logs the count of files read without
// the access-time hold.
func (state *runState) execute(ctx context.Context) error {
	err := state.runSteps(ctx)
	if countErr := state.logNotHeld(); err == nil {
		err = countErr
	}
	switch {
	case err != nil:
		return err
	case state.options.Inventory:
		return state.writeInventory(ctx)
	}
	return state.writeArchive(ctx)
}

// loggedError is a fatal condition whose FATAL line the log already holds.
type loggedError struct{ message string }

// runCollection performs a collection from the option resolution on: every
// directory it creates and its own output files are its owner's only (umask
// 077 on Unix; a staged copy keeps its source's permission bits), and the
// staging directory is removed at the end unless -k was given. What it
// prints goes through one Console, so a console that stops reading never
// stalls it; under --inventory the inventory alone is written to stdout
// directly, since it is the run's output.
func runCollection(ctx context.Context, options Options, host environment,
	stdout, stderr io.Writer,
) int {
	restrictUmask()
	console := runlog.NewConsole(stdout, stderr)
	state, err := prepareRun(options, host, stdout, console)
	if err != nil {
		console.Err(err.Error() + "\n")
		console.Finish(ctx, host.waitForConsole())
		return ExitFatal
	}
	defer state.cleanup(ctx)
	err = state.openOutputs()
	var fatal *fatalError
	if errors.As(err, &fatal) {
		console.Err(fatal.message + "\n")
		return ExitFatal
	}
	if err == nil {
		state.watchStop(ctx)
		err = state.execute(ctx)
	}
	return state.exitCode(ctx, err)
}

// Run performs ACTION and returns the exit code. It writes the catalog,
// version, help, stdout summary or inventory to STDOUT and diagnostics to
// STDERR. A collection or inventory run is cancelled by ctx or by a request
// to stop, and a second request ends the process through exit
// (catchSignals); --list, --version and --help stage nothing and keep the
// default actions of every signal.
func Run(ctx context.Context, options Options, action Action, exit func(code int),
	stdout, stderr io.Writer,
) int {
	switch action {
	case ActList:
		stdout.Write(catalog.Text())
		return ExitOK
	case ActVersion:
		io.WriteString(stdout, "doubleagent "+version.String()+"\n")
		return ExitOK
	case ActHelp:
		fmt.Fprint(stdout, UsageText)
		return ExitOK
	}
	host := systemHost()
	host.stops = newSecondStop(exit)
	ctx, release := catchSignals(ctx, host.stops)
	defer release()
	return runCollection(ctx, options, host, stdout, stderr)
}

// hostname returns the system's host name (os.Hostname: on Windows the DNS
// host name, never cut to the 15 characters of the NetBIOS name), or
// "unknown" when it cannot be read.
func hostname() string {
	name, err := os.Hostname()
	if err != nil || name == "" {
		return "unknown"
	}
	return name
}

// Error returns the message.
func (e *fatalError) Error() string { return e.message }

// Error returns the message.
func (e *loggedError) Error() string { return e.message }
