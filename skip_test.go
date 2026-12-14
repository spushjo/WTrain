package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var skipCall = regexp.MustCompile(`\bt\.Skip(f|Now)?\(`)

// A skipped test reports green while it checks nothing (08-git-and-ci.md, "Hooks").
// An environment-gated test that must skip needs an allowlist here, with its reason.
func TestNoSkippedTests(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == ".git" || d.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(src), "\n") {
			if skipCall.MatchString(line) {
				t.Errorf("%s:%d skips a test, so it can no longer fail: %s", filepath.ToSlash(path), i+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walking the repository for test files: %v", err)
	}
}
