package server

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Ink-lotus/octopus-roam/internal/db"
	"github.com/Ink-lotus/octopus-roam/internal/model"
	"github.com/Ink-lotus/octopus-roam/internal/op"
	"github.com/Ink-lotus/octopus-roam/internal/relay"
	"github.com/Ink-lotus/octopus-roam/internal/server/router"
	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

// RegisterAll consumes the route registry, including when go test repeats a test.
var registeredGateway = sync.OnceValues(func() (*gin.Engine, error) {
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	return engine, router.RegisterAll(engine)
})

func TestGeminiContentRoutes(t *testing.T) {
	if err := db.InitDB("sqlite", filepath.Join(t.TempDir(), "gateway.db"), false); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	if err := op.InitCache(); err != nil {
		t.Fatal(err)
	}
	engine, err := registeredGateway()
	if err != nil {
		t.Fatal(err)
	}
	const gemini = model.ProtocolGeminiContents
	const chat = model.ProtocolOpenAIChatCompletion
	const gatewayKey = "fixture-gateway-credential"
	const channelKey = "fixture-channel-credential"
	key := model.APIKey{Name: "client", APIKey: gatewayKey, Enabled: true}
	if err := op.APIKeyCreate(&key, t.Context()); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name           string
		client, target model.Protocol
	}{
		{"gemini-to-chat", gemini, chat},
		{"chat-to-gemini", chat, gemini},
		{"gemini-to-gemini", gemini, gemini},
	} {
		t.Run(tc.name, func(t *testing.T) {
			groupName := "group-" + tc.name
			realModel := "model-" + tc.name
			var calls atomic.Int32
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Error(err)
					return
				}
				if r.Method != http.MethodPost || r.URL.RawQuery != "" {
					t.Error("unexpected upstream method or query")
				}
				w.Header().Set("Content-Type", "application/json")
				if tc.target == chat {
					if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer "+channelKey || r.Header.Get("x-goog-api-key") != "" {
						t.Error("Chat upstream received an incorrect path or credential")
					}
					if gjson.GetBytes(body, "model").String() != realModel || gjson.GetBytes(body, "messages.0.content").String() != "ping" {
						t.Error("Chat upstream did not receive the real model and user message")
					}
					fmt.Fprintf(w, `{"id":"chatcmpl-fixture","object":"chat.completion","created":1,"model":%q,"choices":[{"index":0,"message":{"role":"assistant","content":"pong"},"finish_reason":"stop"}]}`, realModel)
					return
				}
				if r.URL.Path != "/v1beta/models/"+realModel+":generateContent" || r.Header.Get("x-goog-api-key") != channelKey || r.Header.Get("Authorization") != "" {
					t.Error("Gemini upstream received an incorrect path or credential")
				}
				if gjson.GetBytes(body, "model").Exists() || gjson.GetBytes(body, "contents.0.parts.0.text").String() != "ping" {
					t.Error("Gemini upstream did not receive a native content request")
				}
				if tc.client == gemini && gjson.GetBytes(body, "cachedContent").String() != "cachedContents/fixture" {
					t.Error("Gemini passthrough lost cachedContent")
				}
				fmt.Fprintf(w, `{"modelVersion":%q,"candidates":[{"index":0,"content":{"role":"model","parts":[{"text":"pong"}]},"finishReason":"STOP"}]}`, realModel)
			}))
			t.Cleanup(upstream.Close)
			createGeminiRouteGroup(t, groupName, realModel, upstream.URL, channelKey, tc.target)

			path := "/v1beta/models/" + groupName + ":generateContent"
			body := `{"contents":[{"role":"user","parts":[{"text":"ping"}]}],"cachedContent":"cachedContents/fixture"}`
			responseText := "candidates.0.content.parts.0.text"
			if tc.client == chat {
				path = "/v1/chat/completions"
				body = fmt.Sprintf(`{"model":%q,"messages":[{"role":"user","content":"ping"}]}`, groupName)
				responseText = "choices.0.message.content"
			} else if tc.target == gemini {
				path += "?key=" + gatewayKey
			}
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			req := httptest.NewRequestWithContext(ctx, http.MethodPost, path, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			if tc.client == chat {
				req.Header.Set("Authorization", "Bearer "+gatewayKey)
			} else if tc.target == chat {
				req.Header.Set("x-goog-api-key", gatewayKey)
			}
			res := httptest.NewRecorder()
			engine.ServeHTTP(res, req)
			if res.Code != http.StatusOK || gjson.GetBytes(res.Body.Bytes(), responseText).String() != "pong" || calls.Load() != 1 {
				t.Errorf("gateway returned HTTP %d with text %q and %d upstream calls", res.Code, gjson.GetBytes(res.Body.Bytes(), responseText).String(), calls.Load())
			}
		})
	}
	t.Run("matrix", func(t *testing.T) { testGeminiMatrix(t, engine, key) })
	t.Run("gateway-key", func(t *testing.T) { testGeminiKeys(t, engine) })
	t.Run("tools", func(t *testing.T) { testGeminiTools(t, engine, key) })
	t.Run("stream-boundaries", func(t *testing.T) { testGeminiStreamBoundaries(t, engine, key) })
}

func createGeminiRouteGroup(t *testing.T, groupName, realModel, baseURL, key string, protocol model.Protocol) {
	t.Helper()
	grant := createGeminiRouteGrant(t, groupName, realModel, baseURL, key, protocol)
	config := model.DefaultGroupRelayConfig()
	config.ManualMaxAttempts = 1
	group, err := op.GroupCreate(&model.GroupCreateRequest{
		Name: groupName, Mode: model.GroupModeManual, RelayConfig: config,
		Items: []model.GroupItemInput{{ChannelGrantID: grant}},
	}, t.Context())
	if err != nil {
		t.Fatal(err)
	}
	active := group.Items[0].ID
	group, err = op.GroupUpdate(group.ID, &model.GroupUpdateRequest{ActiveItemID: &active}, t.Context())
	if err != nil {
		t.Fatal(err)
	}
	registerGeminiTestGroup(t, group)
}

func registerGeminiTestGroup(t *testing.T, group *model.Group) {
	t.Helper()
	// Each isolated database starts its group IDs over. Install this fixture's
	// config in the process-wide relay just as the group HTTP handlers do.
	relay.ResetRouteStateForGroup(*group)
	t.Cleanup(func() { relay.ResetRouteState(group.ID) })
}

func createGeminiRouteGrant(t *testing.T, groupName, realModel, baseURL, key string, protocol model.Protocol) int {
	t.Helper()
	channel, err := op.ChannelCreate(&model.ChannelDetail{
		ChannelConfig: model.ChannelConfig{Name: groupName, Enabled: true, BaseURL: baseURL, AllowedProtocols: protocol},
		Keys:          []model.ChannelKeyConfig{{Name: "upstream", Enabled: true, Key: key}},
		Models:        []string{realModel},
		Grants:        []model.ChannelGrantConfig{{ModelName: realModel, KeyName: "upstream", Protocols: protocol}},
	}, t.Context())
	if err != nil {
		t.Fatalf("create channel: %v", err)
	}
	for _, grant := range op.ChannelGrantCandidates() {
		if grant.ChannelID != channel.ID || grant.ModelName != realModel {
			continue
		}
		return grant.ID
	}
	t.Fatal("channel did not produce the expected model grant")
	return 0
}
