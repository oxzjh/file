package folder

import (
	"io"
	"os"
	"path/filepath"
)

type IUploader interface {
	Upload(string, *Entry, string, io.ReadSeeker, int64, func(int64)) error
	OnProgress(int64)
	OnUploaded()
}

func Upload(id string, folder *Folder, uploader IUploader) error {
	for _, entry := range folder.Entries {
		if err := uploadEntry(id, entry, folder, uploader); err != nil {
			return err
		}
	}
	return nil
}

func uploadEntry(id string, entry *Entry, folder *Folder, uploader IUploader) error {
	path := filepath.Join(folder.Root, entry.Path)
	reader, err := os.Open(filepath.Join(folder.Root, entry.Path))
	if err != nil {
		return err
	}
	defer reader.Close()
	fi, err := reader.Stat()
	if err != nil {
		return err
	}
	if err := uploader.Upload(id, entry, filepath.Base(path), reader, fi.Size(), func(loaded int64) {
		uploader.OnProgress(folder.Loaded + loaded)
	}); err != nil {
		return err
	}
	folder.Loaded += entry.Size
	folder.Entries = folder.Entries[1:]
	uploader.OnUploaded()
	return nil
}
