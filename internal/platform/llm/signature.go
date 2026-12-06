package llm

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/strelov1/freehire/internal/platform/json"
)

// geminiHost is Google's OpenAI-compatible Gemini endpoint. Only calls to it get a thought
// signature: the member is Gemini's own extension, and another provider has no use for it.
const geminiHost = "generativelanguage.googleapis.com"

// skipThoughtSignature is the placeholder Google documents for a function call whose real
// signature the client did not keep. It turns the check off for that call instead of
// rejecting the request (https://ai.google.dev/gemini-api/docs/thought-signatures).
const skipThoughtSignature = "skip_thought_signature_validator"

// thoughtSignatureInjector gives every replayed tool call a Gemini thought signature.
//
// Gemini's thinking models answer a tool call with a signature and refuse, with a 400, a
// later turn that replays the call without it. langchaingo drops the member when it reads
// the reply, so every tool-calling conversation failed from its second turn. The placeholder
// lets those turns through; the model loses its earlier reasoning, not the conversation.
// A call that already carries a signature keeps it.
type thoughtSignatureInjector struct {
	next http.RoundTripper
}

func (t *thoughtSignatureInjector) RoundTrip(req *http.Request) (*http.Response, error) {
	next := t.next
	if next == nil {
		next = http.DefaultTransport
	}
	if req.Body == nil || req.URL == nil || !strings.EqualFold(req.URL.Hostname(), geminiHost) {
		return next.RoundTrip(req)
	}

	// A RoundTripper must close the request body on every path.
	defer req.Body.Close()

	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, fmt.Errorf("llm: read request body: %w", err)
	}

	patched, err := withThoughtSignatures(body)
	if err != nil {
		return nil, err
	}

	clone := req.Clone(req.Context())
	clone.Body = io.NopCloser(bytes.NewReader(patched))
	clone.ContentLength = int64(len(patched))
	clone.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(patched)), nil
	}

	return next.RoundTrip(clone)
}

// withThoughtSignatures adds the placeholder signature to every assistant tool call in a chat
// request that has none. A body with no tool call to sign is returned exactly as written.
func withThoughtSignatures(body json.RawMessage) (json.RawMessage, error) {
	var req struct {
		Messages []map[string]json.RawMessage `json:"messages"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		return body, nil //nolint:nilerr // not a chat request: not ours to rewrite
	}

	changed := false
	for _, msg := range req.Messages {
		raw, ok := msg["tool_calls"]
		if !ok {
			continue
		}
		var calls []map[string]json.RawMessage
		if err := json.Unmarshal(raw, &calls); err != nil {
			continue
		}
		signed := false
		for _, call := range calls {
			// A literal `null` element unmarshals into a nil map; writing to it would panic.
			if call == nil {
				continue
			}
			if _, has := call["extra_content"]; has {
				continue
			}
			call["extra_content"] = json.RawMessage(`{"google":{"thought_signature":"` + skipThoughtSignature + `"}}`)
			signed = true
		}
		if !signed {
			continue
		}
		encoded, err := json.Marshal(calls)
		if err != nil {
			return nil, fmt.Errorf("llm: encode signed tool calls: %w", err)
		}
		msg["tool_calls"] = encoded
		changed = true
	}
	if !changed {
		return body, nil
	}

	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(body, &fields); err != nil {
		return body, nil //nolint:nilerr // decoded above, so unreachable in practice
	}
	encoded, err := json.Marshal(req.Messages)
	if err != nil {
		return nil, fmt.Errorf("llm: encode signed messages: %w", err)
	}
	fields["messages"] = encoded

	patched, err := json.Marshal(fields)
	if err != nil {
		return nil, fmt.Errorf("llm: encode patched request: %w", err)
	}

	return patched, nil
}
