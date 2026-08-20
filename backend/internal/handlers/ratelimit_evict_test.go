package handlers

import (
	"testing"
	"time"
)

// These tests drive the rate limiter with a fake clock and inspect bucket
// count directly, because a returning IP would reset its own window anyway and
// would not prove anything about the leak. Bucket-count assertions are the
// observable signal for the eviction behaviour.

func TestRateLimiterEvictsStaleBuckets(t *testing.T) {
	var now time.Time
	clock := func() time.Time { return now }

	rl := newRateLimiter(2, 60, clock)

	if !rl.allow("10.0.0.1") {
		t.Fatal("first request within window must be allowed")
	}
	if !rl.allow("10.0.0.1") {
		t.Fatal("second request within window must be allowed")
	}
	if rl.allow("10.0.0.1") {
		t.Fatal("third request within window must be rejected")
	}
	if got := rl.bucketCount(); got != 1 {
		t.Fatalf("expected 1 live bucket, got %d", got)
	}

	// Advance past the window. A request from a different IP triggers the sweep:
	// the stale 10.0.0.1 bucket must be dropped, not retained.
	now = now.Add(61 * time.Second)
	if !rl.allow("10.0.0.2") {
		t.Fatal("new client must be allowed after the window")
	}
	if got := rl.bucketCount(); got != 1 {
		t.Errorf("stale bucket was not evicted: expected 1 live bucket, got %d", got)
	}
}

func TestRateLimiterSweepRunsAtMostOncePerWindow(t *testing.T) {
	var now time.Time
	clock := func() time.Time { return now }

	rl := newRateLimiter(5, 60, clock)

	for i := 0; i < 5; i++ {
		if !rl.allow("10.0.0.1") {
			t.Fatal("request within quota must be allowed")
		}
	}

	// Small clock skips (<< window) must not sweep yet — the map should keep
	// both the live bucket and any previous stale ones until the window passes.
	now = now.Add(10 * time.Second)
	rl.allow("10.0.0.2")
	if got := rl.bucketCount(); got != 2 {
		t.Errorf("expected 2 buckets before window expiry, got %d", got)
	}

	now = now.Add(120 * time.Second)
	rl.allow("10.0.0.3")
	if got := rl.bucketCount(); got != 1 {
		t.Errorf("expected only the freshest bucket after sweep, got %d", got)
	}
}

func TestRateLimiterRecoversAfterSweep(t *testing.T) {
	var now time.Time
	clock := func() time.Time { return now }

	rl := newRateLimiter(1, 60, clock)

	if !rl.allow("10.0.0.9") {
		t.Fatal("first request must be allowed")
	}
	if rl.allow("10.0.0.9") {
		t.Fatal("second request within window must be rejected")
	}

	now = now.Add(61 * time.Second)
	if !rl.allow("10.0.0.9") {
		t.Error("IP must recover its full quota after the window (eviction resets it)")
	}
}
