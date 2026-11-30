package projecttest

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// File returns the absolute path of rel, a slash-separated path from the
// module's root, such as "mise.toml" or "scripts/service-pins.sh". The root
// is the directory of the go.mod nearest the working directory, as `go test`
// runs a package's tests in their own directory. A file that isn't there
// fails the test.
func File(t testing.TB, rel string) string {
	t.Helper()
	root := moduleRoot(t)
	path := filepath.Join(root, filepath.FromSlash(rel))
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("projecttest: %v", err)
	}
	return path
}

func moduleRoot(t testing.TB) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for d := dir; ; {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d
		} else if !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("projecttest: %v", err)
		}
		parent := filepath.Dir(d)
		if parent == d {
			t.Fatalf("projecttest: no go.mod at or above %s", dir)
		}
		d = parent
	}
}
