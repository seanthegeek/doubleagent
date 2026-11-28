package zed

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/seanthegeek/doubleagent/internal/zstdframe"
)

// windowRing is the most a database's decoder reserves once: the largest
// window it accepts and two blocks of 128 KiB with a little room past each
// (the vendored history.ensureBlockRing), and 128 KiB for the decoder itself
// and its chunk of output.
const windowRing = zstdframe.MaxWindowSize + 2*(128<<10+32) + 128<<10

// allocatedBy returns the bytes the heap gave out while run ran.
func allocatedBy(run func()) int64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	run()
	runtime.ReadMemStats(&after)
	return int64(after.TotalAlloc - before.TotalAlloc)
}

// perRowAllowance is the most one thread of wide_window_<n>.db may cost
// once the window is reserved: its blob, its decoded JSON and its rows.
const perRowAllowance = 8 << 10

func TestADatabaseOfBlobsAnnouncingTheLargestWindowReservesItOnce(t *testing.T) {
	measured := map[int]int64{}
	for _, n := range []int{200, 800} {
		t.Run(fmt.Sprintf("%d threads", n), func(t *testing.T) {
			var rows int
			allocated := allocatedBy(func() {
				rows = len(parseThreadsFixture(t, New(), fmt.Sprintf("wide_window_%d.db", n)))
			})
			measured[n] = allocated
			t.Logf("%d threads allocated %d bytes", n, allocated)
			if rows != n {
				t.Fatalf("got %d rows, want a thread start for each of %d threads", rows, n)
			}
			if limit := windowRing + int64(n)*perRowAllowance; allocated > limit {
				t.Errorf("%d threads allocated %d bytes, more than one window and %d per thread (%d)",
					n, allocated, perRowAllowance, limit)
			}
		})
	}
	if grown := measured[800] - measured[200]; grown > 600*perRowAllowance {
		t.Errorf("600 more threads allocated %d more bytes, more than %d each", grown, perRowAllowance)
	}
}

func TestAWindowAboveTheDatabasesBudgetIsAProblemRow(t *testing.T) {
	subject := New()
	subject.budgetFloor = 0
	rows := parseThreadsFixture(t, subject, "wide_window_200.db")
	if len(rows) != 200 {
		t.Fatalf("got %d rows, want one for each of 200 threads", len(rows))
	}
	want := "zstd: not decompressed: this database's blobs reached the limit of "
	for i, row := range rows {
		prefix := fmt.Sprintf("parser: unparseable record %d (%s", i+1, want)
		if !strings.HasPrefix(row.Text, prefix) || !strings.Contains(row.Text, "; stored zstd blob as hex): 28b52ffd0088") {
			t.Fatalf("row %d is %q, want it to start %q and hold the blob as hex", i, row.Text, prefix)
		}
	}
}
