package fsmeta

// sumFileSizes returns the size of path when its lstat says it is a file,
// the sizes of the files below it when it is a directory, else 0, or the
// stop's error once a stop is requested (Stopped), asked before each entry
// is looked at, since a listing of many files is sized without an open.
func (walk usageWalk) sumFileSizes(path string) (int64, error) {
	if err := walk.opener.Stopped(); err != nil {
		return 0, err
	}
	meta, err := Lstat(path)
	if err != nil {
		return 0, nil
	}
	switch meta.Kind {
	case File:
		return meta.Size, nil
	case Dir:
	default:
		return 0, nil
	}
	if walk.beforeOpen != nil {
		walk.beforeOpen(path)
	}
	handle, err := openDirectoryItself(walk.opener, path)
	if err != nil {
		return 0, nil
	}
	defer handle.Close()
	entries, _ := handle.ReadDir(-1)
	var total int64
	for _, entry := range entries {
		size, err := walk.sumFileSizes(path + "/" + entry.Name())
		if err != nil {
			return 0, err
		}
		total += size
	}
	return total, nil
}

// usageWalk is one sizing of a directory tree: the run's opener, and
// beforeOpen, which a test sets to change a directory between the lstat
// that typed it and the open that lists it.
type usageWalk struct {
	opener     *Opener
	beforeOpen func(path string)
}

// DiskUsageBytes returns the size of the directory tree at dir: the sum of
// the sizes of the files under it, each path counted once (a file with
// several hard links is counted under each), or the stop's error once a
// stop is requested (Opener.Stopped), asked before each entry. Only
// directories are descended; a link is neither counted nor followed, dir
// included. An unreadable directory contributes what could be read, and dir
// that cannot be examined gives 0. Each directory is opened through opener,
// whose Admit judges the handle on an image run.
func DiskUsageBytes(opener *Opener, dir string) (int64, error) {
	return usageWalk{opener: opener}.sumFileSizes(dir)
}
