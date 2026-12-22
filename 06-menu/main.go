package main

import (
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/yamagoya-data-center/20261230-kaguya-not-robot/server"
)

func main() {
	files := http.FileServer(http.Dir("public"))
	mux := routes(files)
	if err := server.Run(mux); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func routes(files http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	// メニューのHTMLへのリクエストだけを数える
	mux.Handle("GET /menu.html", rateLimit(files))
	// 画像などは回数を制限しない
	mux.Handle("GET /", files)
	return mux
}

func rateLimit(next http.Handler) http.Handler {
	var limit limiter
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limit.allow() {
			http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}

type limiter struct {
	mu    sync.Mutex
	count int
	until time.Time
}

func (l *limiter) allow() bool {
	const window = 10 * time.Second
	const maxRequests = 2
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if !now.Before(l.until) {
		l.count = 0
		l.until = now.Add(window)
	}
	l.count++
	return l.count <= maxRequests
}
