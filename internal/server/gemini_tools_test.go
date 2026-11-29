package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/Ink-lotus/octopus-roam/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

func testGeminiTools(t *testing.T, engine *gin.Engine, key model.APIKey) {
	testGeminiToolWires(t, engine, key)
	const signature = "CgdmaXh0dXJl" // synthetic protobuf field containing "fixture"
	const prompt = `{"role":"user","parts":[{"text":"look up fixture"}]}`
	const definition = `[{"functionDeclarations":[{"name":"lookup","description":"return fixture value","parameters":{"type":"OBJECT","properties":{"n":{"type":"INTEGER"}}}}]}]`
	for _, native := range []bool{true, false} {
		name := fmt.Sprintf("tools-native-%t", native)
		t.Run(name, func(t *testing.T) {
			var calls atomic.Int32
			mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				w.Header().Set("Content-Type", "application/json")
				if gjson.GetBytes(body, "tools.0.functionDeclarations.0.name").String() != "lookup" {
					t.Error("lost tool declaration")
				}
				if calls.Add(1) == 1 {
					fmt.Fprintf(w, `{"candidates":[{"content":{"role":"model","parts":[{"thoughtSignature":%q,"functionCall":{"id":"call-fixture","name":"lookup","args":{"n":2}}}]},"finishReason":"STOP"}]}`, signature)
					return
				}
				call := gjson.GetBytes(body, "contents.1.parts.0")
				result := gjson.GetBytes(body, "contents.2.parts.0.functionResponse")
				if call.Get("thoughtSignature").String() != signature || call.Get("functionCall.name").String() != "lookup" ||
					result.Get("name").String() != "lookup" || !strings.Contains(result.Get("response").Raw, "3") {
					t.Errorf("lost signature, tool identity or result on return: %s / %s", call.Raw, result.Raw)
				}
				io.WriteString(w, `{"candidates":[{"content":{"role":"model","parts":[{"text":"final"}]},"finishReason":"STOP"}]}`)
			}))
			t.Cleanup(mock.Close)
			createGeminiRouteGroup(t, name, "gemini-real", mock.URL, "fixture-target", model.ProtocolGeminiContents)
			wire := contentWires[0]
			header, credential := "x-goog-api-key", key.APIKey
			first := fmt.Sprintf(`{"tools":%s,"contents":[%s]}`, definition, prompt)
			const chatUser = `{"role":"user","content":"look up fixture"}`
			const chatTools = `[{"type":"function","function":{"name":"lookup","description":"return fixture value","parameters":{"type":"object","properties":{"n":{"type":"integer"}}}}}]`
			if !native {
				wire = contentWires[1]
				header, credential = "Authorization", "Bearer "+key.APIKey
				first = fmt.Sprintf(`{"model":%q,"tools":%s,"messages":[%s]}`, name, chatTools, chatUser)
			}
			reply := gatewayRequest(t, engine, "POST", wire.address(name, false), first, header, credential)
			if reply.Code != 200 {
				t.Fatalf("tool call HTTP %d: %s", reply.Code, reply.Body.String())
			}
			var second string
			if native {
				msg := gjson.GetBytes(reply.Body.Bytes(), "candidates.0.content")
				if msg.Get("parts.0.functionCall.args.n").Int() != 2 || msg.Get("parts.0.thoughtSignature").String() != signature {
					t.Fatalf("native function call %s", msg.Raw)
				}
				second = fmt.Sprintf(`{"tools":%s,"contents":[%s,%s,{"role":"user","parts":[{"functionResponse":{"id":"call-fixture","name":"lookup","response":{"value":3}}}]}]}`, definition, prompt, msg.Raw)
			} else {
				msg := gjson.GetBytes(reply.Body.Bytes(), "choices.0.message")
				call := msg.Get("tool_calls.0")
				if call.Get("extra_content.google.thought_signature").String() != signature {
					t.Errorf("Chat response lost the Google extension: %s", call.Raw)
				}
				if call.Get("id").String() == "" || call.Get("function.name").String() != "lookup" || gjson.Get(call.Get("function.arguments").String(), "n").Int() != 2 {
					t.Fatalf("Chat function call %s", call.Raw)
				}
				second = fmt.Sprintf(`{"model":%q,"tools":%s,"messages":[%s,%s,{"role":"tool","tool_call_id":%q,"content":"{\"value\":3}"}]}`, name, chatTools, chatUser, msg.Raw, call.Get("id").String())
			}
			reply = gatewayRequest(t, engine, "POST", wire.address(name, false), second, header, credential)
			if calls.Load() != 2 || reply.Code != 200 || gjson.GetBytes(reply.Body.Bytes(), wire.text).String() != "final" {
				t.Fatalf("second response HTTP %d: %s", reply.Code, reply.Body.String())
			}
		})
	}
	t.Run("fragmented-chat-arguments", func(t *testing.T) {
		mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			for _, delta := range []string{`{"tool_calls":[{"index":0,"id":"call-fixture","type":"function","function":{"name":"lookup","arguments":"{\"n\":"}}]}`, `{"tool_calls":[{"index":0,"function":{"arguments":"2}"}}]}`} {
				fmt.Fprintf(w, "data: "+`{"id":"tool","choices":[{"index":0,"delta":%s}]}`+"\n\n", delta)
			}
			io.WriteString(w, "data: "+`{"id":"tool","choices":[{"index":0,"delta":{},"finish_reason":"tool_calls"}]}`+"\n\ndata: [DONE]\n\n")
		}))
		t.Cleanup(mock.Close)
		createGeminiRouteGroup(t, "tool-fragments", "chat-real", mock.URL, "fixture-target", model.ProtocolOpenAIChatCompletion)
		res := gatewayRequest(t, engine, "POST", contentWires[0].address("tool-fragments", true), fmt.Sprintf(`{"tools":%s,"contents":[%s]}`, definition, prompt), "x-goog-api-key", key.APIKey)
		found := 0
		for _, line := range strings.Split(res.Body.String(), "\n") {
			data, ok := strings.CutPrefix(line, "data:")
			if !ok {
				continue
			}
			if !json.Valid([]byte(data)) {
				t.Errorf("invalid Gemini JSON frame %s", data)
				continue
			}
			for _, part := range gjson.Get(data, "candidates.0.content.parts").Array() {
				if call := part.Get("functionCall"); call.Exists() {
					found++
					if call.Get("name").String() != "lookup" || call.Get("args.n").Int() != 2 {
						t.Errorf("fragmented tool call %s", call.Raw)
					}
				}
			}
		}
		if res.Code != 200 || found != 1 {
			t.Fatalf("expected one Gemini function call: HTTP %d, %s", res.Code, res.Body.String())
		}
	})
}

func testGeminiToolWires(t *testing.T, engine *gin.Engine, key model.APIKey) {
	const history = `{"contents":[{"role":"user","parts":[{"text":"time?"}]},{"role":"model","parts":[{"functionCall":{"name":"clock"}}]},{"role":"user","parts":[{"functionResponse":{"name":"clock","response":{"hour":12}}}]}]}`
	for _, tc := range []struct {
		wire             contentWire
		callID, resultID string
	}{
		{contentWires[1], "messages.1.tool_calls.0.id", "messages.2.tool_call_id"},
		{contentWires[2], `input.#(type=="function_call").call_id`, `input.#(type=="function_call_output").call_id`},
		{contentWires[3], "messages.1.content.0.id", "messages.2.content.0.tool_use_id"},
	} {
		t.Run("history-no-ids/"+tc.wire.name, func(t *testing.T) {
			mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
				}
				id := gjson.GetBytes(body, tc.callID).String()
				if id == "" || gjson.GetBytes(body, tc.resultID).String() != id {
					t.Errorf("tool history IDs do not match: %s", body)
				}
				w.Header().Set("Content-Type", "application/json")
				io.WriteString(w, strings.ReplaceAll(tc.wire.response, "MODEL", "actual"))
			}))
			defer mock.Close()
			group := "history-no-ids-" + tc.wire.name
			createGeminiRouteGroup(t, group, "actual", mock.URL, "fixture-target", tc.wire.protocol)
			reply := gatewayRequest(t, engine, http.MethodPost, contentWires[0].address(group, false), history, "x-goog-api-key", key.APIKey)
			if reply.Code != http.StatusOK || gjson.GetBytes(reply.Body.Bytes(), contentWires[0].text).String() != "pong" {
				t.Fatalf("HTTP %d: %s", reply.Code, reply.Body)
			}
		})
	}

	const call = `{"index":0,"content":{"role":"model","parts":[{"functionCall":{"name":"clock"}}]}}`
	const finish = `{"index":0,"finishReason":"STOP"}`
	for _, tc := range []struct {
		wire                                    contentWire
		tool, args, delta, finish, expectedStop string
	}{
		{contentWires[1], `{"type":"function","function":{"name":"clock","parameters":{"type":"object","properties":{}}}}`,
			"choices.0.message.tool_calls.0.function.arguments", "choices.0.delta.tool_calls.0.function.arguments", "choices.0.finish_reason", "tool_calls"},
		{contentWires[3], `{"name":"clock","input_schema":{"type":"object","properties":{}}}`,
			"content.0.input", "delta.partial_json", "delta.stop_reason", "tool_use"},
	} {
		t.Run("no-argument-call/"+tc.wire.name, func(t *testing.T) {
			mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("alt") == "sse" {
					w.Header().Set("Content-Type", "text/event-stream")
					for _, candidate := range []string{call, finish} {
						fmt.Fprintf(w, "data: "+`{"candidates":[%s]}`+"\n\n", candidate)
					}
					io.WriteString(w, "data: "+`{"usageMetadata":{"totalTokenCount":8}}`+"\n\n")
					return
				}
				w.Header().Set("Content-Type", "application/json")
				fmt.Fprintf(w, `{"candidates":[%s,"finishReason":"STOP"}]}`, strings.TrimSuffix(call, "}"))
			}))
			defer mock.Close()
			group := "no-argument-call-" + tc.wire.name
			createGeminiRouteGroup(t, group, "actual", mock.URL, "fixture-target", model.ProtocolGeminiContents)
			base := strings.TrimSuffix(strings.ReplaceAll(tc.wire.request, "MODEL", group), "}") + `,"tools":[` + tc.tool + "]"
			send := func(body string) *httptest.ResponseRecorder {
				return gatewayRequest(t, engine, http.MethodPost, tc.wire.path, body, "Authorization", "Bearer "+key.APIKey)
			}
			reply := send(base + "}")
			args := gjson.GetBytes(reply.Body.Bytes(), tc.args)
			if reply.Code != http.StatusOK || args.String() != "{}" || args.IsObject() != (tc.wire.name == "messages") {
				t.Errorf("HTTP %d: zero-argument call = %s", reply.Code, reply.Body)
			}
			reply = send(base + `,"stream":true}`)
			var arguments, reason strings.Builder
			for _, line := range strings.Split(reply.Body.String(), "\n") {
				if data, ok := strings.CutPrefix(line, "data:"); ok {
					arguments.WriteString(gjson.Get(data, tc.delta).String())
					reason.WriteString(gjson.Get(data, tc.finish).String())
				}
			}
			if reply.Code != http.StatusOK || arguments.String() != "{}" || reason.String() != tc.expectedStop {
				t.Errorf("HTTP %d: streamed arguments = %q, finish reason = %q", reply.Code, arguments.String(), reason.String())
			}
		})
	}
}
