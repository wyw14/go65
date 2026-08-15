package archive

import (
	"path/filepath"
	"strings"
)

func Target(root, name string) (string, bool) {
	p := filepath.Clean(filepath.Join(root, name))
	r := filepath.Clean(root)
	rel, e := filepath.Rel(r, p)
	if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return p, true
}
