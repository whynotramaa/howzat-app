package web

import (
	"net"
	"net/http"
	"sync"
	"time"
)

type limiter struct {
	perMinute int
	now       func() time.Time
	mu        sync.Mutex
	window    int64
	hits      map[string]int
}

func newLimiter(perMinute int, now func() time.Time) *limiter {
	return &limiter{perMinute: perMinute, now: now, hits: map[string]int{}}
}

func (l *limiter) allow(who string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if w := l.now().Unix() / 60; w != l.window {
		l.window = w
		clear(l.hits)
	}
	l.hits[who]++
	return l.hits[who] <= l.perMinute
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
