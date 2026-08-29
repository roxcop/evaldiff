package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"
)

const usageText = `usage: evaldiff [flags] base.json new.json

Compare two evaluation runs and exit 1 when a case drops by more than the
threshold.`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	paths, flagArgs, err := splitArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, "evaldiff:", err)
		return 2
	}

	fs := flag.NewFlagSet("evaldiff", flag.ContinueOnError)
	fs.SetOutput(stderr)
	threshold := fs.Float64("threshold", 0.02, "score drop that counts as a regression")
	if err := fs.Parse(flagArgs); err != nil {
		return 2
	}
	if *threshold < 0 {
		fmt.Fprintln(stderr, "evaldiff: threshold must be zero or greater")
		return 2
	}
	if len(paths) != 2 {
		fmt.Fprintln(stderr, usageText)
		return 2
	}

	base, err := LoadRun(paths[0])
	if err != nil {
		fmt.Fprintln(stderr, "evaldiff:", err)
		return 2
	}
	next, err := LoadRun(paths[1])
	if err != nil {
		fmt.Fprintln(stderr, "evaldiff:", err)
		return 2
	}

	result := Compare(base, next, Options{Threshold: *threshold})
	if err := writeText(stdout, result); err != nil {
		fmt.Fprintln(stderr, "evaldiff:", err)
		return 1
	}
	if len(result.Regressions()) > 0 {
		return 1
	}
	return 0
}

var boolFlags = map[string]bool{"-h": true, "--help": true}

// splitArgs separates positional paths from flags so either may come first.
func splitArgs(args []string) (paths, flags []string, err error) {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			paths = append(paths, args[i+1:]...)
			break
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			paths = append(paths, arg)
			continue
		}
		flags = append(flags, arg)
		if strings.Contains(arg, "=") || boolFlags[arg] {
			continue
		}
		if i+1 >= len(args) {
			return nil, nil, fmt.Errorf("flag %s needs a value", arg)
		}
		i++
		flags = append(flags, args[i])
	}
	return paths, flags, nil
}

// writeText prints a table of moved cases followed by a summary line.
func writeText(w io.Writer, res Result) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "case\tdelta\tbase\tnew\tstatus")
	for _, c := range res.Changes {
		if c.Status == statusFlat {
			continue
		}
		fmt.Fprintf(tw, "%s\t%+.3f\t%.3f\t%.3f\t%s\n", c.ID, c.Delta, c.Base, c.New, c.Status)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	fmt.Fprintln(w)
	flat := len(res.Changes) - len(res.Regressions()) - len(res.Improvements())
	fmt.Fprintf(w, "%d regressed, %d improved, %d unchanged\n", len(res.Regressions()), len(res.Improvements()), flat)
	if len(res.Missing) > 0 {
		fmt.Fprintf(w, "missing from new run: %s\n", strings.Join(res.Missing, ", "))
	}
	if len(res.Added) > 0 {
		fmt.Fprintf(w, "new in this run: %s\n", strings.Join(res.Added, ", "))
	}
	return nil
}
