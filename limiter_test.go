package throttle

import (
	"testing"
	"time"
)

func TestKeysAreIndependent(t *testing.T) {
	now := time.Now()
	l := NewLimiter(1, 1)

	l.Allow("ravi", now, 1) // uses Ravi's only token

	if ok, _, _ := l.Allow("ravi", now, 1); ok {
		t.Fatal("ravi should be rejected")
	}
	if ok, _, _ := l.Allow("priya", now, 1); !ok {
		t.Fatal("priya should be allowed")
	}
}

func TestCleanupRemovesIdleBuckets(t *testing.T) {
	start := time.Now()
	l := NewLimiter(5, 1)

	l.Allow("ravi", start, 1)
	l.Allow("priya", start.Add(9*time.Minute), 1)

	l.Cleanup(start.Add(11*time.Minute), 10*time.Minute)

	if _, ok := l.buckets["ravi"]; ok {
		t.Fatal("ravi should be removed")
	}
	if _, ok := l.buckets["priya"]; !ok {
		t.Fatal("priya should still be there")
	}
}
