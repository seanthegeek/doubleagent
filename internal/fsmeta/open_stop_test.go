package fsmeta

import (
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
)

// boundaryCalls are the functions that open, list or size a source path,
// each called on path through opener, giving the error a caller sees.
func boundaryCalls() map[string]func(opener *Opener, path string) error {
	return map[string]func(opener *Opener, path string) error{
		"Open": func(opener *Opener, path string) error {
			_, err := opener.Open(path)
			return err
		},
		"OpenRegular": func(opener *Opener, path string) error {
			_, err := opener.OpenRegular(path)
			return err
		},
		"OpenDir": func(opener *Opener, path string) error {
			_, err := OpenDir(opener, path)
			return err
		},
		"ListError": func(opener *Opener, path string) error {
			listError, refused := ListError(opener, path)
			return errors.Join(listError, refused)
		},
		"DiskUsageBytes": func(opener *Opener, path string) error {
			_, err := DiskUsageBytes(opener, path)
			return err
		},
	}
}

func TestEveryOpenAndListingRefusesBeforeItsSystemCallOnceAStopIsRequested(t *testing.T) {
	missing := filepath.ToSlash(filepath.Join(t.TempDir(), "missing"))
	stop := errors.New("stop requested")
	for name, call := range boundaryCalls() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			stopped := &Opener{Stop: func() error { return stop }}
			// A missing path fails at the system call, so only a check made
			// before it can give the stop's error.
			if err := call(stopped, missing); !errors.Is(err, stop) || errors.Is(err, fs.ErrNotExist) {
				t.Errorf("after a stop: %v, want the stop's error alone", err)
			}
			for _, opener := range []*Opener{nil, {}, {Stop: func() error { return nil }}} {
				err := call(opener, missing)
				if name == "DiskUsageBytes" {
					if err != nil {
						t.Errorf("opener %+v: %v, want a missing tree sized 0 with no error", opener, err)
					}
				} else if !errors.Is(err, fs.ErrNotExist) {
					t.Errorf("opener %+v: %v, want the missing path's error", opener, err)
				}
			}
		})
	}
}
