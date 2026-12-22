package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"testing/synctest"
	"time"
)

func TestMenuWindow(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		files := http.Dir("../public")
		mux := routes(http.FileServer(files))
		read := func(path string) string {
			t.Helper()
			b, err := os.ReadFile("../public/" + path)
			if err != nil {
				t.Fatal(err)
			}
			return string(b)
		}
		menu, rice := read("menu.html"), read("rice.png")
		check := func(path string, want int, body string) {
			t.Helper()
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
			if w.Code != want || w.Body.String() != body {
				t.Fatalf("GET %s: got %d (%d bytes), want %d (%d bytes)", path, w.Code, w.Body.Len(), want, len(body))
			}
		}
		check("/menu.html", 200, menu)
		check("/rice.png", 200, rice)
		check("/menu.html", 200, menu)
		time.Sleep(9 * time.Second)
		check("/menu.html", 429, "Too Many Requests\n")
		check("/rice.png", 200, rice)
		time.Sleep(time.Second)
		check("/menu.html", 200, menu)
	})
}
