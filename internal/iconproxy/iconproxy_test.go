package iconproxy

import "testing"

// With no proxy named, no remote picture is fetched.
func TestNoProxyNoFetch(t *testing.T) {
	t.Setenv("OPENWISES_GATEWAY_ICON_PROXY", "")
	if got := URL("https://example.com/a.png"); got != "" {
		t.Fatalf("URL = %q, want none", got)
	}
}

// A named proxy is asked for the picture whole, the address escaped.
func TestURLCarriesThePictureWhole(t *testing.T) {
	t.Setenv("OPENWISES_GATEWAY_ICON_PROXY", "https://icons.example/api/icon")
	u := "https://example.com/x.png?size=96&x=a b#c"
	want := "https://icons.example/api/icon?url=https%3A%2F%2Fexample.com%2Fx.png%3Fsize%3D96%26x%3Da+b%23c"
	if got := URL(u); got != want {
		t.Fatalf("URL(%q) = %q, want %q", u, got, want)
	}
}
