package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

// stampLayout is the output format for a planned run.
const stampLayout = "2006-01-02 15:04 MST"

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "cronnext: %v\n", err)
		os.Exit(1)
	}
}

// run parses flags and prints the next runs of every expression given.
func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("cronnext", flag.ContinueOnError)
	fs.SetOutput(out)
	count := fs.Int("count", 5, "runs to print per expression")
	fs.Usage = func() {
		fmt.Fprintln(out, `usage: cronnext [flags] "<cron expression>"`)
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	expressions := fs.Args()
	if len(expressions) == 0 {
		return fmt.Errorf("no cron expression given")
	}
	for _, expr := range expressions {
		if err := printRuns(out, expr, time.Now(), *count); err != nil {
			return err
		}
	}
	return nil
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
