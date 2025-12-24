package file

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
)

const (
	ENTRY_TYPE_FILE uint8 = iota
	ENTRY_TYPE_FOLDER
	ENTRY_TYPE_LINK
)

type Entry struct {
	Name string `json:"n"`
	Type uint8  `json:"t,omitempty"`
	Size uint64 `json:"s,omitempty"`
	Time uint32 `json:"m,omitempty"`
	Link string `json:"l,omitempty"`
	path string `json:"-"`
}

func (e *Entry) Encode() []byte {
	w := &bytes.Buffer{}
	writeString(w, e.Name)
	w.WriteByte(e.Type)
	if e.Type == ENTRY_TYPE_FILE {
		w.Write(uint64Bytes(e.Size))
	}
	w.Write(uint32Bytes(e.Time))
	if e.Type == ENTRY_TYPE_LINK {
		writeString(w, e.Link)
	}
	return w.Bytes()
}

func (e *Entry) Decode(b []byte) error {
	r := bytes.NewReader(b)
	var err error
	if e.Name, err = readString(r); err != nil {
		return err
	}
	if e.Type, err = r.ReadByte(); err != nil {
		return err
	}
	if e.Type == ENTRY_TYPE_FILE {
		if e.Size, err = binary.ReadUvarint(r); err != nil {
			return err
		}
	}
	if e.Time, err = readUint32(r); err != nil {
		return err
	}
	if e.Type == ENTRY_TYPE_LINK {
		if e.Link, err = readString(r); err != nil {
			return err
		}
	}
	return nil
}

func uint32Bytes(v uint32) []byte {
	b := make([]byte, 4)
	binary.BigEndian.PutUint32(b, v)
	return b
}

func uint64Bytes(v uint64) []byte {
	b := make([]byte, binary.MaxVarintLen64)
	n := binary.PutUvarint(b, v)
	return b[:n]
}

func writeString(w io.Writer, s string) {
	w.Write(uint64Bytes(uint64(len(s))))
	w.Write([]byte(s))
}

func readString(r *bytes.Reader) (string, error) {
	n, err := binary.ReadUvarint(r)
	if err != nil {
		return "", err
	}
	b := make([]byte, n)
	if _, err = io.ReadFull(r, b); err != nil {
		return "", err
	}
	return string(b), nil
}

func readUint32(r io.Reader) (uint32, error) {
	b := make([]byte, 4)
	if _, err := io.ReadFull(r, b); err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(b), nil
}

func NewEntry(f os.FileInfo, p string) *Entry {
	e := &Entry{
		Name: f.Name(),
		Time: uint32(f.ModTime().Unix()),
		path: p,
	}
	if f.IsDir() {
		e.Type = ENTRY_TYPE_FOLDER
	} else if f.Mode()&os.ModeSymlink != 0 {
		e.Type = ENTRY_TYPE_LINK
		e.Link, _ = os.Readlink(p)
	} else {
		e.Type = ENTRY_TYPE_FILE
		e.Size = uint64(f.Size())
	}
	return e
}
