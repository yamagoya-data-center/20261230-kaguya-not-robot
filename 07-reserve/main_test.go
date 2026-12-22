package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const homeIP, mobileIP = "192.0.2.1:1234", "198.51.100.1:1234"

// open requests a page and returns the session cookie issued for it, if any.
func open(t *testing.T, mux http.Handler, sent *http.Cookie) *http.Cookie {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/reserve.html", nil)
	if sent != nil {
		r.AddCookie(sent)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	for _, cookie := range w.Result().Cookies() {
		if cookie.Name == "session" {
			return cookie
		}
	}
	return nil
}

func submit(mux http.Handler, form string, session *http.Cookie, addr string) int {
	r := httptest.NewRequest(http.MethodPost, "/reserve", strings.NewReader(form))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.RemoteAddr = addr
	if session != nil {
		r.AddCookie(session)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w.Code
}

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
	session := open(t, mux, nil)
	for form, want := range forms {
		if got := submit(mux, form, session, homeIP); got != want {
			t.Errorf("%s: got %d, want %d", form, got, want)
		}
	}
}

func TestSessionCookie(t *testing.T) {
	t.Parallel()
	const form = "time=19:00&guests=2"
	mux := routes(http.NotFoundHandler())
	first, second := open(t, mux, nil), open(t, mux, nil)
	if first == nil || second == nil || first.Value == second.Value {
		t.Fatal("each new browser should get its own session ID")
	}
	if !first.HttpOnly {
		t.Error("scripts should not be able to read the session ID")
	}
	if again := open(t, mux, first); again != nil {
		t.Error("an issued session ID should be kept")
	}
	forged := &http.Cookie{Name: "session", Value: "forged"}
	if reissued := open(t, mux, forged); reissued == nil {
		t.Error("an unknown session ID should be replaced")
	}
	for name, cookie := range map[string]*http.Cookie{"missing": nil, "forged": forged} {
		if got := submit(mux, form, cookie, homeIP); got != http.StatusBadRequest {
			t.Errorf("%s session: got %d", name, got)
		}
	}
}

func TestSessionLimit(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		const form = "time=19:00&guests=2"
		mux := routes(http.NotFoundHandler())
		session := open(t, mux, nil)
		check := func(form string, session *http.Cookie, addr string, want int) {
			t.Helper()
			if got := submit(mux, form, session, addr); got != want {
				t.Fatalf("got %d, want %d", got, want)
			}
		}
		check(form, session, homeIP, http.StatusOK)
		check("time=19:00&guests=5", session, homeIP, http.StatusBadRequest)
		check(form, session, homeIP, http.StatusOK)
		check(form, session, homeIP, http.StatusOK)
		check(form, session, homeIP, http.StatusTooManyRequests)
		check(form, session, mobileIP, http.StatusTooManyRequests)
		check(form, open(t, mux, nil), homeIP, http.StatusOK)
		time.Sleep(time.Hour - time.Second)
		check(form, session, homeIP, http.StatusTooManyRequests)
		time.Sleep(time.Second)
		check(form, session, homeIP, http.StatusOK)
	})
}

func TestIPLimit(t *testing.T) {
	t.Parallel()
	const form = "time=19:00&guests=2"
	mux := routes(http.NotFoundHandler())
	for i := range 20 {
		if got := submit(mux, form, open(t, mux, nil), homeIP); got != http.StatusOK {
			t.Fatalf("request %d: got %d", i+1, got)
		}
	}
	if got := submit(mux, form, open(t, mux, nil), homeIP); got != http.StatusTooManyRequests {
		t.Errorf("request 21: got %d", got)
	}
	if got := submit(mux, form, open(t, mux, nil), mobileIP); got != http.StatusOK {
		t.Errorf("another IP address: got %d", got)
	}
}
