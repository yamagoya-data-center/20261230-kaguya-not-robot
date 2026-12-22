// Package server adds a local listener and access logs to the examples.
package server

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

type response struct {
	http.ResponseWriter

	status int
}

func (w *response) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *response) Write(data []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(data)
}

func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		fmt.Fprintln(os.Stdout, "<--", r.Method, r.URL.Path)
		out := &response{ResponseWriter: w, status: 0}
		next.ServeHTTP(out, r)
		if out.status == 0 {
			out.status = http.StatusOK
		}
		fmt.Fprintf(
			os.Stdout,
			"--> %s %s %d %dms\n",
			r.Method,
			r.URL.Path,
			out.status,
			time.Since(start).Milliseconds(),
		)
	})
}

// Each reload should reach the exercise, even when the browser has a cached copy.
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
	fmt.Fprintln(os.Stdout, "http://"+listener.Addr().String())
	const timeout = 10 * time.Second
	srv := http.Server{
		Handler:           accessLog(uncached(handler)),
		ReadTimeout:       timeout,
		ReadHeaderTimeout: timeout,
		WriteTimeout:      timeout,
	}
	return srv.Serve(listener)
}
