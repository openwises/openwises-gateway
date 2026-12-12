// Package iconproxy names where openwises-gateway downloads a remote picture from. A
// plugin's, an import link's or the library's icon sits on a host its author
// picked, and fetching it straight from there would hand that author the
// user's IP each time a page showed it. Such a fetch goes only through a
// proxy named by OPENWISES_GATEWAY_ICON_PROXY, which asks the host itself and
// passes on only an image; with none named, no remote picture is fetched.
package iconproxy

import (
	"net/url"
	"os"
)

// Base is the proxy's endpoint: none by default. OPENWISES_GATEWAY_ICON_PROXY
// names one.
const Base = ""

// URL is the address to fetch the picture at u through, "" when no proxy
// is named (the picture is then not fetched).
func URL(u string) string {
	base := Base
	if v := os.Getenv("OPENWISES_GATEWAY_ICON_PROXY"); v != "" {
		base = v
	}
	if base == "" {
		return ""
	}
	return base + "?url=" + url.QueryEscape(u)
}
