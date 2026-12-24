package assets

import (
	"path"
	"strings"
	"sync"
)

// FileNameIndex finds the files of a pack by name. EnumerateFiles goes through the whole pack on every call, which for
// a pack kept as a directory means a stat of each of its thousands of files; this lists the pack once, on first use.
type FileNameIndex struct {
	provider ResourceProvider
	mu       sync.Mutex
	paths    map[string][]string // lower-case file name -> sorted paths
}

func NewFileNameIndex(provider ResourceProvider) *FileNameIndex {
	return &FileNameIndex{provider: provider}
}

// Find returns the sorted paths of the files called fileName, in any case, anywhere below directory ("" for the whole
// pack).
func (index *FileNameIndex) Find(directory string, fileName string) ([]string, error) {
	paths, err := index.load()
	if err != nil {
		return nil, err
	}

	var found []string
	for _, candidate := range paths[strings.ToLower(fileName)] {
		if isWithinDirectory(candidate, directory, true) {
			found = append(found, candidate)
		}
	}
	return found, nil
}

func (index *FileNameIndex) load() (map[string][]string, error) {
	index.mu.Lock()
	defer index.mu.Unlock()
	if index.paths != nil {
		return index.paths, nil
	}

	// A failed listing isn't kept, so the next call tries again.
	files, err := index.provider.EnumerateFiles("", "*", true)
	if err != nil {
		return nil, err
	}
	paths := make(map[string][]string, len(files))
	for _, file := range files {
		name := strings.ToLower(path.Base(file))
		paths[name] = append(paths[name], file)
	}
	index.paths = paths
	return paths, nil
}
