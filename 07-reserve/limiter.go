package main

import (
	"sync"
	"time"
)

const (
	// 1時間に受け付ける申し込みの件数.
	maxPerSession = 3
	maxPerIP      = 20
)

// counter counts accepted reservations within one hour of the first one.
type counter struct {
	count int
	until time.Time
}

func (c *counter) full(limit int, now time.Time) bool {
	return now.Before(c.until) && c.count >= limit
}

func (c *counter) add(now time.Time) {
	if !now.Before(c.until) {
		c.count = 0
		c.until = now.Add(time.Hour)
	}
	c.count++
}

type limiter struct {
	mu       sync.Mutex
	sessions map[string]*counter
	ips      map[string]*counter
}

func newLimiter() *limiter {
	return &limiter{mu: sync.Mutex{}, sessions: map[string]*counter{}, ips: map[string]*counter{}}
}

// add registers a session ID issued by this server.
func (l *limiter) add(session string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sessions[session] = new(counter)
}

// known reports whether this server issued the session ID.
func (l *limiter) known(session string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.sessions[session] != nil
}

// allow counts a reservation unless its session or IP address has reached the limit.
func (l *limiter) allow(session, ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	bySession, byIP := l.sessions[session], l.ips[ip]
	if bySession == nil {
		return false
	}
	if byIP == nil {
		byIP = new(counter)
		l.ips[ip] = byIP
	}
	if bySession.full(maxPerSession, now) || byIP.full(maxPerIP, now) {
		return false
	}
	bySession.add(now)
	byIP.add(now)
	return true
}
