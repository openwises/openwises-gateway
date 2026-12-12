package gateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/openwises/openwises-gateway/internal/access"
)

// With OPENWISES_GATEWAY_REQUIRE_KEY=1 a loopback call needs an enabled
// caller key like any other: no key and an unknown key are 401, an
// enabled key passes and is the caller, the internal key and the
// "what answers here" probe pass without one.
func TestRequireKeyOnLoopback(t *testing.T) {
	fresh(t)
	secret, err := access.Update("add-key", access.Change{Name: "kris"})
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(InternalKeyEnv, "ow-int-test")
	var caller string
	h := callerGuard(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { caller = access.Caller(r.Context()).KeyName }))
	call := func(method, path, key string) int {
		caller = ""
		r := httptest.NewRequest(method, path, strings.NewReader(`{}`))
		r.RemoteAddr = "127.0.0.1:5000"
		if key != "" {
			r.Header.Set("Authorization", "Bearer "+key)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	// off: loopback takes any key, as before
	t.Setenv(RequireKeyEnv, "")
	if c := call("GET", "/v1/models", ""); c != 200 {
		t.Fatalf("off, no key: %d", c)
	}
	t.Setenv(RequireKeyEnv, "1")
	for _, c := range []struct {
		method, path, key string
		want              int
	}{
		{"GET", "/v1/models", "", 401},
		{"GET", "/v1/models", Token, 401},
		{"GET", "/v1/models", "sk-unknown-0000000000000000", 401},
		{"POST", "/v1/messages", "", 401},
		{"GET", "/v1/models", secret, 200},
		{"POST", "/v1/messages", "ow-int-test", 200},
		{"GET", "/", "", 200},
	} {
		if got := call(c.method, c.path, c.key); got != c.want {
			t.Errorf("%s %s key %q: %d, want %d", c.method, c.path, c.key, got, c.want)
		}
	}
	if call("GET", "/v1/models", secret); caller != "kris" {
		t.Fatalf("an enabled key's call is not its own: %q", caller)
	}
}

// A Messages or Chat request with no messages is refused before anything
// is asked upstream.
func TestNoMessagesIs400(t *testing.T) {
	fresh(t)
	for _, c := range []struct{ path, body string }{
		{"/v1/messages", `{"model":"x/y","max_tokens":5}`},
		{"/v1/messages", `{"model":"x/y","max_tokens":5,"messages":[]}`},
		{"/v1/chat/completions", `{"model":"x/y"}`},
		{"/v1/chat/completions", `{"model":"x/y","messages":null}`},
	} {
		if code, out := post(t, c.path, c.body); code != 400 || !strings.Contains(out, "messages") {
			t.Errorf("%s %s: %d %s", c.path, c.body, code, out)
		}
	}
}
