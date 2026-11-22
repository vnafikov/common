package unionfs

import (
	"cmp"
	"errors"
	"io/fs"
	"slices"
)

var (
	_ fs.ReadDirFS  = FS(nil)
	_ fs.ReadFileFS = FS(nil)
	_ fs.StatFS     = FS(nil)
	_ fs.SubFS      = FS(nil)
)

type FS []fs.FS

func (ufs FS) Open(path string) (fs.File, error) {
	for _, fsys := range ufs {
		file, err := fsys.Open(path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, err
		}

		info, err := file.Stat()
		if err != nil {
			return nil, err
		}
		if info.IsDir() {
			return &dirFile{
				File: file,
				ufs:  ufs,
				path: path,
			}, nil
		}
		return file, nil
	}
	return nil, fs.ErrNotExist
}

func (ufs FS) ReadDir(path string) ([]fs.DirEntry, error) {
	exists := false
	var (
		entries []fs.DirEntry
		seen    map[string]struct{}
	)
	for _, fsys := range ufs {
		fsEntries, err := fs.ReadDir(fsys, path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, err
		}

		exists = true
		fsEntryCount := len(fsEntries)
		if fsEntryCount == 0 {
			continue
		}

		if len(entries) == 0 {
			entries = append(entries, fsEntries...)
			seen = make(map[string]struct{}, fsEntryCount)
			for _, entry := range fsEntries {
				seen[entry.Name()] = struct{}{}
			}
			continue
		}

		for _, entry := range fsEntries {
			entryName := entry.Name()
			if _, ok := seen[entryName]; !ok {
				entries = append(entries, entry)
				seen[entryName] = struct{}{}
			}
		}
	}
	if !exists {
		return nil, fs.ErrNotExist
	}

	sortEntries(entries)
	return entries, nil
}

func sortEntries(entries []fs.DirEntry) {
	slices.SortFunc(entries, func(a, b fs.DirEntry) int {
		return cmp.Compare(a.Name(), b.Name())
	})
}

func (ufs FS) ReadFile(path string) ([]byte, error) {
	for _, fsys := range ufs {
		data, err := fs.ReadFile(fsys, path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		return data, err
	}
	return nil, fs.ErrNotExist
}

func (ufs FS) Stat(path string) (fs.FileInfo, error) {
	for _, fsys := range ufs {
		info, err := fs.Stat(fsys, path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		return info, err
	}
	return nil, fs.ErrNotExist
}

func (ufs FS) Sub(path string) (fs.FS, error) {
	subUnionFS := make(FS, 0, len(ufs))
	for _, fsys := range ufs {
		subFS, err := fs.Sub(fsys, path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				continue
			}
			return nil, err
		}

		subUnionFS = append(subUnionFS, subFS)
	}
	if len(subUnionFS) == 0 {
		return nil, fs.ErrNotExist
	}
	return subUnionFS, nil
}
