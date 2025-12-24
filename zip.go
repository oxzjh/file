package file

import (
	"archive/zip"
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func Zip(dst io.Writer, src string) error {
	stat, err := os.Stat(src)
	if err != nil {
		return err
	}
	w := zip.NewWriter(dst)
	defer w.Close()

	if stat.IsDir() {
		return filepath.Walk(src, func(path string, info fs.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.Mode().IsRegular() {
				return zipFile(w, path)
			}
			return nil
		})
	}

	return zipFile(w, src)
}

func zipFile(w *zip.Writer, path string) error {
	writer, err := w.Create(path)
	if err != nil {
		return err
	}
	reader, err := os.Open(path)
	if err != nil {
		return err
	}
	defer reader.Close()
	if _, err = io.Copy(writer, reader); err != nil {
		return err
	}
	return nil
}

func Unzip(dst string, src *zip.Reader) error {
	for _, file := range src.File {
		if file.Mode().IsDir() {
			continue
		}
		path := filepath.Join(dst, file.Name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if err := unzipFile(file, path); err != nil {
			return err
		}
	}
	return nil
}

func unzipFile(file *zip.File, path string) error {
	f, err := file.Open()
	if err != nil {
		return err
	}
	defer f.Close()

	w, err := os.Create(path)
	if err != nil {
		return err
	}
	defer w.Close()
	_, err = io.Copy(w, f)
	return err
}

func ZipFile(dst, src string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	w, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer w.Close()
	return Zip(w, src)
}

func UnzipFile(dst, src string) error {
	reader, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer reader.Close()
	return Unzip(dst, &reader.Reader)
}

func UnzipBytes(dst string, src []byte) error {
	reader, err := zip.NewReader(bytes.NewReader(src), int64(len(src)))
	if err != nil {
		return err
	}
	return Unzip(dst, reader)
}
