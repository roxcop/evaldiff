package main

import (
	"os"
	"path/filepath"
	"testing"
)

func newRun(model string, cases ...Case) *Run {
	return &Run{Model: model, Dataset: "rpc-endpoints-v3", Cases: cases}
}

func TestCompareClassifiesDeltas(t *testing.T) {
	base := newRun("base", Case{ID: "a", Score: 0.9}, Case{ID: "b", Score: 0.5}, Case{ID: "c", Score: 0.7})
	next := newRun("next", Case{ID: "a", Score: 0.88}, Case{ID: "b", Score: 0.51}, Case{ID: "c", Score: 0.9})
	res := Compare(base, next, Options{Threshold: 0.02})
	if got := res.Regressions(); len(got) != 1 || got[0].ID != "a" {
		t.Fatalf("regressions = %v, want case a", got)
	}
	if got := res.Improvements(); len(got) != 1 || got[0].ID != "c" {
		t.Fatalf("improvements = %v, want case c", got)
	}
	if res.Changes[1].Status != statusFlat {
		t.Fatalf("case b status = %q, want flat", res.Changes[1].Status)
	}
}

func TestCompareTracksMissingAndAdded(t *testing.T) {
	base := newRun("base", Case{ID: "keep", Score: 0.4}, Case{ID: "gone", Score: 0.6})
	next := newRun("next", Case{ID: "keep", Score: 0.4}, Case{ID: "fresh", Score: 0.2})
	res := Compare(base, next, Options{Threshold: 0.02})
	if len(res.Missing) != 1 || res.Missing[0] != "gone" {
		t.Fatalf("missing = %v, want [gone]", res.Missing)
	}
	if len(res.Added) != 1 || res.Added[0] != "fresh" {
		t.Fatalf("added = %v, want [fresh]", res.Added)
	}
}

func TestLoadRunStreamsJSONL(t *testing.T) {
	path := filepath.Join(t.TempDir(), "run.jsonl")
	body := `{"model":"rpc-mini-7b","dataset":"rpc-endpoints-v3"}
{"id":"a","score":0.5}
{"id":"b","score":0.9,"passed":true}
`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	run, err := LoadRun(path)
	if err != nil {
		t.Fatalf("LoadRun: %v", err)
	}
	if run.Model != "rpc-mini-7b" || len(run.Cases) != 2 {
		t.Fatalf("run = %+v", run)
	}
}

func TestLoadRunRejectsDuplicateIDs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dup.json")
	body := `{"model":"m","dataset":"d","cases":[{"id":"a"},{"id":"a"}]}`
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadRun(path); err == nil {
		t.Fatal("expected duplicate id error")
	}
}

func TestSplitArgsAcceptsTrailingFlags(t *testing.T) {
	paths, flags, err := splitArgs([]string{"base.json", "new.json", "--threshold", "0.05"})
	if err != nil {
		t.Fatalf("splitArgs: %v", err)
	}
	if len(paths) != 2 || paths[1] != "new.json" {
		t.Fatalf("paths = %v", paths)
	}
	if len(flags) != 2 || flags[1] != "0.05" {
		t.Fatalf("flags = %v", flags)
	}
}
