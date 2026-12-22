// Package testpath finds TSMA sources for both source and generated tests.
package testpath

import (
	"os"
	"path/filepath"
	"testing"
)

// Integration tests change working directory after package initialization.
var startDir, startErr = os.Getwd()

// Root finds the nearest project manifest without assuming the build layout.
func Root(t testing.TB) string {
	t.Helper()
	dir, err := startDir, startErr
	if err != nil {
		t.Fatal(err)
	}
	for {
		path := filepath.Join(dir, "yongol", "manifest.yaml")
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return dir
		} else if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("TSMA yongol/manifest.yaml not found")
		}
		dir = parent
	}
}
