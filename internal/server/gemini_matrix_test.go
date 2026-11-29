package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Ink-lotus/octopus-roam/internal/model"
	"github.com/Ink-lotus/octopus-roam/internal/op"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

type contentWire struct {
	name                                 string
	protocol                             model.Protocol
	path, request, response, text, delta string
	events                               []string
}

var contentWires = []contentWire{
	{"gemini", model.ProtocolGeminiContents, "/v1beta/models/MODEL:generateContent",
		`{"contents":[{"role":"user","parts":[{"text":"ping"}]}]}`,
		`{"modelVersion":"MODEL","candidates":[{"index":0,"content":{"role":"model","parts":[{"text":"pong"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":13,"candidatesTokenCount":17,"totalTokenCount":30}}`,
		"candidates.0.content.parts.0.text", "candidates.0.content.parts.0.text", []string{
			`{"modelVersion":"MODEL"}`,
			`{"candidates":[{"index":0,"content":{"role":"model","parts":[{"text":"pong"}]}}]}`,
			`{"candidates":[{"index":0,"finishReason":"STOP"}]}`,
			`{"usageMetadata":{"promptTokenCount":13,"candidatesTokenCount":17,"totalTokenCount":30}}`,
		}},
	{"chat", model.ProtocolOpenAIChatCompletion, "/v1/chat/completions",
		`{"model":"MODEL","messages":[{"role":"user","content":"ping"}]}`,
		`{"id":"chatcmpl-1","object":"chat.completion","model":"MODEL","choices":[{"index":0,"message":{"role":"assistant","content":"pong"},"finish_reason":"stop"}],"usage":{"prompt_tokens":13,"completion_tokens":17,"total_tokens":30}}`,
		"choices.0.message.content", "choices.0.delta.content", []string{
			`{"id":"chatcmpl-1","object":"chat.completion.chunk","model":"MODEL","choices":[{"index":0,"delta":{"role":"assistant","content":"pong"}}]}`,
			`{"id":"chatcmpl-1","object":"chat.completion.chunk","model":"MODEL","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}`,
			`{"id":"chatcmpl-1","object":"chat.completion.chunk","model":"MODEL","choices":[],"usage":{"prompt_tokens":13,"completion_tokens":17,"total_tokens":30}}`,
			"[DONE]",
		}},
	{"responses", model.ProtocolOpenAIResponse, "/v1/responses",
		`{"model":"MODEL","input":"ping"}`,
		`{"id":"resp_1","object":"response","model":"MODEL","status":"completed","output":[{"id":"msg_1","type":"message","role":"assistant","content":[{"type":"output_text","text":"pong"}]}],"usage":{"input_tokens":13,"output_tokens":17,"total_tokens":30}}`,
		"output.0.content.0.text", "delta", []string{
			`{"type":"response.created","response":{"id":"resp_1","model":"MODEL","object":"response","status":"in_progress","output":[]}}`,
			`{"type":"response.output_text.delta","output_index":0,"content_index":0,"item_id":"msg_1","delta":"pong"}`,
			`{"type":"response.completed","response":{"id":"resp_1","model":"MODEL","object":"response","status":"completed","output":[],"usage":{"input_tokens":13,"output_tokens":17,"total_tokens":30}}}`,
		}},
	{"messages", model.ProtocolAnthropicMessage, "/v1/messages",
		`{"model":"MODEL","max_tokens":32,"messages":[{"role":"user","content":"ping"}]}`,
		`{"id":"msg_1","type":"message","model":"MODEL","role":"assistant","content":[{"type":"text","text":"pong"}],"stop_reason":"end_turn","usage":{"input_tokens":13,"output_tokens":17}}`,
		"content.0.text", "delta.text", []string{
			`{"type":"message_start","message":{"id":"msg_1","model":"MODEL","type":"message","role":"assistant","content":[],"usage":{"input_tokens":13,"output_tokens":0}}}`,
			`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"pong"}}`,
			`{"type":"content_block_stop","index":0}`,
			`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":17}}`,
			`{"type":"message_stop"}`,
		}},
}

func (w contentWire) address(name string, streaming bool) string {
	path := strings.ReplaceAll(w.path, "MODEL", name)
	if streaming && w.protocol == model.ProtocolGeminiContents {
		return strings.Replace(path, ":generateContent", ":streamGenerateContent?alt=sse", 1)
	}
	return path
}

func testGeminiMatrix(t *testing.T, engine *gin.Engine, key model.APIKey) {
	for _, client := range contentWires {
		for _, target := range contentWires {
			if client.protocol != model.ProtocolGeminiContents && target.protocol != model.ProtocolGeminiContents {
				continue
			}
			t.Run(client.name+"-to-"+target.name, func(t *testing.T) {
				alias := "matrix-" + client.name + "-" + target.name
				realModel := "provider-" + client.name + "-" + target.name
				price := model.LLMInfo{Name: realModel, LLMPrice: model.LLMPrice{Input: 1_000_000, Output: 2_000_000}}
				if err := op.LLMBatchSave([]model.LLMInfo{price}, t.Context()); err != nil {
					t.Fatal(err)
				}
				var calls atomic.Int32
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls.Add(1)
					raw, err := io.ReadAll(r.Body)
					if err != nil {
						t.Error(err)
						return
					}
					stream := gjson.GetBytes(raw, "stream").Bool() || r.URL.Query().Get("alt") == "sse"
					if r.URL.RequestURI() != target.address(realModel, stream) || !strings.Contains(string(raw), "ping") {
						t.Error("incorrect upstream endpoint or content")
					}
					if target.protocol != model.ProtocolGeminiContents && gjson.GetBytes(raw, "model").String() != realModel {
						t.Error("incorrect upstream model")
					}
					if !stream {
						w.Header().Set("Content-Type", "application/json")
						io.WriteString(w, strings.ReplaceAll(target.response, "MODEL", realModel))
						return
					}
					w.Header().Set("Content-Type", "text/event-stream")
					for _, event := range target.events {
						if target.protocol == model.ProtocolAnthropicMessage || target.protocol == model.ProtocolOpenAIResponse {
							fmt.Fprintf(w, "event: %s\n", gjson.Get(event, "type").String())
						}
						fmt.Fprintf(w, "data: %s\n\n", strings.ReplaceAll(event, "MODEL", realModel))
						w.(http.Flusher).Flush()
					}
				}))
				t.Cleanup(server.Close)
				createGeminiRouteGroup(t, alias, realModel, server.URL, "fixture-target", target.protocol)
				for _, stream := range []bool{false, true} {
					t.Run(map[bool]string{false: "text", true: "sse"}[stream], func(t *testing.T) {
						body := strings.ReplaceAll(client.request, "MODEL", alias)
						if stream && client.protocol != model.ProtocolGeminiContents {
							body = strings.TrimSuffix(body, "}") + `,"stream":true}`
						}
						header, credential := "Authorization", "Bearer "+key.APIKey
						if client.protocol == model.ProtocolGeminiContents {
							header, credential = "x-goog-api-key", key.APIKey
						}
						before, sent := op.StatsAPIKeyGet(key.ID), calls.Load()
						res := gatewayRequest(t, engine, http.MethodPost, client.address(alias, stream), body, header, credential)
						if res.Code != 200 || calls.Load()-sent != 1 {
							t.Fatalf("HTTP %d, %d sends, response %s", res.Code, calls.Load()-sent, res.Body.String())
						}
						text := gjson.GetBytes(res.Body.Bytes(), client.text).String()
						if stream {
							if !strings.HasPrefix(res.Header().Get("Content-Type"), "text/event-stream") {
								t.Fatal("expected SSE")
							}
							text = ""
							for _, line := range strings.Split(res.Body.String(), "\n") {
								data, ok := strings.CutPrefix(line, "data:")
								if ok {
									text += gjson.Get(data, client.delta).String()
								}
							}
						}
						if text != "pong" {
							t.Errorf("delivered text %q; wire %s", text, res.Body.String())
						}
						after := op.StatsAPIKeyGet(key.ID)
						if after.InputCost-before.InputCost != 13 || after.OutputCost-before.OutputCost != 34 {
							t.Errorf("incorrect billed cost: input=%v output=%v", after.InputCost-before.InputCost, after.OutputCost-before.OutputCost)
						}
						if after.RequestSuccess-before.RequestSuccess != 1 || after.RequestFailed != before.RequestFailed || after.InputToken-before.InputToken != 13 || after.OutputToken-before.OutputToken != 17 {
							t.Errorf("accounting delta: success=%d failed=%d input=%d output=%d", after.RequestSuccess-before.RequestSuccess, after.RequestFailed-before.RequestFailed, after.InputToken-before.InputToken, after.OutputToken-before.OutputToken)
						}
					})
				}
			})
		}
	}
}

func gatewayRequest(t *testing.T, engine *gin.Engine, method, path, body, header, credential string) *httptest.ResponseRecorder {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if header != "" {
		req.Header.Set(header, credential)
	}
	res := httptest.NewRecorder()
	engine.ServeHTTP(res, req)
	return res
}

func testGeminiKeys(t *testing.T, engine *gin.Engine) {
	const group = "key-gated"
	var calls atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusTeapot)
	}))
	t.Cleanup(mock.Close)
	createGeminiRouteGroup(t, group, "fixture", mock.URL, "fixture-target", model.ProtocolGeminiContents)
	t.Cleanup(func() {
		if calls.Load() != 0 {
			t.Errorf("rejected requests reached upstream %d times", calls.Load())
		}
	})
	key := model.APIKey{Name: "scoped", APIKey: "fixture-scoped", Enabled: true, SupportedModels: []string{group}}
	if err := op.APIKeyCreate(&key, t.Context()); err != nil {
		t.Fatal(err)
	}
	req := func(method, path, header string) *httptest.ResponseRecorder {
		return gatewayRequest(t, engine, method, path, contentWires[0].request, "x-goog-api-key", header)
	}
	list := req("GET", "/v1beta/models?key="+key.APIKey, "")
	if list.Code != 200 || gjson.GetBytes(list.Body.Bytes(), "models.#").Int() != 1 || gjson.GetBytes(list.Body.Bytes(), "models.0.name").String() != "models/"+group {
		t.Fatalf("scoped discovery %d %s", list.Code, list.Body.String())
	}
	path := "/v1beta/models/" + group + ":generateContent"
	for _, tc := range []struct {
		path, key string
		status    int
	}{
		{path, "", 401}, {path, "unknown", 401}, {path + "?key=other", key.APIKey, 401},
		{"/v1beta/models/forbidden:generateContent", key.APIKey, 403},
		{"/v1beta/models/" + group + ":unknown", key.APIKey, 404},
	} {
		res := req("POST", tc.path, tc.key)
		if res.Code != tc.status || gjson.GetBytes(res.Body.Bytes(), "error.code").Int() != int64(tc.status) || gjson.GetBytes(res.Body.Bytes(), "error.status").String() == "" {
			t.Errorf("rejection: HTTP %d, %s", res.Code, res.Body.String())
		}
	}
	for _, mode := range []string{"disabled", "expired", "over-budget"} {
		key.Enabled, key.ExpireAt = mode != "disabled", 0
		if mode == "expired" {
			key.ExpireAt = time.Now().Add(-time.Hour).Unix()
		}
		if mode == "over-budget" {
			key.MaxCost = 1
			if err := op.StatsAPIKeyUpdate(key.ID, model.StatsMetrics{InputCost: 2}); err != nil {
				t.Fatal(err)
			}
		}
		if err := op.APIKeyUpdate(&key, t.Context()); err != nil {
			t.Fatal(err)
		}
		res := req("POST", path, key.APIKey)
		if res.Code != 401 || gjson.GetBytes(res.Body.Bytes(), "error.code").Int() != 401 {
			t.Errorf("%s key: HTTP %d", mode, res.Code)
		}
	}
}
