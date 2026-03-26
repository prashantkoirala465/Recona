package worker

import (
	"sync/atomic"
	"testing"
)

func TestPoolExecutesAllJobs(t *testing.T) {
	var count atomic.Int64

	jobs := make([]func(), 100)
	for i := range jobs {
		jobs[i] = func() {
			count.Add(1)
		}
	}

	Run(10, jobs)

	if count.Load() != 100 {
		t.Errorf("expected 100 jobs executed, got %d", count.Load())
	}
}

func TestPoolWithZeroJobs(t *testing.T) {
	Run(10, nil) // should not panic
}

func TestPoolWithOneWorker(t *testing.T) {
	var count atomic.Int64

	jobs := make([]func(), 5)
	for i := range jobs {
		jobs[i] = func() {
			count.Add(1)
		}
	}

	Run(1, jobs)

	if count.Load() != 5 {
		t.Errorf("expected 5 jobs executed, got %d", count.Load())
	}
}

func TestRunWithResults(t *testing.T) {
	jobs := []func() string{
		func() string { return "a" },
		func() string { return "b" },
		func() string { return "c" },
	}

	results := RunWithResults(3, jobs)

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}

	seen := map[string]bool{}
	for _, r := range results {
		seen[r] = true
	}
	for _, expected := range []string{"a", "b", "c"} {
		if !seen[expected] {
			t.Errorf("missing expected result %q", expected)
		}
	}
}
