package ratelimit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"rune/internal/audit"
)

const (
	DefaultMaxAttempts = 5
	DefaultWindow      = 15 * time.Minute
	DefaultLockout     = 15 * time.Minute
)

type entry struct {
	failures []time.Time
	lockedAt time.Time
}

// Limiter tracks failed attempts per key using a sliding window.
// After max failures within the window the key is locked out for lockout duration.
type Limiter struct {
	mu      sync.Mutex
	entries map[string]*entry
	max     int
	window  time.Duration
	lockout time.Duration
	audit   *audit.Logger
}

func New(max int, window, lockout time.Duration, al *audit.Logger) *Limiter {
	return &Limiter{
		entries: make(map[string]*entry),
		max:     max,
		window:  window,
		lockout: lockout,
		audit:   al,
	}
}

// Allow returns (true, 0) if the key may proceed, or (false, retryAfter) if locked out.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	e, ok := l.entries[key]
	if !ok {
		return true, 0
	}

	now := time.Now()

	if !e.lockedAt.IsZero() {
		retryAt := e.lockedAt.Add(l.lockout)
		if now.Before(retryAt) {
			return false, retryAt.Sub(now)
		}
		delete(l.entries, key)
		return true, 0
	}

	// Prune failures outside the window.
	cutoff := now.Add(-l.window)
	fresh := make([]time.Time, 0, len(e.failures))
	for _, t := range e.failures {
		if t.After(cutoff) {
			fresh = append(fresh, t)
		}
	}
	e.failures = fresh

	if len(e.failures) >= l.max {
		e.lockedAt = now
		return false, l.lockout
	}

	return true, 0
}

// RecordFailure appends a failure timestamp for key and locks the key when threshold is crossed.
func (l *Limiter) RecordFailure(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	e, ok := l.entries[key]
	if !ok {
		e = &entry{}
		l.entries[key] = e
	}

	now := time.Now()
	cutoff := now.Add(-l.window)
	fresh := make([]time.Time, 0, len(e.failures))
	for _, t := range e.failures {
		if t.After(cutoff) {
			fresh = append(fresh, t)
		}
	}
	e.failures = append(fresh, now)

	if len(e.failures) >= l.max && e.lockedAt.IsZero() {
		e.lockedAt = now
	}
}

// Reset clears the failure history for key (call on successful auth).
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

// StartCleanup removes stale entries in a background goroutine to bound memory.
func (l *Limiter) StartCleanup(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			l.mu.Lock()
			for k, e := range l.entries {
				lockoutDone := !e.lockedAt.IsZero() && e.lockedAt.Add(l.lockout).Before(now)
				windowDone := e.lockedAt.IsZero() && (len(e.failures) == 0 || e.failures[len(e.failures)-1].Add(l.window).Before(now))
				if lockoutDone || windowDone {
					delete(l.entries, k)
				}
			}
			l.mu.Unlock()
		}
	}
}

func extractIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		return remoteAddr
	}
	return host
}

func formatDuration(d time.Duration) string {
	d = d.Round(time.Second)
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	if m > 0 {
		return fmt.Sprintf("%dm %ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

// responseRecorder captures the status code written by a handler.
type responseRecorder struct {
	http.ResponseWriter
	status int
}

func (r *responseRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (l *Limiter) logBlocked(r *http.Request, eventType, actor, resource, reason string) {
	if l.audit == nil {
		return
	}
	l.audit.Log(audit.Event{
		ID:        fmt.Sprintf("%020d", time.Now().UnixNano()),
		Timestamp: time.Now().Format(time.RFC3339),
		Type:      eventType,
		Actor:     actor,
		ActorID:   "rate-limiter",
		Resource:  resource,
		Status:    audit.StatusFailure,
		Message:   "rate limit exceeded (" + reason + ")",
		IP:        r.RemoteAddr,
	})
}

// LoginMiddleware wraps the login handler with IP- and username-based rate limiting.
func LoginMiddleware(l *Limiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := extractIP(r.RemoteAddr)
		ipKey := "ip:" + ip

		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))

		var creds struct {
			Username string `json:"username"`
		}
		json.Unmarshal(body, &creds)
		usernameKey := "username:" + creds.Username

		if allowed, retryAfter := l.Allow(ipKey); !allowed {
			l.logBlocked(r, audit.TypeLoginBlocked, creds.Username, creds.Username, "ip")
			w.Header().Set("Retry-After", fmt.Sprintf("%d", int(retryAfter.Seconds())))
			http.Error(w, fmt.Sprintf("[RATE LIMITED]: Too many failed attempts. Try again in %s.", formatDuration(retryAfter)), http.StatusTooManyRequests)
			return
		}

		if creds.Username != "" {
			if allowed, retryAfter := l.Allow(usernameKey); !allowed {
				l.logBlocked(r, audit.TypeLoginBlocked, creds.Username, creds.Username, "username")
				w.Header().Set("Retry-After", fmt.Sprintf("%d", int(retryAfter.Seconds())))
				http.Error(w, fmt.Sprintf("[RATE LIMITED]: Too many failed attempts. Try again in %s.", formatDuration(retryAfter)), http.StatusTooManyRequests)
				return
			}
		}

		rr := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rr, r)

		switch rr.status {
		case http.StatusUnauthorized:
			l.RecordFailure(ipKey)
			if creds.Username != "" {
				l.RecordFailure(usernameKey)
			}
		case http.StatusOK:
			l.Reset(ipKey)
			if creds.Username != "" {
				l.Reset(usernameKey)
			}
		}
	}
}

// UnsealMiddleware wraps the unseal handler with IP-based rate limiting.
func UnsealMiddleware(l *Limiter, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ip := extractIP(r.RemoteAddr)
		ipKey := "ip:" + ip

		if allowed, retryAfter := l.Allow(ipKey); !allowed {
			l.logBlocked(r, audit.TypeUnsealBlocked, "", "vault", "ip")
			w.Header().Set("Retry-After", fmt.Sprintf("%d", int(retryAfter.Seconds())))
			http.Error(w, fmt.Sprintf("[RATE LIMITED]: Too many failed attempts. Try again in %s.", formatDuration(retryAfter)), http.StatusTooManyRequests)
			return
		}

		rr := &responseRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rr, r)

		switch rr.status {
		case http.StatusUnauthorized:
			l.RecordFailure(ipKey)
		case http.StatusOK:
			l.Reset(ipKey)
		}
	}
}
