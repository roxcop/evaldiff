package main

import (
	"math"
	"sort"
)

const (
	statusRegressed = "regressed"
	statusImproved  = "improved"
	statusFlat      = "flat"
)

// Change records how one case moved between two runs.
type Change struct {
	ID     string  `json:"id"`
	Base   float64 `json:"base"`
	New    float64 `json:"new"`
	Delta  float64 `json:"delta"`
	Status string  `json:"status"`
}

// Options carries the knobs that control classification.
type Options struct {
	Threshold float64
}

// Result is the outcome of comparing a base run with a newer run.
type Result struct {
	BaseModel string
	NewModel  string
	Threshold float64
	Changes   []Change
	Missing   []string
	Added     []string
}

// Compare pairs cases by id and classifies each score delta.
func Compare(base, next *Run, opts Options) Result {
	threshold := opts.Threshold
	if threshold < 0 {
		threshold = 0
	}
	res := Result{
		BaseModel: base.Model,
		NewModel:  next.Model,
		Threshold: threshold,
		Changes:   make([]Change, 0, len(next.Cases)),
	}
	baseIndex := make(map[string]Case, len(base.Cases))
	for _, c := range base.Cases {
		baseIndex[c.ID] = c
	}
	nextIndex := make(map[string]Case, len(next.Cases))
	for _, c := range next.Cases {
		nextIndex[c.ID] = c
		if b, ok := baseIndex[c.ID]; ok {
			delta := round(c.Score - b.Score)
			res.Changes = append(res.Changes, Change{c.ID, b.Score, c.Score, delta, classify(delta, threshold)})
			continue
		}
		res.Added = append(res.Added, c.ID)
	}
	for _, c := range base.Cases {
		if _, ok := nextIndex[c.ID]; !ok {
			res.Missing = append(res.Missing, c.ID)
		}
	}
	sort.Strings(res.Added)
	sort.Strings(res.Missing)
	return res
}

func classify(delta, threshold float64) string {
	switch {
	case delta < 0 && delta <= -threshold:
		return statusRegressed
	case delta > 0 && delta >= threshold:
		return statusImproved
	}
	return statusFlat
}

// Regressions returns the cases that fell by at least the threshold.
func (r Result) Regressions() []Change { return r.byStatus(statusRegressed) }

// Improvements returns the cases that gained at least the threshold.
func (r Result) Improvements() []Change { return r.byStatus(statusImproved) }

func (r Result) byStatus(status string) []Change {
	out := make([]Change, 0, len(r.Changes))
	for _, c := range r.Changes {
		if c.Status == status {
			out = append(out, c)
		}
	}
	return out
}

func round(v float64) float64 { return math.Round(v*1e6) / 1e6 }
