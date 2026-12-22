package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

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
	// 予約の申し込みを受け付ける
	mux.HandleFunc("POST /reserve", reserve)
	mux.Handle("GET /", files)
	return mux
}

func reserve(w http.ResponseWriter, r *http.Request) {
	slot := r.PostFormValue("time")
	guests := r.PostFormValue("guests")
	var hour int
	switch slot {
	case "18:00":
		hour = 18
	case "19:00":
		hour = 19
	default:
		http.Error(w, "時間は18:00か19:00を選んでください", http.StatusBadRequest)
		return
	}
	n, err := strconv.Atoi(guests)
	// 人数が1〜4の整数でなければ400を返す
	if err != nil || n < 1 || n > 4 {
		http.Error(w, "人数は1〜4名で入力してください", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "8月29日 %d:00から%d名での申し込みを受け付けました（実習用）", hour, n)
}
