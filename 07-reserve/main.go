package main

import (
	"crypto/rand"
	"fmt"
	"html/template"
	"net"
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
	limit := newLimiter()
	// 予約の申し込みを受け付ける
	mux.Handle("POST /reserve", reserve(limit))
	// ページを開いたブラウザにセッションIDを発行する
	mux.Handle("GET /", startSession(limit, files))
	return mux
}

func startSession(limit *limiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limit.known(sessionID(r)) {
			// 第三者による推測が困難なランダムな文字列を作る
			id := rand.Text()
			limit.add(id)
			// Cookieとしてブラウザに保存するように指示する
			//nolint:gosec // 自分のPCの中だけで動かしてHTTPで通信するため、Secure属性は付けない
			http.SetCookie(w, &http.Cookie{
				Name: "session", Value: id, Path: "/",
				HttpOnly: true, SameSite: http.SameSiteLaxMode,
			})
		}
		next.ServeHTTP(w, r)
	})
}

func sessionID(r *http.Request) string {
	cookie, err := r.Cookie("session")
	if err != nil {
		return ""
	}
	return cookie.Value
}

func reserve(limit *limiter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
		session := sessionID(r)
		if !limit.known(session) {
			http.Error(w, "予約フォームを開き直してください", http.StatusBadRequest)
			return
		}
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			http.Error(w, "送信元のIPアドレスを取得できませんでした", http.StatusInternalServerError)
			return
		}
		// どちらかの上限を超えたら429を返す
		if !limit.allow(session, ip) {
			http.Error(w, "申し込みの回数が上限に達しました", http.StatusTooManyRequests)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		page := template.Must(template.New("accepted").Parse(
			"8月29日 {{.Hour}}:00から{{.Guests}}名での申し込みを受け付けました（サンプル）",
		))
		if err = page.Execute(w, map[string]int{"Hour": hour, "Guests": n}); err != nil {
			http.Error(w, "受付結果を表示できませんでした", http.StatusInternalServerError)
		}
	})
}
