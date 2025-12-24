package file

import (
	"path/filepath"
	"strings"
)

const (
	EXT_FILE uint8 = iota
	EXT_TXT
	EXT_DOC
	EXT_XLS
	EXT_PPT
	EXT_PDF
	EXT_PIC
	EXT_AUD
	EXT_VID
	EXT_ZIP
	EXT_BT
)

const (
	TYPE_FILE uint8 = iota
	TYPE_DOC
	TYPE_PIC
	TYPE_AUD
	TYPE_VID
)

var (
	extTypes  map[string]uint8
	fileTypes map[string]uint8
)

func init() {
	txt := []string{"txt"}
	doc := []string{"doc", "docx"}
	xls := []string{"xls", "xlsx", "csv"}
	ppt := []string{"ppt", "pptx"}
	pdf := []string{"pdf"}
	pic := []string{"jpg", "jpeg", "png", "gif", "webp", "bmp", "tif", "tiff"}
	aud := []string{"mp3", "wma", "wav", "ape", "flac", "ogg", "aac"}
	vid := []string{"mp4", "avi", "wmv", "mkv", "rm", "rmvb", "flv", "webm"}
	zip := []string{"zip", "rar", "tar", "gz", "bz2", "7z"}
	bt := []string{"bt", "torrent"}

	extTypes = map[string]uint8{}
	fileTypes = map[string]uint8{}

	for _, ext := range txt {
		extTypes[ext] = EXT_TXT
		fileTypes[ext] = TYPE_DOC
	}
	for _, ext := range doc {
		extTypes[ext] = EXT_DOC
		fileTypes[ext] = TYPE_DOC
	}
	for _, ext := range xls {
		extTypes[ext] = EXT_XLS
		fileTypes[ext] = TYPE_DOC
	}
	for _, ext := range ppt {
		extTypes[ext] = EXT_PPT
		fileTypes[ext] = TYPE_DOC
	}
	for _, ext := range pdf {
		extTypes[ext] = EXT_PDF
		fileTypes[ext] = TYPE_DOC
	}
	for _, ext := range pic {
		extTypes[ext] = EXT_PIC
		fileTypes[ext] = TYPE_PIC
	}
	for _, ext := range aud {
		extTypes[ext] = EXT_AUD
		fileTypes[ext] = TYPE_AUD
	}
	for _, ext := range vid {
		extTypes[ext] = EXT_VID
		fileTypes[ext] = TYPE_VID
	}
	for _, ext := range zip {
		extTypes[ext] = EXT_ZIP
	}
	for _, ext := range bt {
		extTypes[ext] = EXT_BT
	}
}

func GetFileExt(name string) uint8 {
	ext := filepath.Ext(name)
	if len(ext) < 3 {
		return EXT_FILE
	}
	return extTypes[strings.ToLower(ext[1:])]
}

func GetFileType(name string) uint8 {
	ext := filepath.Ext(name)
	if len(ext) < 3 {
		return EXT_FILE
	}
	return fileTypes[strings.ToLower(ext[1:])]
}
