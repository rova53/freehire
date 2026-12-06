package llm

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/strelov1/freehire/internal/platform/json"
)

// sentBody records the body a transport passed on, and answers with an empty reply.
type sentBody struct{ body string }

func (s *sentBody) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		raw, _ := io.ReadAll(req.Body)
		s.body = string(raw)
	}

	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{}`)), Request: req}, nil
}

const replayedToolCall = `{"model":"m","messages":[` +
	`{"role":"user","content":"weather?"},` +
	`{"role":"assistant","content":"","tool_calls":[{"id":"c1","type":"function","function":{"name":"weather","arguments":"{}"}}]},` +
	`{"role":"tool","tool_call_id":"c1","content":"sunny"}]}`

func send(t *testing.T, url, body string) string {
	t.Helper()
	rec := &sentBody{}
	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(body))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if _, err := (&thoughtSignatureInjector{next: rec}).RoundTrip(req); err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}

	return rec.body
}

// signatureOf returns the thought signature of the first tool call of the second message.
func signatureOf(t *testing.T, body string) string {
	t.Helper()
	var req struct {
		Messages []struct {
			ToolCalls []struct {
				ExtraContent struct {
					Google struct {
						ThoughtSignature string `json:"thought_signature"`
					} `json:"google"`
				} `json:"extra_content"`
			} `json:"tool_calls"`
		} `json:"messages"`
	}
	if err := json.Unmarshal([]byte(body), &req); err != nil {
		t.Fatalf("sent body is not JSON: %v\n%s", err, body)
	}
	if len(req.Messages) < 2 || len(req.Messages[1].ToolCalls) == 0 {
		t.Fatalf("tool call missing from sent body: %s", body)
	}

	return req.Messages[1].ToolCalls[0].ExtraContent.Google.ThoughtSignature
}

func TestThoughtSignatureAddedForGemini(t *testing.T) {
	sent := send(t, "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions", replayedToolCall)
	if got := signatureOf(t, sent); got != skipThoughtSignature {
		t.Fatalf("signature = %q, want %q", got, skipThoughtSignature)
	}
	if !strings.Contains(sent, `"tool_call_id":"c1"`) || !strings.Contains(sent, `"model":"m"`) {
		t.Fatalf("rest of the request not kept: %s", sent)
	}
}

func TestThoughtSignatureKeepsAnExistingOne(t *testing.T) {
	body := strings.Replace(replayedToolCall, `"type":"function",`,
		`"type":"function","extra_content":{"google":{"thought_signature":"real"}},`, 1)
	sent := send(t, "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions", body)
	if got := signatureOf(t, sent); got != "real" {
		t.Fatalf("signature = %q, want the original %q", got, "real")
	}
}

func TestThoughtSignatureLeavesOtherProvidersAlone(t *testing.T) {
	sent := send(t, "https://api.openai.com/v1/chat/completions", replayedToolCall)
	if sent != replayedToolCall {
		t.Fatalf("non-Gemini body rewritten:\n got %s\nwant %s", sent, replayedToolCall)
	}
}

func TestThoughtSignatureLeavesPlainRequestsAlone(t *testing.T) {
	for _, body := range []string{
		`{"model":"m","messages":[{"role":"user","content":"hi"}]}`,
		`{"model":"m","messages":[{"role":"assistant","tool_calls":[null]}]}`,
		`null`,
		`not json`,
	} {
		if sent := send(t, "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions", body); sent != body {
			t.Errorf("body rewritten:\n got %s\nwant %s", sent, body)
		}
	}
}
