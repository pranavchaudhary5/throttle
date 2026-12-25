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
