package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		name    string
		percent float64
		want    string
	}{
		{"low usage", 40, "ok"},
		{"just under warn", 74.9, "ok"},
		{"exactly warn", 75, "warn"},
		{"between warn and max", 80, "warn"},
		{"exactly max", 85, "critical"},
		{"above max", 97.5, "critical"},
	}
	thresholds := Thresholds{Warn: 75, Max: 85}
	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := Classify(tc.percent, thresholds); got != tc.want {
				t.Fatalf("Classify(%g) = %q, want %q", tc.percent, got, tc.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name       string
		thresholds Thresholds
		wantErr    bool
	}{
		{"defaults", Thresholds{Warn: 75, Max: 85}, false},
		{"max above one hundred", Thresholds{Warn: 75, Max: 120}, true},
		{"zero max", Thresholds{Warn: 0, Max: 0}, true},
		{"negative warn", Thresholds{Warn: -1, Max: 85}, true},
		{"warn above max", Thresholds{Warn: 90, Max: 85}, true},
	}
	for _, tc := range tests {
		err := tc.thresholds.Validate()
		if tc.wantErr && err == nil {
			t.Fatalf("%s: expected an error", tc.name)
		}
		if !tc.wantErr && err != nil {
			t.Fatalf("%s: unexpected error %v", tc.name, err)
		}
	}
}

func TestExitCode(t *testing.T) {
	cases := map[string]int{
		"ok":       exitOK,
		"warn":     exitWarn,
		"critical": exitCritical,
	}
	for state, want := range cases {
		if got := ExitCode(state); got != want {
			t.Errorf("ExitCode(%q) = %d, want %d", state, got, want)
		}
	}
}

func TestNewReport(t *testing.T) {
	report := NewReport(Usage{Path: "/data", UsedPercent: 91.2}, Thresholds{Warn: 75, Max: 85})
	if report.State != "critical" {
		t.Fatalf("state = %q, want critical", report.State)
	}
	if report.Path != "/data" {
		t.Fatalf("path = %q, want /data", report.Path)
	}
	if !strings.Contains(report.Describe(), "critical") {
		t.Fatalf("describe output missing state: %q", report.Describe())
	}
}

func TestRunRejectsBadInput(t *testing.T) {
	cases := [][]string{
		{},
		{"--max", "120", "."},
		{"--warn", "90", "--max", "85", "."},
		{"/no/such/diskguard/path"},
	}
	for _, args := range cases {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != exitError {
			t.Fatalf("run(%v) = %d, want %d", args, code, exitError)
		}
	}
}
