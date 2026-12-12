package cli

import "testing"

// openwises-gateway web on loopback behind a reverse proxy (#1479) prints the proxy's
// link with the key when told the proxy's address, so nobody joins
// "/?k=…" onto it by hand: OPENWISES_GATEWAY_WEB_URL, else OPENWISES_GATEWAY_PUBLIC_URL with no
// port (one with a port isn't a proxy). None is printed without either.
func TestWebProxyLink(t *testing.T) {
	key := "/?k=0123456789abcdef"
	for _, c := range []struct{ env, want string }{
		{"https://openwises-gateway.example.com", "https://openwises-gateway.example.com/?k=0123456789abcdef"},
		{"https://openwises-gateway.example.com/", "https://openwises-gateway.example.com/?k=0123456789abcdef"},
		{"openwises-gateway.example.com", "http://openwises-gateway.example.com/?k=0123456789abcdef"},
		{"https://example.com/openwises-gateway/", "https://example.com/openwises-gateway/?k=0123456789abcdef"},
		{"http://192.168.1.20:3425", ""},
		{"", ""},
	} {
		t.Setenv("OPENWISES_GATEWAY_PUBLIC_URL", c.env)
		if got := proxyLink(key); got != c.want {
			t.Errorf("OPENWISES_GATEWAY_PUBLIC_URL=%q: %q, want %q", c.env, got, c.want)
		}
	}
	// the page's own proxy address, when the gateway's is elsewhere
	t.Setenv("OPENWISES_GATEWAY_PUBLIC_URL", "https://api.example.com")
	for _, c := range []struct{ env, want string }{
		{"https://openwises-gateway.example.com/", "https://openwises-gateway.example.com/?k=0123456789abcdef"},
		{"openwises-gateway.example.com:8443", "https://openwises-gateway.example.com:8443/?k=0123456789abcdef"},
		{"https://openwises-gateway.example.com/?x=1", ""},
		{"ftp://openwises-gateway.example.com", ""},
	} {
		t.Setenv("OPENWISES_GATEWAY_WEB_URL", c.env)
		if got := proxyLink(key); got != c.want {
			t.Errorf("OPENWISES_GATEWAY_WEB_URL=%q: %q, want %q", c.env, got, c.want)
		}
	}
}
