package zstdframe

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"runtime"
	"strings"
	"testing"
)

// threadJSON is the JSON the frames below hold.
const threadJSON = `{"version":"0.3.0","messages":[]}`

// windowRing is the most a database's decoder reserves once: the largest
// window it accepts and two blocks of 128 KiB with a little room past each
// (the vendored history.ensureBlockRing), and 128 KiB for the decoder itself
// and its chunk of output.
const windowRing = MaxWindowSize + 2*(128<<10+32) + 128<<10

// allocatedBy returns the bytes the heap gave out while run ran.
func allocatedBy(run func()) int64 {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	run()
	runtime.ReadMemStats(&after)
	return int64(after.TotalAlloc - before.TotalAlloc)
}

// perBlobAllowance is the most one ten-byte blob may cost once the window is
// reserved: its output, the decoder's per-input state and the Budget's
// copy of the output: about 240 bytes in all, whatever the window.
const perBlobAllowance = 512

func TestDecompressReadsAFrameWithOrWithoutItsSize(t *testing.T) {
	tests := []struct {
		name  string
		frame string
		want  string
	}{
		{"a frame recording its content size",
			"28b52ffd20210901007b2276657273696f6e223a22302e332e30222c226d65737361676573223a5b5d7d",
			threadJSON},
		{"a frame without its content size",
			"28b52ffd00000901007b2276657273696f6e223a22302e332e30222c226d65737361676573223a5b5d7d",
			threadJSON},
		{"a frame cut off inside its only block gives no content and no error",
			"28b52ffd00000901007b2276657273696f6e223a22302e332e30222c226d65737361676573223a", ""},
		{"no bytes give no content", "", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			frame, err := hex.DecodeString(test.frame)
			if err != nil {
				t.Fatal(err)
			}
			got, err := NewBudget(0, BudgetFloor).Decompress(frame)
			if err != nil || string(got) != test.want {
				t.Errorf("got %q, %v; want %q", got, err, test.want)
			}
		})
	}
}

func TestDecompressRefusesDataThatIsNotZstd(t *testing.T) {
	got, err := NewBudget(0, BudgetFloor).Decompress([]byte("hello world"))
	if err == nil || got != nil || !strings.HasPrefix(err.Error(), "zstd: corrupt data (") {
		t.Errorf("got %q, %v; want a corrupt-data error", got, err)
	}
}

// windowFrame returns a zstd frame of ten bytes that announces a window of
// 2^log bytes and holds one raw block of the byte "{".
func windowFrame(log byte) []byte {
	return []byte{0x28, 0xb5, 0x2f, 0xfd, 0x00, (log - 10) << 3, 0x09, 0x00, 0x00, '{'}
}

func TestTheBlobsOfADatabaseReserveTheLargestWindowOnce(t *testing.T) {
	frame := windowFrame(27)
	measured := map[int]int64{}
	for _, n := range []int{200, 800} {
		t.Run(fmt.Sprintf("%d blobs", n), func(t *testing.T) {
			budget := NewBudget(int64(n*len(frame)), BudgetFloor)
			allocated := allocatedBy(func() {
				for range n {
					if out, err := budget.Decompress(frame); err != nil || string(out) != "{" {
						t.Fatalf("got %q, %v; want the one byte", out, err)
					}
				}
			})
			measured[n] = allocated
			t.Logf("%d blobs of %d bytes allocated %d bytes", n, len(frame), allocated)
			if limit := windowRing + int64(n)*perBlobAllowance; allocated > limit {
				t.Errorf("%d blobs of %d bytes allocated %d bytes, more than one window and %d per blob (%d)",
					n, len(frame), allocated, perBlobAllowance, limit)
			}
		})
	}
	if grown := measured[800] - measured[200]; grown > 600*perBlobAllowance {
		t.Errorf("600 more blobs allocated %d more bytes, more than %d each", grown, perBlobAllowance)
	}
}

func TestADecodeOfABlobAfterTheFirstMakesFewAllocations(t *testing.T) {
	frame := windowFrame(27)
	budget := NewBudget(0, BudgetFloor)
	allocations := testing.AllocsPerRun(100, func() {
		if out, err := budget.Decompress(frame); err != nil || string(out) != "{" {
			t.Fatalf("got %q, %v; want the one byte", out, err)
		}
	})
	if allocations > 10 {
		t.Errorf("one blob made %v allocations, want at most 10", allocations)
	}
}

func TestAFrameWhoseWindowIsAboveTheLimitIsRefused(t *testing.T) {
	tests := []struct {
		name  string
		frame []byte
		total int
		want  string
	}{
		{"a window of 2 MiB, as a streaming encoder writes, decodes", windowFrame(21), BudgetFloor, ""},
		{"the largest window the decoder accepts decodes", windowFrame(27), BudgetFloor, ""},
		{"a window above the decoder's limit is too large", windowFrame(28), BudgetFloor,
			errBlobTooLarge.Error()},
		{"a window above what is left of the budget passes it", windowFrame(20), 64 << 10,
			"zstd: not decompressed: this database's blobs reached the limit of 65536 bytes"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			budget := &Budget{total: test.total, left: test.total}
			out, err := budget.Decompress(test.frame)
			switch {
			case test.want == "" && (err != nil || string(out) != "{"):
				t.Errorf("got %q, %v; want the one byte", out, err)
			case test.want != "" && (err == nil || !strings.HasPrefix(err.Error(), test.want)):
				t.Errorf("got %q, %v; want %q", out, err, test.want)
			}
		})
	}
}

func TestTheDecompressionBudgetOfADatabaseIsRatioTimesItsSizeAndAtLeastTheFloor(t *testing.T) {
	tests := []struct {
		name  string
		size  int64
		floor int
		want  int
	}{
		{"an empty database has the floor", 0, 100, 100},
		{"a small database has the floor", 1, 100, 100},
		{"a large database has the ratio times its size", 10, 100, 10 * BudgetRatio},
		{"a size the ratio would overflow has no limit", math.MaxInt64, 100, math.MaxInt},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := NewBudget(test.size, test.floor); got.total != test.want || got.left != test.want {
				t.Errorf("got %+v, want %d", got, test.want)
			}
		})
	}
}

func FuzzDecompress(fuzz *testing.F) {
	for _, seed := range []string{
		"28b52ffd20210901007b2276657273696f6e223a22302e332e30222c226d65737361676573223a5b5d7d",
		"28b52ffd00000901007b2276657273696f6e223a22302e332e30222c226d65737361676573223a",
	} {
		frame, _ := hex.DecodeString(seed)
		fuzz.Add(frame)
	}
	whole, _ := hex.DecodeString(
		"28b52ffd20210901007b2276657273696f6e223a22302e332e30222c226d65737361676573223a5b5d7d")
	fuzz.Fuzz(func(t *testing.T, data []byte) {
		out, err := NewBudget(0, BudgetFloor).Decompress(data)
		if err == nil && len(out) > MaxDecompressed {
			t.Errorf("%d bytes decoded, more than the limit", len(out))
		}
		// The budgets of a parse share a decoder: each blob gives what a
		// decoder of its own gives, whatever came before it.
		var parse SharedDecoder
		if first, err := parse.Budget(0, BudgetFloor).Decompress(whole); err != nil || string(first) != threadJSON {
			t.Fatalf("the first blob decoded to %q, %v", first, err)
		}
		budget := parse.Budget(0, BudgetFloor)
		shared, sharedErr := budget.Decompress(data)
		if (err == nil) != (sharedErr == nil) || !bytes.Equal(out, shared) {
			t.Errorf("a shared decoder gave %d bytes, %v; a decoder of its own %d bytes, %v",
				len(shared), sharedErr, len(out), err)
		}
		if next, err := budget.Decompress(whole); err == nil && string(next) != threadJSON {
			t.Errorf("the blob after it decoded to %q", next)
		}
	})
}
