package file

import (
	"crypto/sha1"
	"encoding/base32"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func GetID(r io.Reader) (string, error) {
	h := sha1.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	b := h.Sum(nil)
	return base32.StdEncoding.EncodeToString(b), nil
}

func GetFileID(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	return GetID(f)
}

func Save(file string, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		return err
	}
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, r)
	f.Close()
	if err != nil {
		os.Remove(file)
		return err
	}
	return nil
}

func Copy(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	_, err = io.Copy(dstFile, srcFile)

	return err
}

func Exist(file string) bool {
	_, err := os.Stat(file)
	return err == nil
}

func NewPath(path string) string {
	i := 0
	newpath := path
	for {
		if !Exist(newpath) {
			return newpath
		}
		i++
		newpath = fmt.Sprintf("%s_%d", path, i)
	}
}

func NewFilePath(path string) string {
	i := 0
	newpath := path
	for {
		if !Exist(newpath) {
			return newpath
		}
		i++
		ext := filepath.Ext(path)
		newpath = fmt.Sprintf("%s_%d%s", path[:len(path)-len(ext)], i, ext)
	}
}

func Open(path string, from int64) (*os.File, int64, error) {
	if from > 0 {
		fi, err := os.Stat(path)
		if err != nil || fi.Size() < from {
			from = 0
		}
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return nil, 0, err
	}
	if from > 0 {
		f.Seek(from, io.SeekStart)
	}
	return f, from, nil
}

func PathFromUID(uid uint64, folders int) string {
	s := strconv.FormatUint(uid, 16)
	n := folders << 1
	if len(s) < n {
		s = strings.Repeat("0", n-len(s)) + s
	} else if len(s) > n {
		s = s[len(s)-n:]
	}
	a := make([]string, 0, folders+1)
	for i := 0; i < n; i += 2 {
		a = append(a, s[i:i+2])
	}
	a = append(a, strconv.FormatUint(uid, 10))
	return filepath.Join(a...)
}
