package gateway

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/openwises/openwises-gateway/internal/provider"
	"github.com/openwises/openwises-gateway/internal/testenv"
)

// The client's max_tokens reaches Claude Code unchanged :
// raised only to the least reasoning needs when the client asked for
// reasoning, and with no room for reasoning it didn't ask for, Claude
// Code is told to skip its own.
func TestSubscriptionOutputKeepsTheClientsMaxTokens(t *testing.T) {
	for _, c := range []struct {
		name   string
		req    Request
		want   int
		noThnk bool
	}{
		{"none given", Request{}, 0, false},
		{"tiny, no reasoning asked", Request{MaxTokens: 3}, 3, true},
		{"large, no reasoning asked", Request{MaxTokens: 4096}, 4096, false},
		{"tiny, reasoning asked", Request{MaxTokens: 3, Thinking: true}, minThinkingOutput, false},
		{"tiny, effort asked", Request{MaxTokens: 3, Effort: "low"}, minThinkingOutput, false},
		{"large, effort asked", Request{MaxTokens: 8000, Effort: "high"}, 8000, false},
		{"tiny, reasoning off", Request{MaxTokens: 3, Effort: "low", ThinkOff: true}, 3, true},
	} {
		got, no := subscriptionOutput(&c.req)
		if got != c.want || no != c.noThnk {
			t.Errorf("%s: %d %v, want %d %v", c.name, got, no, c.want, c.noThnk)
		}
	}
}

// The gateway's own environment never sets Claude Code's output limit: the
// request's does.
func TestCleanClaudeEnvDropsAnInheritedOutputLimit(t *testing.T) {
	env := cleanClaudeEnv([]string{"CLAUDE_CODE_MAX_OUTPUT_TOKENS=128000", "PATH=/bin"})
	if slices.Contains(env, "CLAUDE_CODE_MAX_OUTPUT_TOKENS=128000") || !slices.Contains(env, "PATH=/bin") {
		t.Fatalf("env %v", env)
	}
}

// Through the Claude Subscription bridge: Claude Code is started with the
// client's max_tokens as its output limit, reasoning off when there is no
// room for it, and a later turn asking another limit gets a run of its own.
func TestSubscriptionRunGetsTheClientsMaxTokens(t *testing.T) {
	h := newScriptHarness(t, "ok", `echo "maxout ${CLAUDE_CODE_MAX_OUTPUT_TOKENS-unset}" >> $log`)
	t.Setenv("CLAUDE_CODE_MAX_OUTPUT_TOKENS", "64000") // the gateway's own never reaches Claude Code
	ask := func(max int) {
		t.Helper()
		body := `{"model":"claude-sonnet-5","max_tokens":` + itoa(max) + `,"messages":[{"role":"user","content":"hello"}]}`
		r := httptest.NewRequest("POST", "/v1/messages", strings.NewReader(body))
		w := httptest.NewRecorder()
		if code, msg := h.s.serveClaudeSubscription(w, r, provider.Anthropic, h.p, "claude-sonnet-5", []byte(body), &Usage{}); code != 200 {
			t.Fatalf("%d %s", code, msg)
		}
	}
	ask(3)
	ask(4096)
	runs := h.runs()
	if len(runs) != 2 {
		t.Fatalf("%d runs, want 2: %q", len(runs), runs)
	}
	var small, large string
	for _, log := range runs {
		switch {
		case strings.Contains(log, "maxout 3\n"):
			small = log
		case strings.Contains(log, "maxout 4096\n"):
			large = log
		}
	}
	if small == "" || large == "" {
		t.Fatalf("runs did not get the client's limits: %q", runs)
	}
	if !strings.Contains(small, "--thinking disabled") || strings.Contains(large, "--thinking disabled") {
		t.Fatalf("reasoning: small %q large %q", small, large)
	}
}

// A reply that reaches the client's max_tokens ends there, stop_reason
// max_tokens, with only what was said up to the limit: Claude Code's own
// recovery (asking for more of the cut reply) never reaches the client,
// and the run is let go.
func TestSubscriptionReplyStopsAtTheClientsMaxTokens(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a shell script stands in for Claude Code")
	}
	home := t.TempDir()
	testenv.SetHome(t, home)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("CLAUDE_CODE_TMPDIR", t.TempDir())
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude"))
	dir, logs := t.TempDir(), t.TempDir()
	script := `#!/bin/sh
log=` + logs + `/$$
echo "maxout ${CLAUDE_CODE_MAX_OUTPUT_TOKENS-unset}" > $log
echo '{"type":"system","subtype":"init","session_id":"s'$$'"}'
while read -r line; do
  case $line in *'"type":"control_request"'*)
    id=$(printf '%s' "$line" | sed 's/.*"request_id":"\([^"]*\)".*/\1/')
    echo '{"type":"control_response","response":{"subtype":"success","request_id":"'$id'"}}'
    continue ;;
  esac
  echo '{"type":"stream_event","event":{"type":"message_start","message":{"id":"m1","model":"claude-haiku-5-5","usage":{"input_tokens":1}}}}'
  echo '{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"One, two"}}}'
  echo '{"type":"stream_event","event":{"type":"message_delta","delta":{"stop_reason":"max_tokens"},"usage":{"output_tokens":3}}}'
  echo '{"type":"stream_event","event":{"type":"message_stop"}}'
  sleep 0.2
  echo "recovered" >> $log
  echo '{"type":"stream_event","event":{"type":"message_start","message":{"id":"m2","model":"claude-haiku-5-5","usage":{"input_tokens":1}}}}'
  echo '{"type":"stream_event","event":{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":", three, four"}}}'
  echo '{"type":"stream_event","event":{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":5}}}'
  echo '{"type":"stream_event","event":{"type":"message_stop"}}'
  echo '{"type":"result","subtype":"success","is_error":false,"result":""}'
done
`
	testenv.Program(t, filepath.Join(dir, "claude"), script)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	s := New()
	t.Cleanup(s.subscription.abortAll)
	p := provider.Provider{ID: "claude", Account: &provider.Account{Agent: "claude", User: "u"}}
	body := `{"model":"claude-haiku-5-5","max_tokens":3,"messages":[{"role":"user","content":"Count to twenty"}]}`
	w := httptest.NewRecorder()
	if code, msg := s.serveClaudeSubscription(w, httptest.NewRequest("POST", "/v1/messages", strings.NewReader(body)), provider.Anthropic, p, "claude-haiku-5-5", []byte(body), &Usage{}); code != 200 {
		t.Fatalf("%d %s", code, msg)
	}
	var out struct {
		StopReason string `json:"stop_reason"`
		Content    []struct {
			Text string `json:"text"`
		} `json:"content"`
		Usage struct {
			OutputTokens int `json:"output_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		t.Fatalf("%v: %s", err, w.Body)
	}
	if out.StopReason != "max_tokens" || len(out.Content) != 1 || out.Content[0].Text != "One, two" || out.Usage.OutputTokens > 3 {
		t.Fatalf("reply %s", w.Body)
	}
	// the run is let go: no Claude Code is left running for the next turn
	deadline := time.Now().Add(5 * time.Second)
	for {
		s.subscription.mu.Lock()
		n := len(s.subscription.runs) + len(s.subscription.idle)
		s.subscription.mu.Unlock()
		if n == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d runs left", n)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
