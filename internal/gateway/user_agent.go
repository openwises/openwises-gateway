package gateway

import (
	"context"
	"net/http"
	"strings"

	"github.com/openwises/openwises-gateway/internal/provider"
)

// owgwUA is the User-Agent openwises-gateway's requests go to a vendor with.
func owgwUA() string { return "openwises-gateway/" + Version }

// userAgentFor is the User-Agent a request to p goes with, ua being the
// one the request came to openwises-gateway with: the agent's own, as it sent it,
// where p is set to pass it on (provider.PassesUserAgent, #1851), and
// openwises-gateway's where it isn't, where the agent sent none, and on openwises-gateway's own
// requests — its classifier's, vision's, search's, the image tool's
// (owgwsOwn) — which no agent sent. A User-Agent the user set among the
// provider's headers is put on after, when the request is signed, and
// stands over either.
func userAgentFor(p provider.Provider, ua string) string {
	if ua != "" && p.PassesUserAgent() && !owgwsOwn(ua) {
		return ua
	}
	return owgwUA()
}

// owgwsOwn is a User-Agent openwises-gateway's own requests carry: another openwises-gateway's
// (openwises-gateway/…), the classifier's, vision's and search's (openwises-gateway-router/1,
// openwises-gateway-vision/1, openwises-gateway-search/1), and the image tool's, which names the
// agent it draws for before its own (claude-code/2.1.0 openwises-gateway-image/1)
// from what the agent told it, not from a User-Agent the agent sent.
func owgwsOwn(ua string) bool {
	return strings.HasPrefix(ua, "openwises-gateway/") || strings.HasPrefix(ua, "openwises-gateway-") || strings.HasSuffix(ua, " "+DrawAgent)
}

// callerUA is the User-Agent the request ctx is for came with (withCaller),
// "" when there is none.
func callerUA(ctx context.Context) string {
	c, _ := ctx.Value(callerCtx{}).(caller)
	return c.ua
}

// stampUA puts on req, a request to p that isn't openwises-gateway's own forwarded
// one (an embedding, a drawing, a video), the User-Agent forwardOnce's
// carry: openwises-gateway's, or the agent's where p passes it on. A signed-in
// account's is left to its signing, as before, and another openwises-gateway's is
// set where it is asked.
func stampUA(ctx context.Context, p provider.Provider, h http.Header) {
	if p.Account != nil || p.IsRemoteOwgw() {
		return
	}
	h.Set("User-Agent", userAgentFor(p, callerUA(ctx)))
}
