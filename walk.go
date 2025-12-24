package file

import (
	"io/fs"
	"path/filepath"
)

func GetFiles(root string, typ uint8) ([]string, error) {
	files := make([]string, 0)
	if err := filepath.Walk(root, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && GetFileType(path) == typ {
			files = append(files, path)
		}
		return nil
	}); err != nil {
		return nil, err
	}
	return files, nil
}
