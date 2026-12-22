package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVerification(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		status int
		body   string
		want   int
	}{
		{"accepted", 200, `{"success":true}`, 200},
		{"rejected", 200, `{"success":false}`, 403},
		{"missing success", 200, `{}`, 503},
		{"invalid JSON", 200, "not json", 503},
		{"unavailable", 500, `{"success":true}`, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.PostFormValue("response") != "test" ||
					r.PostFormValue("secret") == "" ||
					len(r.PostForm) != 2 {
					t.Error("expected a POST with only the secret and token")
				}
				w.WriteHeader(tc.status)
				io.WriteString(w, tc.body)
			}))
			defer api.Close()
			store := shop{client: api.Client(), verifyURL: api.URL}
			form := "time=19:00&guests=2&cf-turnstile-response=test"
			r := httptest.NewRequest(http.MethodPost, "/reserve", strings.NewReader(form))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			store.reserve(w, r)
			if w.Code != tc.want {
				t.Errorf("got %d, want %d", w.Code, tc.want)
			}
		})
	}
}

func TestMissingToken(t *testing.T) {
	t.Parallel()
	r := httptest.NewRequest(http.MethodPost, "/reserve", strings.NewReader("time=19:00&guests=2"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	routes(http.NotFoundHandler()).ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("missing token: got %d", w.Code)
	}
}
