package gui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// A request that changes something reaches the sign-in or the API only
// with this address's own Origin; reads need none.
func TestWebGuardRefusesForeignOrNoOrigin(t *testing.T) {
	reached := false
	h := webGuard("c", "key123", time.Hour, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true }))
	call := func(method, path, origin string, withCookie bool, body string) int {
		reached = false
		r := httptest.NewRequest(method, "http://127.0.0.1:4000"+path, strings.NewReader(body))
		if body != "" {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
		if origin != "" {
			r.Header.Set("Origin", origin)
		}
		if withCookie {
			r.AddCookie(&http.Cookie{Name: "c", Value: "key123"})
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for _, c := range []struct {
		method, path, origin string
		cookie               bool
		body                 string
		want                 int
	}{
		{"POST", webSignInPath, "", false, "key=key123&back=%2F", 403},
		{"POST", webSignInPath, "https://evil.example", false, "key=key123&back=%2F", 403},
		{"POST", webSignInPath, "null", false, "key=key123&back=%2F", 403},
		{"POST", webSignInPath, "http://127.0.0.1:4000", false, "key=key123&back=%2F", 303},
		{"POST", "/api/signin", "", true, "", 403},
		{"POST", "/api/signin", "http://127.0.0.1:4001", true, "", 403},
		{"POST", "/api/signin", "http://127.0.0.1:4000", true, "", 200},
		{"GET", "/api/providers", "", true, "", 200},
	} {
		if got := call(c.method, c.path, c.origin, c.cookie, c.body); got != c.want {
			t.Errorf("%s %s Origin %q: %d, want %d", c.method, c.path, c.origin, got, c.want)
		} else if got == 403 && reached {
			t.Errorf("%s %s Origin %q: refused yet reached the page", c.method, c.path, c.origin)
		}
	}
}
