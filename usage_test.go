package main

import (
	"strings"
	"testing"
)

func TestReadUsageCurrentDir(t *testing.T) {
	usage, err := ReadUsage(".")
	if err != nil {
		t.Fatalf("ReadUsage: %v", err)
	}
	if usage.TotalBytes == 0 {
		t.Fatal("expected a non zero total size")
	}
	if usage.UsedPercent < 0 || usage.UsedPercent > 100 {
		t.Fatalf("used percent out of range: %f", usage.UsedPercent)
	}
	if usage.FreeBytes > usage.TotalBytes {
		t.Fatalf("free %d larger than total %d", usage.FreeBytes, usage.TotalBytes)
	}
}

func TestReadUsageEmptyPath(t *testing.T) {
	_, err := ReadUsage("")
	if err == nil {
		t.Fatal("expected an error for an empty path")
	}
	if !strings.Contains(err.Error(), "empty") {
		t.Fatalf("unexpected error text: %v", err)
	}
}

func TestReadUsageMissingPath(t *testing.T) {
	if _, err := ReadUsage("/no/such/diskguard/path"); err == nil {
		t.Fatal("expected an error for a missing path")
	}
}

func TestHumanBytes(t *testing.T) {
	cases := map[uint64]string{
		0:    "0 B",
		512:  "512 B",
		2048: "2.0 KiB",
	}
	for input, want := range cases {
		if got := HumanBytes(input); got != want {
			t.Errorf("HumanBytes(%d) = %q, want %q", input, got, want)
		}
	}
}
