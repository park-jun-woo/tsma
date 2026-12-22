package testpath

import (
	"os"
	"path/filepath"
	"testing"
)

// Fixture skips only when the entire local fixture collection is absent.
// Some negative tests intentionally request a nonexistent child.
func Fixture(t testing.TB, name string) string {
	t.Helper()
	base := filepath.Join(Root(t), "testdata")
	info, err := os.Stat(base)
	if os.IsNotExist(err) {
		t.Skip("optional local testdata directory not installed")
	}
	if err != nil {
		t.Fatal(err)
	}
	if !info.IsDir() {
		t.Fatalf("%s is not a directory", base)
	}
	return filepath.Join(base, name)
}
