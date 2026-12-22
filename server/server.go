// Package server adds a local listener and access logs to the examples.
package server

import (
	"context"
	"log" //nolint:depguard // アクセスログを1リクエスト1行で出すため、標準のlogを使う
	"net"
	"net/http"
	"time"
)

type statusRecorder struct {
	http.ResponseWriter

	status int
}

func (w *statusRecorder) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		//nolint:gosec // パスに含まれる改行はEscapedPathでエスケープされる
		log.Printf("%s %s %d %dms", r.Method, r.URL.EscapedPath(), rec.status, time.Since(start).Milliseconds())
	})
}

// Each reload should reach the exercise, even when the browser has a cached copy.
// Automatic favicon requests are answered here so they stay out of the access log.
func uncached(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.URL.Path == "/favicon.ico" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Run serves the exercise on localhost until the server stops.
func Run(handler http.Handler) error {
	var config net.ListenConfig
	listener, err := config.Listen(context.Background(), "tcp", "127.0.0.1:3000")
	if err != nil {
		return err
	}
	log.Printf("listening on http://%s", listener.Addr())
	const timeout = 10 * time.Second
	srv := http.Server{
		Handler:           uncached(accessLog(handler)),
		ReadTimeout:       timeout,
		ReadHeaderTimeout: timeout,
		WriteTimeout:      timeout,
	}
	return srv.Serve(listener)
}
