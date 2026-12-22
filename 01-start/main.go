package main

import (
	"fmt"
	"net/http"
	"os"

	"github.com/yamagoya-data-center/20261230-kaguya-not-robot/server"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /menu.html", menu)
	if err := server.Run(mux); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func menu(w http.ResponseWriter, _ *http.Request) {
	// メニューのHTMLを返す
	fmt.Fprint(w, "<h1>石焼ビビンバ</h1>並盛 800円")
}
