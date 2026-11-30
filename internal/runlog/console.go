package runlog

import (
	"context"
	"io"
	"strings"
	"sync/atomic"
	"time"
)

// consoleQueue is how many console texts (a log line, or the summary) may
// wait to be written. A console that is slow for a moment (a remote shell
// relaying in bursts) loses nothing, while one that has stopped reading
// holds at most this many texts in memory; beyond it a text is dropped from
// the console, never from the log file.
const consoleQueue = 4096

// Console writes the run's standard output and standard error text in the
// order it is given, from one goroutine of its own, so a reader that keeps
// its pipe open but stops reading blocks that goroutine and never the run.
// A write's error is dropped: the log file is the record.
type Console struct {
	stdout, stderr io.Writer
	queue          chan consoleText
	done           chan struct{}
	// queued, notQueued and finished belong to the goroutine that sends;
	// shown is counted by the writer, which also marks wrote after each
	// write for waitWhileWriting.
	queued, notQueued int64
	finished          bool
	shown             atomic.Int64
	wrote             chan struct{}
}

// consoleText is one piece of text and the stream it goes to, or, with
// flushed set, a mark the writer closes flushed at (Flush).
type consoleText struct {
	out     io.Writer
	text    string
	lines   int64
	flushed chan struct{}
}

// write writes each queued text until Finish closes the queue.
func (console *Console) write() {
	defer close(console.done)
	for each := range console.queue {
		if each.flushed != nil {
			close(each.flushed)
			continue
		}
		_, _ = io.WriteString(each.out, each.text)
		console.shown.Add(each.lines)
		select {
		case console.wrote <- struct{}{}:
		default:
		}
	}
}

// NewConsole starts the writer of stdout and stderr and returns its Console.
// Text is sent from one goroutine at a time, the run's own.
func NewConsole(stdout, stderr io.Writer) *Console {
	console := &Console{stdout: stdout, stderr: stderr, queue: make(chan consoleText, consoleQueue),
		done: make(chan struct{}), wrote: make(chan struct{}, 1)}
	go console.write()
	return console
}

// send queues text for out, or counts it as not shown when the queue is
// full or the console has finished.
func (console *Console) send(out io.Writer, text string) {
	lines := int64(strings.Count(text, "\n"))
	if console.finished {
		console.notQueued += lines
		return
	}
	select {
	case console.queue <- consoleText{out: out, text: text, lines: lines}:
		console.queued += lines
	default:
		console.notQueued += lines
	}
}

// Out queues text for standard output.
func (console *Console) Out(text string) { console.send(console.stdout, text) }

// Err queues text for standard error.
func (console *Console) Err(text string) { console.send(console.stderr, text) }

// Flush waits at most wait for the writer to write every text queued so
// far and reports whether it did, so that output written directly next can
// follow them. A console that has not taken them by then is taken as
// stopped: the caller goes on, and the texts may still appear later. Once
// ctx is cancelled the wait ends, since a run told to stop does not wait
// for a console.
func (console *Console) Flush(ctx context.Context, wait time.Duration) bool {
	// A finished console's queue is closed and takes no mark.
	if console.finished || ctx.Err() != nil {
		return false
	}
	flushed := make(chan struct{})
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case console.queue <- consoleText{flushed: flushed}:
	case <-timer.C:
		return false
	case <-ctx.Done():
		return false
	}
	select {
	case <-flushed:
		return true
	case <-timer.C:
	case <-ctx.Done():
	}
	return false
}

// stoppedPause is how long a run told to stop waits for its console to write
// its next line: a console that takes at least a line a second, as a remote
// shell relaying in bursts does, still shows the run's last line, while one
// that has stopped reading holds the run about this long.
const stoppedPause = time.Second

// waitWhileWriting waits until the writer has written every queued text,
// until limit, or until stoppedPause has passed since the last write (or
// since the wait began, if there was none since).
func (console *Console) waitWhileWriting(limit <-chan time.Time) {
	pause := time.NewTimer(stoppedPause)
	defer pause.Stop()
	for {
		select {
		case <-console.done:
			return
		case <-limit:
			return
		case <-pause.C:
			return
		case <-console.wrote:
			pause.Reset(stoppedPause)
		}
	}
}

// Finish stops taking text, waits at most wait for what is queued to be
// written, and returns how many lines were not shown: dropped from a full
// queue or still unwritten when the wait ended. Once ctx is cancelled it
// waits only while the console keeps writing (waitWhileWriting). A writer
// still blocked then is left behind, since a write blocked on a pipe cannot
// be interrupted; the process's exit ends it.
func (console *Console) Finish(ctx context.Context, wait time.Duration) int64 {
	if !console.finished {
		console.finished = true
		close(console.queue)
	}
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-console.done:
	case <-timer.C:
	case <-ctx.Done():
		console.waitWhileWriting(timer.C)
	}
	return console.notQueued + console.queued - console.shown.Load()
}
