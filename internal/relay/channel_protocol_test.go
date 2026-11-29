package relay

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Ink-lotus/octopus-roam/internal/model"
	"github.com/Ink-lotus/octopus-roam/internal/op"
	"github.com/looplj/axonhub/llm"
)

func TestChannelPathsReachSelectedUpstream(t *testing.T) {
	const chat = model.ProtocolOpenAIChatCompletion
	const responses = model.ProtocolOpenAIResponse
	const messages = model.ProtocolAnthropicMessage
	for _, tc := range []struct {
		name, base, endpoint, want string
		upstream                   model.Protocol
		client                     llm.APIFormat
	}{
		{"root", "/", "/v1/responses", "/v1/responses", responses, llm.APIFormatOpenAIResponse},
		{"chat-boundary", "/proxy/v1///", "/v1/chat/completions", "/proxy/v1/chat/completions", chat, llm.APIFormatOpenAIResponse},
		{"middle", "/v1/proxy", "/v1/messages", "/v1/proxy/v1/messages", messages, llm.APIFormatAnthropicMessage},
		{"v10", "/v10", "/v1/responses", "/v10/v1/responses", responses, llm.APIFormatOpenAIChatCompletion},
		{"v1beta", "/v1beta", "/v1/responses", "/v1beta/v1/responses", responses, llm.APIFormatOpenAIResponse},
		{"no-endpoint-version", "/proxy/v1", "/responses", "/proxy/v1/responses", responses, llm.APIFormatOpenAIResponse},
		{"vendor-prefix", "/proxy/v1", "/api/compatible/v1/messages", "/proxy/v1/api/compatible/v1/messages", messages, llm.APIFormatOpenAIChatCompletion},
		{"one-segment-only", "/proxy/v1/v1", "/v1/v1/messages", "/proxy/v1/v1/v1/messages", messages, llm.APIFormatAnthropicMessage},
		{"escaped-prefix-and-query", "/p%2Fq/v1/?region=eu", "/v1/chat/completions", "/p%2Fq/v1/chat/completions?region=eu", chat, llm.APIFormatOpenAIChatCompletion},
		{"version-in-query", "/v10/?tag=/v1", "/v1/responses", "/v10/v1/responses?tag=/v1", responses, llm.APIFormatOpenAIResponse},
	} {
		t.Run(tc.name, func(t *testing.T) {
			engine, group := compatRelay(t, tc.upstream, tc.client, func(w http.ResponseWriter, r *http.Request) {
				if r.RequestURI != tc.want {
					t.Errorf("upstream received %q, want %q", r.RequestURI, tc.want)
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, upstreamFailureNormalBody(tc.upstream))
			})
			detail, err := op.ChannelDetailGet(channelIDOfGrant(t, group.Items[0].ChannelGrantID))
			if err != nil {
				t.Fatal(err)
			}
			detail.BaseURL += tc.base
			switch tc.upstream {
			case chat:
				detail.OpenAIChatCompletionPath = tc.endpoint
			case responses:
				detail.OpenAIResponsePath = tc.endpoint
			case messages:
				detail.AnthropicMessagePath = tc.endpoint
			}
			if _, err := op.ChannelUpdate(&detail, t.Context()); err != nil {
				t.Fatal(err)
			}
			result := httptest.NewRecorder()
			serveWithTimeout(t, engine, result, compatRequest(t, group, tc.client, false, nil))
			if result.Code != http.StatusOK {
				t.Fatalf("relay returned %d: %s", result.Code, result.Body.String())
			}
		})
	}
}

func TestBuildOutboundUsesEffectiveChannelProtocols(t *testing.T) {
	protocols := []model.Protocol{
		model.ProtocolOpenAIChatCompletion,
		model.ProtocolOpenAIResponse,
		model.ProtocolAnthropicMessage,
	}
	for _, protocol := range protocols {
		t.Run(protocolName(protocol), func(t *testing.T) {
			channel := model.Channel{ChannelConfig: model.ChannelConfig{
				BaseURL:                  "https://upstream.example.com",
				AllowedProtocols:         protocol,
				OpenAIChatCompletionPath: "/v1/chat/completions",
				OpenAIResponsePath:       "/v1/responses",
				AnthropicMessagePath:     "/v1/messages",
			}}
			grant := model.ChannelGrant{ID: 1, Protocols: model.ProtocolAll}
			key := model.ChannelKey{ChannelKeyConfig: model.ChannelKeyConfig{Key: "secret"}}
			_, selected, passthrough, err := buildOutbound(channel, grant, key, protocol)
			if err != nil {
				t.Fatal(err)
			}
			if selected != protocol || !passthrough {
				t.Fatalf("selected protocol=%d passthrough=%v, want %d/true", selected, passthrough, protocol)
			}
		})
	}
}

func protocolName(protocol model.Protocol) string {
	switch protocol {
	case model.ProtocolOpenAIChatCompletion:
		return "openai-chat"
	case model.ProtocolOpenAIResponse:
		return "openai-response"
	case model.ProtocolAnthropicMessage:
		return "anthropic-message"
	default:
		return "unknown"
	}
}
