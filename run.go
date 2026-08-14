package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Case is one evaluation example with the score reported by a harness.
type Case struct {
	ID     string   `json:"id"`
	Score  float64  `json:"score"`
	Passed bool     `json:"passed"`
	Tags   []string `json:"tags,omitempty"`
}

// Run is a full evaluation run: header fields plus every scored case.
type Run struct {
	Model   string `json:"model"`
	Dataset string `json:"dataset"`
	Created string `json:"created,omitempty"`
	Cases   []Case `json:"cases"`
}

const maxRecordBytes = 4 << 20

// LoadRun reads a run file. It accepts a single JSON object with a "cases"
// array as well as newline delimited JSON: one header line followed by one
// case per line. Blank lines and lines starting with '#' are skipped.
func LoadRun(path string) (*Run, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), maxRecordBytes)

	var lines []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan %s: %w", path, err)
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("%s: no records found", path)
	}

	run := new(Run)
	if len(lines) == 1 {
		if err := json.Unmarshal([]byte(lines[0]), run); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
	} else {
		if err := json.Unmarshal([]byte(lines[0]), run); err != nil {
			return nil, fmt.Errorf("%s header: %w", path, err)
		}
		for i, line := range lines[1:] {
			var c Case
			if err := json.Unmarshal([]byte(line), &c); err != nil {
				return nil, fmt.Errorf("%s line %d: %w", path, i+2, err)
			}
			run.Cases = append(run.Cases, c)
		}
	}
	if len(run.Cases) == 0 {
		return nil, fmt.Errorf("%s: no cases", path)
	}
	if err := checkIDs(path, run.Cases); err != nil {
		return nil, err
	}
	return run, nil
}

func checkIDs(path string, cases []Case) error {
	seen := make(map[string]struct{}, len(cases))
	for _, c := range cases {
		if strings.TrimSpace(c.ID) == "" {
			return fmt.Errorf("%s: case with empty id", path)
		}
		if _, dup := seen[c.ID]; dup {
			return fmt.Errorf("%s: duplicate case id %q", path, c.ID)
		}
		seen[c.ID] = struct{}{}
	}
	return nil
}
