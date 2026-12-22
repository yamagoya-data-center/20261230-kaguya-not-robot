package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestConcurrentRequests(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		files := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
		mux := routes(files)
		request := func() int {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/menu.html", nil))
			return w.Code
		}
		results := make(chan int, 2)
		for range 2 {
			go func() { results <- request() }()
		}
		synctest.Wait()
		if got := request(); got != http.StatusServiceUnavailable {
			t.Fatalf("third request: %d", got)
		}
		time.Sleep(250 * time.Millisecond)
		for range 2 {
			if got := <-results; got != http.StatusOK {
				t.Fatalf("accepted request: %d", got)
			}
		}
		if got := request(); got != http.StatusOK {
			t.Fatalf("after completion: %d", got)
		}
	})
}
