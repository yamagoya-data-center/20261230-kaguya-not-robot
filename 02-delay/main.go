package main

import (
	"fmt"
	"net/http"
	"os"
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
	// ご飯の画像は3秒待ってから返す
	mux.Handle("GET /rice.png", delayed(files))
	// ほかのファイルは待たずに返す
	mux.Handle("GET /", files)
	return mux
}

func delayed(next http.Handler) http.Handler {
	const delay = 3 * time.Second
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(delay)
		next.ServeHTTP(w, r)
	})
}
