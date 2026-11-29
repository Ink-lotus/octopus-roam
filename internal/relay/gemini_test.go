package relay

import (
	"maps"
	"slices"
	"testing"

	"github.com/Ink-lotus/octopus-roam/internal/model"
	"github.com/looplj/axonhub/llm"
	"github.com/looplj/axonhub/llm/httpclient"
	"github.com/looplj/axonhub/llm/streams"
)

func TestGeminiToolHistoryIDs(t *testing.T) {
	const history = `{"contents":[
		{"role":"model","parts":[
			{"functionCall":{"name":"lookup","args":{"n":1}}},
			{"functionCall":{"name":"lookup","id":"call_gemini_1","args":{"n":2}}},
			{"functionCall":{"name":"clock","id":"clock-call"}},
			{"functionCall":{"name":"lookup","args":{"n":3}}}
		]},
		{"role":"user","parts":[
			{"functionResponse":{"name":"clock","response":{"v":0}}},
			{"functionResponse":{"name":"lookup","response":{"v":1}}},
			{"functionResponse":{"name":"lookup","response":{"v":3}}},
			{"functionResponse":{"name":"lookup","id":"call_gemini_1","response":{"v":2}}}
		]},
		{"role":"model","parts":[{"functionCall":{"name":"lookup"}}]},
		{"role":"user","parts":[{"functionResponse":{"name":"lookup","id":"from-result","response":{"v":4}}}]},
		{"role":"model","parts":[{"functionCall":{"name":"lookup"}}]},
		{"role":"user","parts":[{"functionResponse":{"name":"lookup","response":{"v":5}}}]}
	]}`
	raw := &httpclient.Request{Path: "/v1beta/models/fixture:generateContent", Body: []byte(history)}
	inbound, _ := inboundForFormat(llm.APIFormatGeminiContents)
	var previous []string
	for range 2 {
		request, err := inbound.TransformRequest(t.Context(), raw)
		if err != nil {
			t.Fatal(err)
		}
		var calls, results []string
		seen := make(map[string]bool)
		for _, msg := range request.Messages {
			for _, call := range msg.ToolCalls {
				if call.ID == "" || seen[call.ID] {
					t.Fatalf("empty or repeated ID for %s: %q", call.Function.Name, call.ID)
				}
				seen[call.ID] = true
				calls = append(calls, call.ID)
			}
			if msg.ToolCallID != nil {
				results = append(results, *msg.ToolCallID)
			}
		}
		if len(calls) != 6 || calls[1] != "call_gemini_1" || calls[2] != "clock-call" || calls[4] != "from-result" {
			t.Fatalf("explicit IDs changed: %v", calls)
		}
		if want := []string{calls[2], calls[0], calls[3], calls[1], calls[4], calls[5]}; !slices.Equal(results, want) {
			t.Fatalf("result IDs = %v, want %v", results, want)
		}
		if previous != nil && !slices.Equal(calls, previous) {
			t.Fatalf("same history produced different IDs: %v / %v", previous, calls)
		}
		previous = calls
	}
	if string(raw.Body) != history {
		t.Fatal("conversion modified the original Gemini history")
	}
}

func TestGeminiToolArgumentsAndStreamFinish(t *testing.T) {
	channel := model.Channel{ChannelConfig: model.ChannelConfig{BaseURL: "http://example.invalid", AllowedProtocols: model.ProtocolGeminiContents}}
	outbound, _, _, err := buildOutbound(channel, model.ChannelGrant{Protocols: model.ProtocolGeminiContents},
		model.ChannelKey{ChannelKeyConfig: model.ChannelKeyConfig{Key: "fixture"}}, model.ProtocolOpenAIChatCompletion)
	if err != nil {
		t.Fatal(err)
	}
	const content = `{"role":"model","parts":[{"functionCall":{"name":"clock"}},{"functionCall":{"name":"lookup","args":{"n":2}}}]}`
	const ordinary = `{"candidates":[{"index":7,"content":` + content + `,"finishReason":"STOP"}]}`
	response, err := outbound.TransformResponse(t.Context(), &httpclient.Response{StatusCode: 200, Body: []byte(ordinary)})
	if err != nil {
		t.Fatal(err)
	}
	checkArguments := func(t *testing.T, msg *llm.Message) {
		t.Helper()
		if msg == nil || len(msg.ToolCalls) != 2 || msg.ToolCalls[0].Function.Arguments != "{}" || msg.ToolCalls[1].Function.Arguments != `{"n":2}` {
			t.Fatalf("incorrect converted tool arguments: %+v", msg)
		}
	}
	checkArguments(t, response.Choices[0].Message)

	for _, tc := range []struct{ reason, want string }{
		{"STOP", "tool_calls"},
		{"MAX_TOKENS", "length"},
		{"SAFETY", "content_filter"},
		{"OTHER", "stop"},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			// Candidate 7 calls tools. Candidate 2 only emits text. They
			// finish together, in the reverse order, followed by usage.
			wire := compatSSE(
				`{"candidates":[{"index":7,"content":`+content+`},{"index":2,"content":{"parts":[{"text":"ok"}]}}]}`,
				`{"candidates":[{"index":2,"finishReason":"STOP"},{"index":7,"finishReason":"`+tc.reason+`"}]}`,
				`{"usageMetadata":{"promptTokenCount":3,"candidatesTokenCount":5,"totalTokenCount":8}}`,
			)
			stream, err := outbound.TransformStream(t.Context(), &httpclient.Request{}, streams.SliceStream(compatEvents(t, wire)))
			if err != nil {
				t.Fatal(err)
			}
			defer stream.Close()
			finishes := make(map[int]string)
			var toolFrames, usageFrames int
			for stream.Next() {
				resp := stream.Current()
				for _, choice := range resp.Choices {
					if choice.Delta != nil && len(choice.Delta.ToolCalls) > 0 {
						checkArguments(t, choice.Delta)
						toolFrames++
					}
					if choice.FinishReason != nil {
						finishes[choice.Index] = *choice.FinishReason
					}
				}
				if resp.Usage != nil && resp.Usage.TotalTokens == 8 {
					usageFrames++
				}
			}
			if err := stream.Err(); err != nil {
				t.Fatal(err)
			}
			if toolFrames != 1 || usageFrames != 1 || !maps.Equal(finishes, map[int]string{2: "stop", 7: tc.want}) {
				t.Errorf("tool frames = %d, usage frames = %d, finish reasons = %v", toolFrames, usageFrames, finishes)
			}
		})
	}
}
