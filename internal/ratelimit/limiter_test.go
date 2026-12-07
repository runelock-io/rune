package ratelimit

import (
	"testing"
	"time"
)

func TestAllowUnderLimit(t *testing.T) {
	l := New(5, time.Minute, time.Minute, nil)
	for i := 0; i < 4; i++ {
		l.RecordFailure("key")
		allowed, _ := l.Allow("key")
		if !allowed {
			t.Fatalf("expected allowed after %d failures, got blocked", i+1)
		}
	}
}

func TestBlockAtLimit(t *testing.T) {
	l := New(5, time.Minute, time.Minute, nil)
	for i := 0; i < 5; i++ {
		l.RecordFailure("key")
	}
	allowed, retryAfter := l.Allow("key")
	if allowed {
		t.Fatal("expected blocked after 5 failures")
	}
	if retryAfter <= 0 {
		t.Fatal("expected positive retryAfter")
	}
}

func TestResetOnSuccess(t *testing.T) {
	l := New(5, time.Minute, time.Minute, nil)
	for i := 0; i < 5; i++ {
		l.RecordFailure("key")
	}
	l.Reset("key")
	allowed, _ := l.Allow("key")
	if !allowed {
		t.Fatal("expected allowed after reset")
	}
}

func TestWindowExpiry(t *testing.T) {
	l := New(5, 80*time.Millisecond, 80*time.Millisecond, nil)
	for i := 0; i < 5; i++ {
		l.RecordFailure("key")
	}
	// Block confirmed before sleep.
	if allowed, _ := l.Allow("key"); allowed {
		t.Fatal("expected blocked before expiry")
	}
	time.Sleep(120 * time.Millisecond)
	allowed, _ := l.Allow("key")
	if !allowed {
		t.Fatal("expected allowed after window and lockout expiry")
	}
}

func TestKeyIsolation(t *testing.T) {
	l := New(5, time.Minute, time.Minute, nil)
	for i := 0; i < 5; i++ {
		l.RecordFailure("alice")
	}
	// alice is locked, bob should still be allowed
	if allowed, _ := l.Allow("alice"); allowed {
		t.Fatal("expected alice to be blocked")
	}
	if allowed, _ := l.Allow("bob"); !allowed {
		t.Fatal("expected bob to be allowed")
	}
}

func TestResetDoesNotAffectOtherKeys(t *testing.T) {
	l := New(5, time.Minute, time.Minute, nil)
	for i := 0; i < 5; i++ {
		l.RecordFailure("alice")
		l.RecordFailure("bob")
	}
	l.Reset("alice")
	if allowed, _ := l.Allow("alice"); !allowed {
		t.Fatal("expected alice allowed after reset")
	}
	if allowed, _ := l.Allow("bob"); allowed {
		t.Fatal("expected bob still blocked")
	}
}

func TestFormatDuration(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{30 * time.Second, "30s"},
		{90 * time.Second, "1m 30s"},
		{65 * time.Minute, "1h 5m"},
	}
	for _, c := range cases {
		got := formatDuration(c.d)
		if got != c.want {
			t.Errorf("formatDuration(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}
