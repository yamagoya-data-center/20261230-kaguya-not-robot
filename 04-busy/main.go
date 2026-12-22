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
	mux.Handle("GET /menu.html", limitConcurrent(delayed(files)))
	mux.Handle("GET /", files)
	return mux
}

func delayed(next http.Handler) http.Handler {
	const delay = 250 * time.Millisecond
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		next.ServeHTTP(w, r)
	})
}

func limitConcurrent(next http.Handler) http.Handler {
	var limit limiter
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// すでに2件処理中なら503を返す
		if !limit.start() {
			http.Error(w, "Service Unavailable", http.StatusServiceUnavailable)
			return
		}
		// 終わったら処理中の件数を1つ減らす
		defer limit.finish()
		next.ServeHTTP(w, r)
	})
}

type limiter struct {
	mu     sync.Mutex
	active int
}

func (l *limiter) start() bool {
	const maxActive = 2
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.active >= maxActive {
		return false
	}
	l.active++
	return true
}

func (l *limiter) finish() {
	l.mu.Lock()
	l.active--
	l.mu.Unlock()
}
