package file

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
)

const (
	ORDER_NAME uint8 = iota
	ORDER_TIME
	ORDER_SIZE
)

func ReadDir(dirname string) ([]*Entry, error) {
	f, err := os.Open(dirname)
	if err != nil {
		return nil, err
	}
	list, err := f.Readdir(-1)
	f.Close()
	if err != nil {
		return nil, err
	}

	entries := make([]*Entry, len(list))
	for i, v := range list {
		entries[i] = NewEntry(v, filepath.Join(dirname, v.Name()))
	}

	return entries, nil
}

func QueryDir(dirname string, typ, order uint8, desc, includeHidden bool) ([]*Entry, error) {
	list, err := ReadDir(dirname)
	if err != nil {
		return nil, err
	}

	return filterAndSort(list, typ, order, desc, includeHidden), nil
}

func QueryDirPage(dirname string, typ, order uint8, desc, includeHidden bool, count, page int) ([]*Entry, int, error) {
	entries, err := QueryDir(dirname, typ, order, desc, includeHidden)
	if err != nil {
		return nil, 0, err
	}
	n := len(entries)
	if n == 0 && page == 0 {
		return entries, 0, nil
	}
	start := count * page
	if n <= start {
		return nil, n, errors.New("no file for this page")
	}
	end := start + count
	if n <= end {
		return entries[start:], n, nil
	}
	return entries[start : start+count], n, nil
}

func SearchDir(dirname, q string, typ, order uint8, desc, includeHidden bool) ([]*Entry, error) {
	matches, err := filepath.Glob(filepath.Join(dirname, "*"+q+"*"))
	if err != nil {
		return nil, err
	}
	entries := make([]*Entry, len(matches))
	for i, v := range matches {
		f, _ := os.Lstat(v)
		entries[i] = NewEntry(f, v)
	}
	return filterAndSort(entries, typ, order, desc, includeHidden), nil
}

func filterAndSort(list []*Entry, typ, order uint8, desc, includeHidden bool) []*Entry {
	var entries []*Entry
	if typ == TYPE_FILE && includeHidden {
		entries = list
	} else {
		entries = make([]*Entry, 0, len(list))
		for _, entry := range list {
			if !includeHidden && IsHiddenOrSystem(entry.path) {
				continue
			}
			if typ > 0 && (entry.Type == ENTRY_TYPE_FOLDER || GetFileType(entry.Name) != typ) {
				continue
			}
			entries = append(entries, entry)
		}
	}

	sort.Slice(entries, func(i, j int) bool {
		isDiri := entries[i].Type == ENTRY_TYPE_FOLDER
		isDirj := entries[j].Type == ENTRY_TYPE_FOLDER
		if isDiri == isDirj {
			if order == ORDER_TIME {
				if desc {
					return entries[i].Time > entries[j].Time
				}
				return entries[i].Time < entries[j].Time
			}
			if order == ORDER_SIZE {
				if isDiri {
					return entries[i].Name < entries[j].Name
				}
				if desc {
					return entries[i].Size > entries[j].Size
				}
				return entries[i].Size < entries[j].Size
			}
			if desc {
				return entries[i].Name > entries[j].Name
			}
			return entries[i].Name < entries[j].Name
		}
		return isDiri
	})

	return entries
}
