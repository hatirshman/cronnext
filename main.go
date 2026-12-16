package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// stampLayout is the output format for a planned run.
const stampLayout = "2006-01-02 15:04 MST"

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "cronnext: %v\n", err)
		os.Exit(1)
	}
}

// run parses flags, gathers expressions, and prints their next runs.
func run(args []string, in io.Reader, out io.Writer) error {
	fs := flag.NewFlagSet("cronnext", flag.ContinueOnError)
	fs.SetOutput(out)
	count := fs.Int("count", 5, "runs to print per expression")
	from := fs.String("from", "", "reference time in RFC3339 (default now)")
	fs.Usage = func() {
		fmt.Fprintln(out, `usage: cronnext [flags] "<cron expression>"`)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	start := time.Now()
	if *from != "" {
		parsed, err := time.Parse(time.RFC3339, *from)
		if err != nil {
			return fmt.Errorf("parse --from: %w", err)
		}
		start = parsed
	}
	expressions := fs.Args()
	if len(expressions) == 0 {
		scanned, err := readExpressions(in)
		if err != nil {
			return err
		}
		expressions = scanned
	}
	if len(expressions) == 0 {
		return fmt.Errorf("no cron expression given")
	}
	for _, expr := range expressions {
		if len(expressions) > 1 {
			fmt.Fprintf(out, "# %s\n", expr)
		}
		if err := printRuns(out, expr, start, *count); err != nil {
			return err
		}
	}
	return nil
}

// readExpressions collects one expression per stdin line, skipping blanks and
// lines that start with a hash.
func readExpressions(in io.Reader) ([]string, error) {
	var expressions []string
	scanner := bufio.NewScanner(in)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		expressions = append(expressions, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read expressions: %w", err)
	}
	return expressions, nil
}

// printRuns writes the next count firing times for one expression.
func printRuns(out io.Writer, expr string, start time.Time, count int) error {
	schedule, err := ParseSchedule(expr)
	if err != nil {
		return fmt.Errorf("%q: %w", expr, err)
	}
	runs, err := schedule.NextN(start, count)
	if err != nil {
		return fmt.Errorf("%q: %w", expr, err)
	}
	for _, slot := range runs {
		fmt.Fprintln(out, slot.Format(stampLayout))
	}
	return nil
}
