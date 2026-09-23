# evaldiff

`evaldiff` compares two evaluation runs and reports the cases whose scores
moved, so a prompt or model change reads as a reviewable diff instead of a
single aggregate number.

## Quick start

```sh
git clone https://github.com/roxcop/evaldiff
cd evaldiff
go run . base.json new.json --threshold 0.02
```

```text
case        delta    base    new     status
math-042    -0.180   0.910   0.730   regressed
math-117    +0.050   0.620   0.670   improved

1 regressed, 1 improved, 10 unchanged
missing from new run: code-310
```

The process exits 1 when at least one case regressed, 2 on usage or input
errors, and 0 otherwise, so it drops straight into a CI step.

## Input format

A run file is either a single JSON object with a `cases` array or newline
delimited JSON: one header line followed by one case per line.

```json
{"model": "rpc-mini-7b", "dataset": "rpc-endpoints-v3", "created": "2025-02-11"}
{"id": "math-042", "score": 0.73, "passed": false, "tags": ["math"]}
{"id": "code-310", "score": 0.88, "passed": true, "tags": ["code", "rpc"]}
```

Duplicate ids are rejected while loading. Scores may be any finite number;
the usual range is 0 to 1.

## Options

| flag | default | meaning |
| --- | --- | --- |
| `--threshold` | 0.02 | smallest score drop reported as a regression |

Flags may appear before or after the two paths; `--` stops flag parsing.

## Output

The table lists every case whose delta reaches the threshold, then the counts.
Cases present in only one run are named separately so a renamed or dropped
example stays visible instead of disappearing from the comparison.

## Project layout

- `main.go` flag parsing, exit codes, and the text report
- `run.go` streaming loader built on bufio.Scanner
- `diff.go` pairing and status classification

## Development

```sh
go test ./...
go vet ./...
```

Tests cover threshold edges, missing and added cases, and the JSONL loader.

## Limitations

Only per-case scores are compared; sampling noise and judge variance are not
modelled. Both runs must share case ids to line up.

Released under the MIT license; see LICENSE.
