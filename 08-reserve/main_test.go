package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReserve(t *testing.T) {
	t.Parallel()
	forms := map[string]int{
		"time=19%3A00&guests=2": 200,
		"time=18:00&guests=4":   200,
		"time=19:00&guests=5":   400,
		"time=18:00&guests=0":   400,
		"time=19:00&guests=x":   400,
		"time=21:00&guests=1":   400,
		"time=19:00":            400,
	}
	mux := routes(http.NotFoundHandler())
	for form, want := range forms {
		r := httptest.NewRequest(http.MethodPost, "/reserve", strings.NewReader(form))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Errorf("%s: %d", form, w.Code)
		}
	}
}
