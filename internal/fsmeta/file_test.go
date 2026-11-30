package fsmeta

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestASourceFileHasNoMethodThatCopiesAroundItsRead(t *testing.T) {
	var file any = &SourceFile{}
	if _, ok := file.(io.WriterTo); ok {
		t.Error("SourceFile is an io.WriterTo, which io.Copy would call in place of Read")
	}
	if _, ok := file.(io.ReaderFrom); ok {
		t.Error("SourceFile is an io.ReaderFrom")
	}
}

// openedWithStop opens path through an opener whose stop is requested once
// the opener has been asked allowed times after the open, and returns the
// file; the stop's error is stop.
func openedWithStop(t *testing.T, path string, allowed int, stop error,
	open func(*Opener, string) (*SourceFile, error),
) *SourceFile {
	t.Helper()
	opener := &Opener{}
	file, err := open(opener, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	asked := 0
	opener.Stop = func() error {
		if asked++; asked > allowed {
			return stop
		}
		return nil
	}
	return file
}

func TestACopyStopsWithinOneReadOfTheStop(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "evidence")
	content := bytes.Repeat([]byte("x"), 1<<20)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	stop := errors.New("stop requested")
	// The staging copy's form: io.Copy into the staged file and its hash
	// together, which has no ReadFrom of its own.
	var staged bytes.Buffer
	file := openedWithStop(t, path, 1, stop, (*Opener).OpenRegular)
	written, err := io.Copy(io.MultiWriter(&staged, sha256.New()), file)
	if !errors.Is(err, stop) || written != 32*1024 || staged.Len() != 32*1024 {
		t.Errorf("io.Copy = %d, %v, staging %d bytes; want the one 32 KiB buffer read before "+
			"the stop, then the stop's error", written, err, staged.Len())
	}
	listing := openedWithStop(t, directory, 0, stop, OpenDir)
	if entries, err := listing.ReadDir(-1); !errors.Is(err, stop) || len(entries) != 0 {
		t.Errorf("ReadDir after the stop = %v, %v; want no entries and the stop's error",
			entries, err)
	}
}
