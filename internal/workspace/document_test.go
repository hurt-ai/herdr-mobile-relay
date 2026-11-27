package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func writeDoc(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadDocumentInsideARootIsRead(t *testing.T) {
	root := t.TempDir()
	doc := filepath.Join(root, "plans", "1_Stage.md")
	writeDoc(t, doc, "# Stage\n\nbody")

	file, err := ReadDocument([]string{t.TempDir(), root}, doc)
	if err != nil {
		t.Fatalf("ReadDocument: %v", err)
	}
	if file.Text != "# Stage\n\nbody" || file.Kind != "text" || file.Path != doc {
		t.Fatalf("file = %+v", file)
	}
}

func TestReadDocumentRefusesWhatIsNotAnAllowedMarkdownFile(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writeDoc(t, filepath.Join(outside, "secret.md"), "secret")
	writeDoc(t, filepath.Join(root, "notes.txt"), "plain")
	if err := os.Symlink(filepath.Join(outside, "secret.md"), filepath.Join(root, "link.md")); err != nil {
		t.Fatal(err)
	}

	cases := map[string]struct {
		roots []string
		path  string
	}{
		"outside every root":     {[]string{root}, filepath.Join(outside, "secret.md")},
		"escape through ..":      {[]string{root}, root + "/../" + filepath.Base(outside) + "/secret.md"},
		"symlink leading out":    {[]string{root}, filepath.Join(root, "link.md")},
		"not markdown":           {[]string{root}, filepath.Join(root, "notes.txt")},
		"relative path":          {[]string{root}, "notes.md"},
		"no roots configured":    {nil, filepath.Join(outside, "secret.md")},
		"missing file in a root": {[]string{root}, filepath.Join(root, "absent.md")},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			file, err := ReadDocument(tc.roots, tc.path)
			if err == nil {
				t.Fatalf("read %q: %+v, want a refusal", tc.path, file)
			}
			if _, public := err.(*Error); !public {
				t.Fatalf("error %T %v is not a public error", err, err)
			}
		})
	}
}
