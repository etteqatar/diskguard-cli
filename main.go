package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

const (
	exitOK       = 0
	exitWarn     = 1
	exitCritical = 2
	exitError    = 3
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run parses the flags, reads the usage and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("diskguard", flag.ContinueOnError)
	fs.SetOutput(stderr)
	max := fs.Float64("max", 85, "usage percentage that fails the command")
	warn := fs.Float64("warn", 75, "usage percentage that reports a warning")
	asJSON := fs.Bool("json", false, "print the report as JSON")
	if err := fs.Parse(args); err != nil {
		return exitError
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: diskguard [--max 85] [--warn 75] [--json] <path>")
		return exitError
	}
	thresholds := Thresholds{Warn: *warn, Max: *max}
	if err := thresholds.Validate(); err != nil {
		fmt.Fprintf(stderr, "diskguard: %v\n", err)
		return exitError
	}
	usage, err := ReadUsage(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "diskguard: %v\n", err)
		return exitError
	}
	report := NewReport(usage, thresholds)
	if *asJSON {
		payload := struct {
			Report
			TotalBytes uint64 `json:"total_bytes"`
			FreeBytes  uint64 `json:"free_bytes"`
		}{Report: report, TotalBytes: usage.TotalBytes, FreeBytes: usage.FreeBytes}
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		if err := encoder.Encode(payload); err != nil {
			fmt.Fprintf(stderr, "diskguard: %v\n", err)
			return exitError
		}
	} else {
		fmt.Fprintln(stdout, report.Describe())
		fmt.Fprintf(stdout, "  total %s, free %s\n", HumanBytes(usage.TotalBytes), HumanBytes(usage.FreeBytes))
	}
	return ExitCode(report.State)
}
