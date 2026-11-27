package workspace

import (
	"io/fs"
	"path/filepath"
	"strings"
)

var documentExtensions = map[string]bool{".md": true, ".markdown": true}

// ReadDocument reads a Markdown file an agent linked to, by absolute path, from inside one of the allowed roots.
func ReadDocument(roots []string, path string) (File, error) {
	path = strings.TrimSpace(path)
	if !filepath.IsAbs(path) {
		return File{}, publicError("Document path must be absolute")
	}
	path = filepath.Clean(path)
	if !documentExtensions[strings.ToLower(filepath.Ext(path))] {
		return File{}, publicError("Only Markdown documents can be opened")
	}
	for _, configured := range roots {
		root, err := openWorkspace(configured)
		if err != nil {
			continue
		}
		canonical := root.path
		root.Close()
		rel, ok := relativeInside(path, filepath.Clean(configured), canonical)
		if !ok {
			continue
		}
		file, err := ReadFile(canonical, rel)
		if err != nil {
			return File{}, err
		}
		file.Path = path
		return file, nil
	}
	return File{}, publicError("Document is outside the allowed folders")
}

// relativeInside names path relative to the root, written either as configured or resolved; the os.Root read refuses any symlink out.
func relativeInside(path string, roots ...string) (string, bool) {
	for _, root := range roots {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			continue
		}
		rel = filepath.ToSlash(rel)
		if rel != "." && !strings.HasPrefix(rel, "../") && fs.ValidPath(rel) {
			return rel, true
		}
	}
	return "", false
}
