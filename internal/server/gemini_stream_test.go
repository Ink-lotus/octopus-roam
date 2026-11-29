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
	"github.com/Ink-lotus/octopus-roam/internal/relay"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

func testGeminiStreamBoundaries(t *testing.T, engine *gin.Engine, key model.APIKey) {
	wire := contentWires[0]
	const output = `{"candidates":[{"index":0,"content":{"parts":[{"text":"first-fragment"}]}}]}`
	const second = `{"candidates":[{"index":1,"content":{"parts":[{"text":"second-fragment"}]}}]}`
	const finish = `{"candidates":[{"index":0,"finishReason":"STOP"}]}`
	const failure = `{"error":{"code":429,"status":"RESOURCE_EXHAUSTED","message":"fixture limit"}}`
	const usage = `{"usageMetadata":{"promptTokenCount":3,"candidatesTokenCount":5,"totalTokenCount":8}}`
	t.Run("chat-blocked-prompt", func(t *testing.T) {
		const group = "chat-blocked-prompt"
		const blocked = `{"promptFeedback":{"blockReason":"SAFETY"}}`
		var calls atomic.Int32
		mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			if r.URL.Query().Get("alt") == "sse" {
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprintf(w, "data: %s\n\ndata: %s\n\n", blocked, usage)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, strings.TrimSuffix(blocked, "}")+","+strings.TrimPrefix(usage, "{"))
		}))
		defer mock.Close()
		createGeminiRouteGroup(t, group, "actual", mock.URL, "fixture-target", model.ProtocolGeminiContents)
		chat := contentWires[1]
		for _, stream := range []bool{false, true} {
			before, sent := op.StatsAPIKeyGet(key.ID), calls.Load()
			body := strings.ReplaceAll(chat.request, "MODEL", group)
			if stream {
				body = strings.TrimSuffix(body, "}") + `,"stream":true}`
			}
			res := gatewayRequest(t, engine, "POST", chat.path, body, "Authorization", "Bearer "+key.APIKey)
			var reasons []string
			check := func(data string) {
				if reason := gjson.Get(data, "choices.0.finish_reason").String(); reason != "" {
					reasons = append(reasons, reason)
				}
			}
			if stream {
				for _, line := range strings.Split(res.Body.String(), "\n") {
					if data, ok := strings.CutPrefix(line, "data:"); ok {
						check(data)
					}
				}
			} else {
				check(res.Body.String())
			}
			after := op.StatsAPIKeyGet(key.ID)
			if res.Code != 200 || calls.Load()-sent != 1 || len(reasons) != 1 || reasons[0] != "content_filter" ||
				after.RequestSuccess-before.RequestSuccess != 1 || after.InputToken-before.InputToken != 3 || after.OutputToken-before.OutputToken != 5 {
				t.Errorf("stream=%v HTTP=%d sends=%d reasons=%v tokens=%d/%d", stream, res.Code, calls.Load()-sent, reasons, after.InputToken-before.InputToken, after.OutputToken-before.OutputToken)
			}
		}
	})
	for _, tc := range []struct {
		name    string
		events  []string
		status  int
		success bool
	}{
		{"metadata-eof", []string{usage}, 503, false},
		{"early-error", []string{usage, failure}, 503, false},
		{"late-eof", []string{output}, 200, false},
		{"late-error", []string{output, finish, failure}, 200, false},
		{"missing-candidate-finish", []string{output, second, finish, usage}, 200, false},
		{"all-candidates-finish", []string{output, second, finish, `{"candidates":[{"index":1,"finishReason":"MAX_TOKENS"}]}`, usage}, 200, true},
		{"blocked", []string{`{"promptFeedback":{"blockReason":"SAFETY"}}`, usage}, 200, true},
	} {
		for _, client := range []contentWire{wire, contentWires[1]} {
			t.Run(tc.name+"/"+client.name, func(t *testing.T) {
				name := "boundary-" + tc.name + "-" + client.name
				var calls atomic.Int32
				mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					calls.Add(1)
					w.Header().Set("Content-Type", "text/event-stream")
					for _, event := range tc.events {
						fmt.Fprintf(w, "data: %s\n\n", event)
					}
				}))
				t.Cleanup(mock.Close)
				createGeminiRouteGroup(t, name, "actual", mock.URL, "fixture-target", model.ProtocolGeminiContents)
				before := op.StatsAPIKeyGet(key.ID)
				body, header, credential := client.request, "x-goog-api-key", key.APIKey
				if client.protocol == model.ProtocolOpenAIChatCompletion {
					body = strings.TrimSuffix(strings.ReplaceAll(body, "MODEL", name), "}") + `,"stream":true}`
					header, credential = "Authorization", "Bearer "+key.APIKey
				}
				res := gatewayRequest(t, engine, "POST", client.address(name, true), body, header, credential)
				after := op.StatsAPIKeyGet(key.ID)
				if calls.Load() != 1 || res.Code != tc.status || (after.RequestSuccess-before.RequestSuccess == 1) != tc.success || (after.RequestFailed-before.RequestFailed == 1) == tc.success {
					t.Errorf("calls=%d HTTP=%d success=%d failed=%d", calls.Load(), res.Code, after.RequestSuccess-before.RequestSuccess, after.RequestFailed-before.RequestFailed)
				}
				if tc.events[0] == output && strings.Count(res.Body.String(), "first-fragment") != 1 {
					t.Error("committed output was duplicated or lost")
				}
				if strings.Contains(tc.name, "candidate") && strings.Count(res.Body.String(), "second-fragment") != 1 {
					t.Error("second candidate was duplicated or lost")
				}
				if tc.name == "blocked" && client.protocol == model.ProtocolGeminiContents && !strings.Contains(res.Body.String(), `"blockReason":"SAFETY"`) {
					t.Error("native blocked response lost promptFeedback")
				}
				if tc.success && (after.InputToken-before.InputToken != 3 || after.OutputToken-before.OutputToken != 5) {
					t.Error("tail usage not settled")
				}
			})
		}
	}
	for _, mode := range []string{"error", "timeout"} {
		t.Run("reroute-"+mode, func(t *testing.T) {
			var first, spare atomic.Int32
			start := func(name string, handler http.HandlerFunc) int {
				mock := httptest.NewServer(handler)
				t.Cleanup(mock.Close)
				return createGeminiRouteGrant(t, mode+"-"+name, name, mock.URL, "fixture-target", model.ProtocolGeminiContents)
			}
			a := start("primary", func(w http.ResponseWriter, r *http.Request) {
				first.Add(1)
				if r.URL.Path != "/v1beta/models/primary:streamGenerateContent" {
					t.Error("wrong primary model")
				}
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprintf(w, "data: %s\n\n", usage)
				w.(http.Flusher).Flush()
				if mode == "timeout" {
					<-r.Context().Done()
					return
				}
				fmt.Fprintf(w, "data: %s\n\n", failure)
			})
			b := start("spare", func(w http.ResponseWriter, r *http.Request) {
				spare.Add(1)
				if r.URL.Path != "/v1beta/models/spare:streamGenerateContent" {
					t.Error("wrong spare model")
				}
				w.Header().Set("Content-Type", "text/event-stream")
				for _, e := range []string{output, finish, usage} {
					fmt.Fprintf(w, "data: %s\n\n", e)
				}
			})
			config := model.DefaultGroupRelayConfig()
			config.MemberMaxAttempts, config.MemberStreamFirstEventTimeoutSeconds = 1, 1
			group, err := op.GroupCreate(&model.GroupCreateRequest{Name: "reroute-" + mode, Mode: model.GroupModeFailover, RelayConfig: config, Items: []model.GroupItemInput{{ChannelGrantID: a}, {ChannelGrantID: b}}}, t.Context())
			if err != nil {
				t.Fatal(err)
			}
			registerGeminiTestGroup(t, group)
			res := gatewayRequest(t, engine, "POST", wire.address(group.Name, true), wire.request, "x-goog-api-key", key.APIKey)
			if res.Code != 200 || strings.Count(res.Body.String(), "first-fragment") != 1 || strings.Contains(res.Body.String(), "fixture limit") || first.Load() != 1 || spare.Load() != 1 {
				t.Fatalf("reroute HTTP %d calls %d/%d: %s", res.Code, first.Load(), spare.Load(), res.Body.String())
			}
			for i, item := range group.Items {
				channel, err := op.ChannelGet(item.ChannelID)
				if err != nil || (i == 0 && channel.RequestFailed != 1) || (i == 1 && channel.RequestSuccess != 1) {
					t.Errorf("incorrect per-target accounting for %s", item.ModelName)
				}
			}
		})
	}
	t.Run("cancel", func(t *testing.T) {
		started := make(chan struct{})
		mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "data: {}\n\n")
			w.(http.Flusher).Flush()
			close(started)
			<-r.Context().Done()
		}))
		t.Cleanup(mock.Close)
		const name = "gemini-cancel"
		createGeminiRouteGroup(t, name, "actual", mock.URL, "fixture-target", model.ProtocolGeminiContents)
		group, err := op.GroupGetByName(name)
		if err != nil {
			t.Fatal(err)
		}
		id := group.Items[0].ChannelID
		channel, err := op.ChannelDetailGet(id)
		if err != nil {
			t.Fatal(err)
		}
		channel.MaxConcurrency = 1
		if _, err := op.ChannelUpdate(&channel, t.Context()); err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		req := httptest.NewRequestWithContext(ctx, "POST", wire.address(name, true), strings.NewReader(wire.request))
		req.Header.Set("x-goog-api-key", key.APIKey)
		req.Header.Set("Content-Type", "application/json")
		done := make(chan struct{})
		go func() { defer close(done); engine.ServeHTTP(httptest.NewRecorder(), req) }()
		select {
		case <-started:
		case <-ctx.Done():
			t.Fatal("upstream did not start")
		}
		if relay.ChannelConcurrencyStats(id).Active != 1 {
			t.Error("no occupied slot during stream")
		}
		cancel()
		select {
		case <-done:
		case <-time.After(3 * time.Second):
			t.Fatal("canceled request did not finish")
		}
		if relay.ChannelConcurrencyStats(id).Active != 0 {
			t.Error("canceled stream retained its slot")
		}
	})
}
