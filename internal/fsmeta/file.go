package fsmeta

import (
	"io/fs"
	"os"
	"syscall"
)

// SourceFile is a file or directory of the source that an Opener opened. It
// holds the *os.File unexported and has only the methods the run uses, so
// no read reaches the file but through Read and ReadDir, which ask the
// opener first (Opener.Stopped): after a stop request nothing more is read,
// whichever loop is reading. It has no WriteTo or ReadFrom, so io.Copy from
// it reads through Read rather than a copy the system makes on its own.
type SourceFile struct {
	file   *os.File
	opener *Opener
}

// source returns file, just opened and admitted, as the opener's SourceFile.
func (o *Opener) source(file *os.File) *SourceFile {
	return &SourceFile{file: file, opener: o}
}

// Read reads up to len(data) bytes of the file, or returns the stop's error
// once a stop is requested.
func (f *SourceFile) Read(data []byte) (int, error) {
	if err := f.opener.Stopped(); err != nil {
		return 0, err
	}
	return f.file.Read(data)
}

// ReadDir reads the directory's entries as (*os.File).ReadDir does, or
// returns the stop's error once a stop is requested.
func (f *SourceFile) ReadDir(n int) ([]os.DirEntry, error) {
	if err := f.opener.Stopped(); err != nil {
		return nil, err
	}
	return f.file.ReadDir(n)
}

// Seek sets the offset of the next Read, as (*os.File).Seek does.
func (f *SourceFile) Seek(offset int64, whence int) (int64, error) {
	return f.file.Seek(offset, whence)
}

// Stat describes the open file from its handle, as (*os.File).Stat does.
func (f *SourceFile) Stat() (fs.FileInfo, error) {
	return f.file.Stat()
}

// SyscallConn gives the system handle, as (*os.File).SyscallConn does, for
// the calls on a handle that Windows needs (its identity, its times).
func (f *SourceFile) SyscallConn() (syscall.RawConn, error) {
	return f.file.SyscallConn()
}

// Close closes the file.
func (f *SourceFile) Close() error {
	return f.file.Close()
}
