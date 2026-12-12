package gateway

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"os"
	"sync"
)

// RequireKeyEnv, set to 1, makes every request a valid caller key's: from
// loopback too, where a call otherwise needs none. A machine whose other
// accounts (cloud workspaces) reach 127.0.0.1 sets it, so none of them can
// use the gateway past the moderation proxy, or uncounted under no key.
const RequireKeyEnv = "OPENWISES_GATEWAY_REQUIRE_KEY"

// InternalKeyEnv carries the key the gateway's own helpers (the image tool,
// the programs a Claude Code run starts) call it with: made at start, put
// in the environment its children inherit, never written anywhere.
const InternalKeyEnv = "OPENWISES_GATEWAY_INTERNAL_KEY"

func requireKey() bool { return os.Getenv(RequireKeyEnv) == "1" }

var internalKeyOnce sync.Once

// SetInternalKey makes this process's internal key and puts it in the
// environment, once; serve calls it before it listens.
func SetInternalKey() {
	internalKeyOnce.Do(func() {
		if os.Getenv(InternalKeyEnv) != "" {
			return
		}
		b := make([]byte, 24)
		if _, err := rand.Read(b); err == nil {
			_ = os.Setenv(InternalKeyEnv, "ow-int-"+hex.EncodeToString(b))
		}
	})
}

// InternalKey is the key a helper calls the gateway with: the internal key
// when the environment carries one, else Token.
func InternalKey() string {
	if k := os.Getenv(InternalKeyEnv); k != "" {
		return k
	}
	return Token
}

// internalCaller: r carries this process's internal key.
func internalCaller(r *http.Request) bool {
	want := os.Getenv(InternalKeyEnv)
	if want == "" {
		return false
	}
	for _, k := range callerKeys(r) {
		if subtle.ConstantTimeCompare([]byte(k), []byte(want)) == 1 {
			return true
		}
	}
	return false
}

// keyExempt: what a strict gateway answers without a caller key — the MCP
// helper's callback (its own token), a helper's call with the internal key,
// and the bare "what answers here" probe on / that every openwises-gateway
// command asks before it starts (ServedBy).
func keyExempt(r *http.Request) bool {
	return ownCallback(r) || internalCaller(r) || (r.Method == http.MethodGet || r.Method == http.MethodHead) && r.URL.Path == "/"
}
