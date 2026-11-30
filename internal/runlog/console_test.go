package runlog

import (
	"bytes"
	"context"
	"io"
	"strings"
	"sync"
	"testing"
	"time"
)

// stalledWriter is a console that keeps its pipe open and stops reading:
// every write blocks until release is closed.
type stalledWriter struct {
	release chan struct{}
}

// Write blocks until the writer is released, then takes data.
func (writer stalledWriter) Write(data []byte) (int, error) {
	<-writer.release
	return len(data), nil
}

func TestTheConsoleWritesBothStreamsInTheOrderGiven(t *testing.T) {
	var both bytes.Buffer
	console := NewConsole(&both, &both)
	console.Err("one\n")
	console.Out("two\nthree\n")
	console.Err("four\n")
	if notShown := console.Finish(context.Background(), time.Minute); notShown != 0 || both.String() != "one\ntwo\nthree\nfour\n" {
		t.Errorf("wrote %q with %d lines not shown, want every line in order", both.String(), notShown)
	}
}

func TestAConsoleThatStopsReadingNeverBlocksTheSenderAndCountsWhatItDidNotShow(t *testing.T) {
	stalled := stalledWriter{release: make(chan struct{})}
	defer close(stalled.release)
	console := NewConsole(io.Discard, stalled)
	start := time.Now()
	const sent = consoleQueue * 3
	for range sent {
		console.Err("line\n")
	}
	// One line is taken by the blocked write, the queue holds consoleQueue,
	// and the rest are dropped; none of them is shown.
	notShown := console.Finish(context.Background(), 10*time.Millisecond)
	if notShown != sent {
		t.Errorf("%d lines not shown, want %d", notShown, sent)
	}
	if elapsed := time.Since(start); elapsed > 10*time.Second {
		t.Errorf("sending to a stalled console took %v", elapsed)
	}
	console.Err("after\n")
	if again := console.Finish(context.Background(), 0); again != sent+1 {
		t.Errorf("a line sent after Finish was not counted: %d", again)
	}
}

func TestFinishWaitsForAConsoleThatStillReads(t *testing.T) {
	stalled := stalledWriter{release: make(chan struct{})}
	console := NewConsole(io.Discard, stalled)
	console.Err("slow\n")
	go func() {
		time.Sleep(20 * time.Millisecond)
		close(stalled.release)
	}()
	if notShown := console.Finish(context.Background(), time.Minute); notShown != 0 {
		t.Errorf("%d lines not shown by a console that read within the wait", notShown)
	}
}

func TestFlushReturnsOnceEverythingQueuedIsWritten(t *testing.T) {
	var both bytes.Buffer
	console := NewConsole(&both, &both)
	console.Err("one\n")
	console.Out("two\n")
	if !console.Flush(context.Background(), time.Minute) {
		t.Fatal("Flush gave up on a console that reads")
	}
	// The writer has passed the mark, so the buffer is no longer written.
	if both.String() != "one\ntwo\n" {
		t.Errorf("Flush returned with %q written, want both lines", both.String())
	}
	if notShown := console.Finish(context.Background(), time.Minute); notShown != 0 {
		t.Errorf("%d lines not shown", notShown)
	}
}

func TestFlushGivesUpOnAStalledConsoleAfterItsWait(t *testing.T) {
	cases := []struct {
		name string
		sent int
	}{
		{"with room in the queue for the mark", 1},
		{"with the queue full", consoleQueue + 2},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			stalled := stalledWriter{release: make(chan struct{})}
			defer close(stalled.release)
			console := NewConsole(io.Discard, stalled)
			for range testCase.sent {
				console.Err("line\n")
			}
			start := time.Now()
			if console.Flush(context.Background(), 10*time.Millisecond) {
				t.Error("Flush reported a stalled console as written")
			}
			if elapsed := time.Since(start); elapsed > 10*time.Second {
				t.Errorf("Flush on a stalled console took %v", elapsed)
			}
		})
	}
}

// stopLimit bounds a wait that a stop request must end, so a wait that runs
// its full length (a minute in these tests) fails the test.
const stopLimit = 10 * time.Second

// finishWait is the console's end wait, a minute long.
func finishWait(ctx context.Context, console *Console) { console.Finish(ctx, time.Minute) }

// flushWait is the console's flush, a minute long.
func flushWait(ctx context.Context, console *Console) { console.Flush(ctx, time.Minute) }

func TestAStopRequestEndsTheWaitsForAStalledConsole(t *testing.T) {
	cases := []struct {
		name string
		// before cancels the context before the wait; otherwise it is
		// cancelled once the wait is under way.
		before bool
		wait   func(ctx context.Context, console *Console)
	}{
		{"a stop request seen before the end wait", true, finishWait},
		{"a stop request during the end wait", false, finishWait},
		{"a stop request seen before the flush", true, flushWait},
		{"a stop request during the flush", false, flushWait},
	}
	for _, testCase := range cases {
		t.Run(testCase.name+" ends it", func(t *testing.T) {
			t.Parallel()
			stalled := stalledWriter{release: make(chan struct{})}
			defer close(stalled.release)
			console := NewConsole(io.Discard, stalled)
			console.Err("held\n")
			console.Err("queued\n")
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if testCase.before {
				cancel()
			}
			ended := make(chan struct{})
			go func() {
				defer close(ended)
				testCase.wait(ctx, console)
			}()
			cancel()
			select {
			case <-ended:
			case <-time.After(stopLimit):
				t.Fatalf("the wait had not ended %v after the stop request", stopLimit)
			}
		})
	}
}

// slowWriter is a console that still reads, slowly: each write takes pause.
type slowWriter struct {
	mutex sync.Mutex
	text  bytes.Buffer
	pause time.Duration
}

// Write takes data after the writer's pause.
func (writer *slowWriter) Write(data []byte) (int, error) {
	time.Sleep(writer.pause)
	writer.mutex.Lock()
	defer writer.mutex.Unlock()
	return writer.text.Write(data)
}

func TestAStopRequestStillLetsAConsoleThatReadsShowEveryLine(t *testing.T) {
	cases := []struct {
		name  string
		lines int
		pause time.Duration
	}{
		{"a console that keeps up", 200, time.Millisecond},
		{"a console that takes a line every 300 ms", 5, 300 * time.Millisecond},
	}
	for _, testCase := range cases {
		t.Run(testCase.name+" shows every line, the interrupted line last", func(t *testing.T) {
			t.Parallel()
			writer := &slowWriter{pause: testCase.pause}
			console := NewConsole(io.Discard, writer)
			for range testCase.lines {
				console.Err("line\n")
			}
			console.Err("interrupted\n")
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if notShown := console.Finish(ctx, time.Minute); notShown != 0 {
				t.Errorf("%d lines not shown by a console that kept reading", notShown)
			}
			writer.mutex.Lock()
			defer writer.mutex.Unlock()
			if !strings.HasSuffix(writer.text.String(), "line\ninterrupted\n") {
				t.Errorf("the console ends %q, want the interrupted line last", writer.text.String())
			}
		})
	}
}

// gatedWriter is a console that takes one write for each value its gate is
// sent, reporting on taken the time it took it; with no value it blocks.
type gatedWriter struct {
	gate  chan struct{}
	taken chan time.Time
}

// Write takes data once the gate lets it through and reports when.
func (writer gatedWriter) Write(data []byte) (int, error) {
	<-writer.gate
	writer.taken <- time.Now()
	return len(data), nil
}

func TestAStopRequestWaitsASecondAfterTheConsoleLastTookALine(t *testing.T) {
	writer := gatedWriter{gate: make(chan struct{}), taken: make(chan time.Time, 3)}
	defer close(writer.gate)
	console := NewConsole(io.Discard, writer)
	for range 3 {
		console.Err("line\n")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ended := make(chan time.Time, 1)
	go func() {
		console.Finish(ctx, time.Minute)
		ended <- time.Now()
	}()
	// The lines are taken half a second apart, the second just after the
	// wait's first second.
	begun := time.Now()
	<-time.After(500 * time.Millisecond)
	writer.gate <- struct{}{}
	<-writer.taken
	<-time.After(time.Until(begun.Add(1050 * time.Millisecond)))
	writer.gate <- struct{}{}
	last := <-writer.taken
	select {
	case end := <-ended:
		if after := end.Sub(last); after < stoppedPause || after > stoppedPause*3/2 {
			t.Errorf("the wait ended %v after the console's last line, want about %v", after, stoppedPause)
		}
	case <-time.After(stopLimit):
		t.Fatalf("the wait had not ended %v after the console's last line", stopLimit)
	}
}
