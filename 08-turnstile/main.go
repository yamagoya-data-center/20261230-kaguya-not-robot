package main

import (
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yamagoya-data-center/20261230-kaguya-not-robot/server"
)

type shop struct {
	client    *http.Client
	verifyURL string
}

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
	const timeout = 5 * time.Second
	store := shop{
		client:    &http.Client{Timeout: timeout},
		verifyURL: "https://challenges.cloudflare.com/turnstile/v0/siteverify",
	}
	mux.HandleFunc("POST /reserve", store.reserve)
	mux.Handle("GET /", files)
	return mux
}

func (s shop) reserve(w http.ResponseWriter, r *http.Request) {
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
	token := r.PostFormValue("cf-turnstile-response")
	if token == "" {
		http.Error(w, "Turnstileの確認が完了していません", http.StatusBadRequest)
		return
	}
	ok, err := s.verify(r.Context(), token)
	// 検証結果を取得できなかった
	if err != nil {
		http.Error(w, "検証結果を取得できませんでした", http.StatusServiceUnavailable)
		return
	}
	// トークンが無効だった
	if !ok {
		http.Error(w, "もう一度確認してください", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	page := template.Must(template.New("accepted").Parse(
		"8月29日 {{.Hour}}:00から{{.Guests}}名での申し込みを受け付けました（サンプル）",
	))
	if err = page.Execute(w, map[string]int{"Hour": hour, "Guests": n}); err != nil {
		http.Error(w, "受付結果を表示できませんでした", http.StatusInternalServerError)
	}
}

func (s shop) verify(ctx context.Context, token string) (bool, error) {
	const secret = "1x0000000000000000000000000000000AA"
	form := url.Values{}
	form.Set("secret", secret)
	form.Set("response", token)

	req, err := http.NewRequestWithContext(
		ctx, http.MethodPost,
		s.verifyURL,
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return false, fmt.Errorf("create verification request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := s.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("verify token: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return false, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	var result struct {
		Success *bool `json:"success"`
	}
	err = json.NewDecoder(res.Body).Decode(&result)
	if err != nil {
		return false, fmt.Errorf("decode verification result: %w", err)
	}
	if result.Success == nil {
		return false, fmt.Errorf("missing success field")
	}
	return *result.Success, nil
}
