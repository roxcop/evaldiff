package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteTextListsRegressions(t *testing.T) {
	base := newRun("base", Case{ID: "a", Score: 0.9}, Case{ID: "b", Score: 0.5})
	next := newRun("next", Case{ID: "a", Score: 0.8}, Case{ID: "b", Score: 0.5})
	var buf bytes.Buffer
	if err := writeText(&buf, Compare(base, next, Options{Threshold: 0.02})); err != nil {
		t.Fatalf("writeText: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"regressed", "1 regressed", "1 unchanged"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
}

func TestRunReturnsExitCodeForRegression(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "base.json")
	nextPath := filepath.Join(dir, "next.json")
	write := func(path, body string) {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(basePath, `{"model":"m","dataset":"d","cases":[{"id":"a","score":0.9}]}`)
	write(nextPath, `{"model":"m","dataset":"d","cases":[{"id":"a","score":0.7}]}`)
	var out, errOut bytes.Buffer
	if code := run([]string{basePath, nextPath}, &out, &errOut); code != 1 {
		t.Fatalf("exit code = %d, want 1 (stderr: %s)", code, errOut.String())
	}
}
