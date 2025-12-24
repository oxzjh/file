package folder

import (
	"io/fs"
	"path/filepath"
)

type Folder struct {
	Root    string   `json:"r"`
	Total   int64    `json:"t"`
	Loaded  int64    `json:"l,omitempty"`
	Entries []*Entry `json:"e"`
}

type Entry struct {
	ID   string `json:"i,omitempty"`
	Path string `json:"p"`
	Size int64  `json:"s"`
}

func ReadDir(dirname string) (*Folder, error) {
	root := filepath.Dir(dirname)
	folder := &Folder{Root: root}
	if err := filepath.Walk(dirname, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && info.Mode()&fs.ModeSymlink == 0 {
			size := info.Size()
			folder.Total += size
			relpath, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			folder.Entries = append(folder.Entries, &Entry{"", filepath.ToSlash(relpath), size})
		}
		return err
	}); err != nil {
		return nil, err
	}
	return folder, nil
}
