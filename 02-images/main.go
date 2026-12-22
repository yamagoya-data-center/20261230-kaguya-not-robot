package main

import (
	"fmt"
	"net/http"
	"os"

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
	mux.Handle("GET /", files)
	return mux
}
