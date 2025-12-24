package folder

import (
	"io"
	"os"
	"path/filepath"

	"github.com/oxzjh/file"
)

type IDownloader interface {
	Download(*Entry, io.Writer, int64, func(int64)) error
	OnProgress(int64)
	OnDownloaded()
}

func Download(dirname string, folder *Folder, downloader IDownloader) error {
	for _, entry := range folder.Entries {
		path := filepath.Join(dirname, entry.Path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err := downloadEntry(entry, path, 0, folder, downloader); err != nil {
			return err
		}
	}
	return nil
}

func downloadEntry(entry *Entry, path string, from int64, folder *Folder, downloader IDownloader) error {
	writer, from, err := file.Open(path, from)
	if err != nil {
		return err
	}
	defer writer.Close()
	if err := downloader.Download(entry, writer, from, func(loaded int64) {
		downloader.OnProgress(folder.Loaded + loaded)
	}); err != nil {
		return err
	}
	folder.Loaded += entry.Size
	folder.Entries = folder.Entries[1:]
	downloader.OnDownloaded()
	return nil
}
