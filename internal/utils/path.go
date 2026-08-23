package utils

import (
	"path/filepath"
	"strings"
)

func GetFilenameWithoutExtension(path string) string {
	nameWithExtension := filepath.Base(path)
	extension := filepath.Ext(nameWithExtension)
	return strings.TrimRight(nameWithExtension, extension)
}
