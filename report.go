package main

import "fmt"

// Thresholds holds the warn and max percentages.
type Thresholds struct {
	Warn float64
	Max  float64
}

// Validate makes sure the thresholds can be used.
func (t Thresholds) Validate() error {
	if t.Max <= 0 || t.Max > 100 {
		return fmt.Errorf("max must be in (0,100], got %g", t.Max)
	}
	if t.Warn < 0 || t.Warn > t.Max {
		return fmt.Errorf("warn must be in [0,%g], got %g", t.Max, t.Warn)
	}
	return nil
}

// Report is the outcome for one path.
type Report struct {
	Path        string  `json:"path"`
	UsedPercent float64 `json:"used_percent"`
	State       string  `json:"state"`
}

// Classify maps a usage percentage onto ok, warn or critical.
func Classify(usedPercent float64, t Thresholds) string {
	switch {
	case usedPercent >= t.Max:
		return "critical"
	case usedPercent >= t.Warn:
		return "warn"
	default:
		return "ok"
	}
}

// ExitCode maps a state onto the process exit code.
func ExitCode(state string) int {
	switch state {
	case "critical":
		return exitCritical
	case "warn":
		return exitWarn
	default:
		return exitOK
	}
}

// NewReport builds a report from a usage reading.
func NewReport(usage Usage, t Thresholds) Report {
	return Report{Path: usage.Path, UsedPercent: usage.UsedPercent, State: Classify(usage.UsedPercent, t)}
}

// Describe renders a one line summary for humans.
func (r Report) Describe() string {
	return fmt.Sprintf("%s: %.1f%% used (%s)", r.Path, r.UsedPercent, r.State)
}
