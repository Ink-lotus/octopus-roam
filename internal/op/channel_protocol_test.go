package op

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/Ink-lotus/octopus-roam/internal/db"
	"github.com/Ink-lotus/octopus-roam/internal/model"
)

func TestChannelV1PathsAcrossProbeSaveAndRefresh(t *testing.T) {
	requests := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"fixture-model"}]}`))
	}))
	defer server.Close()
	config := model.ChannelConfig{
		Name: t.Name(), BaseURL: server.URL + "/proxy/v1/", AllowedProtocols: model.ProtocolOpenAIChatCompletion,
		OpenAIChatCompletionPath: "/v1/chat/completions", AnthropicMessagePath: "/custom/v1/messages",
	}
	// A draft API request without a stored path policy uses the new-channel rule.
	var draft model.ChannelFetchModelRequest
	if err := json.Unmarshal([]byte(fmt.Sprintf(`{"channel":{"base_url":%q,"allowed_protocols":2},"key":"fixture"}`, config.BaseURL)), &draft); err != nil {
		t.Fatal(err)
	}
	if probe, err := ChannelFetchModelsWithClient(t.Context(), draft.Channel, draft.Key, server.Client()); err != nil || probe.OpenAIError != "" {
		t.Fatalf("draft probe failed: %+v, %v", probe, err)
	}
	created, err := ChannelCreate(&model.ChannelDetail{ChannelConfig: config, Keys: []model.ChannelKeyConfig{{Name: "key", Key: "fixture", Enabled: true}}}, t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ChannelDel(created.ID, context.Background()) })
	result, err := RefreshChannelModelsWithClient(t.Context(), created.ID, model.ChannelModelRefreshOptions{}, server.Client())
	if err != nil || !result.Success || len(requests) != 2 {
		t.Fatalf("saved refresh: calls=%d success=%t err=%v", len(requests), result.Success, err)
	}
	if before, after := <-requests, <-requests; before != "/proxy/v1/models" || after != before {
		t.Fatalf("model discovery paths: before=%q after=%q", before, after)
	}
	if !created.MergeV1Path || created.OpenAIChatCompletionPath != config.OpenAIChatCompletionPath || created.AnthropicMessagePath != config.AnthropicMessagePath {
		t.Fatal("save did not preserve the source endpoints")
	}
	exported, err := DBExportAll(t.Context())
	if err != nil || exported.Version != dbDumpChannelPathVersion {
		t.Fatalf("export with merged paths: %v", err)
	}
	rows := categoryFixtureRows(exported.Channels, func(c model.Channel) bool { return c.ID == created.ID })
	if len(rows) != 1 || !rows[0].MergeV1Path {
		t.Fatal("export lost the channel path policy")
	}
	if err := ChannelDel(created.ID, t.Context()); err != nil {
		t.Fatal(err)
	}
	dump := &model.DBDump{Product: dumpProduct, Version: dbDumpCooldownVersion, Channels: rows}
	if _, err := DBImportIncremental(t.Context(), dump); err == nil || !strings.Contains(err.Error(), "merge_v1_path") {
		t.Fatalf("older backup accepted new path semantics: %v", err)
	}
	dump.Version = exported.Version
	if _, err := DBImportIncremental(t.Context(), dump); err != nil {
		t.Fatal(err)
	}
	restored, err := ChannelDetailGet(created.ID)
	if err != nil || !restored.MergeV1Path || restored.ModelsURL(model.ProtocolOpenAIChatCompletion) != server.URL+"/proxy/v1/models" {
		t.Fatalf("restored channel lost its models target: %v", err)
	}
}

func TestLegacyChannelV1PathsSurviveEdits(t *testing.T) {
	const id = 980175
	config := model.ChannelConfig{
		Name: t.Name(), BaseURL: "https://fixture.invalid/proxy/v1",
		OpenAIResponsePath: "/v1/custom/responses", AnthropicMessagePath: "/vendor/messages",
	}
	if _, err := DBImportIncremental(t.Context(), &model.DBDump{
		Product: dumpProduct, Version: 1006, Channels: []model.Channel{{ID: id, ChannelConfig: config}},
	}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ChannelDel(id, context.Background()) })
	detail, err := ChannelDetailGet(id)
	if err != nil {
		t.Fatal(err)
	}
	detail.Name += "-renamed"
	detail.AllowedProtocols = model.ProtocolOpenAIChatCompletion
	detail.BaseURL += "/"
	detail.MergeV1Path = true // Saving an unrelated edit must respect the persisted policy.
	for _, tc := range []struct{ base, want string }{
		{detail.BaseURL, "/proxy/v1/v1/custom/responses"},
		{"https://fixture.invalid/another/v1/", "/another/v1/custom/responses"},
		{"https://fixture.invalid/proxy", "/proxy/v1/custom/responses"},
		{config.BaseURL, "/proxy/v1/custom/responses"},
	} {
		detail.BaseURL = tc.base
		if _, err := ChannelUpdate(&detail, t.Context()); err != nil {
			t.Fatal(err)
		}
		detail, err = ChannelDetailGet(id)
		if err != nil {
			t.Fatal(err)
		}
		base, endpoint := detail.Endpoint(model.ProtocolOpenAIResponse)
		if strings.TrimRight(base, "/")+endpoint != "https://fixture.invalid"+tc.want ||
			detail.OpenAIResponsePath != config.OpenAIResponsePath || detail.AnthropicMessagePath != config.AnthropicMessagePath {
			t.Fatalf("reopened URL=%q + %q, want %s with original endpoints", base, endpoint, tc.want)
		}
	}
}

func TestChannelAllowedProtocolsApplyToGrantsAndGroups(t *testing.T) {
	name := fmt.Sprintf("%s-%d", t.Name(), channelRefreshFixtureID.Add(1))
	detail, err := ChannelCreate(&model.ChannelDetail{
		ChannelConfig: model.ChannelConfig{
			Name:    name,
			BaseURL: "http://127.0.0.1",
			Enabled: true,
		},
		Keys:   []model.ChannelKeyConfig{{Name: "key", Key: "secret", Enabled: true}},
		Models: []string{"model"},
		Grants: []model.ChannelGrantConfig{{ModelName: "model", KeyName: "key", Protocols: model.ProtocolAll}},
	}, t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var grantID int
	for _, grant := range channelGrantCache.GetAll() {
		if grant.ChannelModel != nil {
			continue
		}
		channelModel, ok := channelModelCache.Get(grant.ChannelModelID)
		if !ok || channelModel.ChannelID != detail.ID {
			continue
		}
		grantID = grant.ID
		break
	}
	if grantID == 0 {
		t.Fatal("grant not found")
	}
	group, err := GroupCreate(&model.GroupCreateRequest{
		Name:  name + "-group",
		Items: []model.GroupItemInput{{ChannelGrantID: grantID}},
	}, t.Context())
	if err != nil {
		t.Fatal(err)
	}

	detail.AllowedProtocols = model.ProtocolOpenAIResponse
	updated, err := ChannelUpdate(detail, t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Grants) != 1 || updated.Grants[0].Protocols != model.ProtocolOpenAIResponse {
		t.Fatalf("updated grants = %+v", updated.Grants)
	}
	candidates := ChannelGrantCandidates()
	var candidate *model.ChannelGrantCandidate
	for i := range candidates {
		if candidates[i].ID == grantID {
			candidate = &candidates[i]
			break
		}
	}
	if candidate == nil || candidate.Protocols != model.ProtocolOpenAIResponse {
		t.Fatalf("candidate = %+v", candidate)
	}
	snapshot, err := GroupGet(group.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Items) != 1 || snapshot.Items[0].Protocols != model.ProtocolOpenAIResponse || !snapshot.Items[0].Available {
		t.Fatalf("group snapshot = %+v", snapshot.Items)
	}

	detail.AllowedProtocols = model.ProtocolAnthropicMessage
	detail.Grants[0].Protocols = model.ProtocolOpenAIResponse
	updated, err = ChannelUpdate(detail, t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Grants) != 0 {
		t.Fatalf("disabled grant was retained: %+v", updated.Grants)
	}
	if _, err := ChannelGrantGet(grantID); err == nil {
		t.Fatal("disabled grant remains usable")
	}
	snapshot, err = GroupGet(group.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(snapshot.Items) != 0 || snapshot.ActiveItemID != 0 {
		t.Fatalf("group member was not removed with disabled grant: %+v", snapshot)
	}
}

func TestLegacyChannelAllowedProtocolsDefaultToAll(t *testing.T) {
	name := fmt.Sprintf("%s-%d", t.Name(), channelRefreshFixtureID.Add(1))
	if _, err := DBImportIncremental(t.Context(), &model.DBDump{
		Version: 5,
		Channels: []model.Channel{{
			ID: 900000 + int(channelRefreshFixtureID.Load()),
			ChannelConfig: model.ChannelConfig{
				Name:    name,
				BaseURL: "http://127.0.0.1",
			},
		}},
	}); err != nil {
		t.Fatal(err)
	}
	var channel model.Channel
	if err := db.GetDB().Where("name = ?", name).First(&channel).Error; err != nil {
		t.Fatal(err)
	}
	if channel.AllowedProtocols != model.ProtocolLegacy {
		t.Fatalf("legacy channel allowed protocols = %d, want %d", channel.AllowedProtocols, model.ProtocolLegacy)
	}
}

func TestRefreshChatOnlyChannelUsesOpenAIModelList(t *testing.T) {
	server := newModelListServer(t, func(_ string, anthropic bool) (int, string) {
		if anthropic {
			return http.StatusUnauthorized, `{"error":"unsupported endpoint"}`
		}
		return http.StatusOK, `{"data":[{"id":"chat-model"}]}`
	})
	name := fmt.Sprintf("%s-%d", t.Name(), channelRefreshFixtureID.Add(1))
	detail, err := ChannelCreate(&model.ChannelDetail{
		ChannelConfig: model.ChannelConfig{
			Name:             name,
			BaseURL:          server.URL,
			AllowedProtocols: model.ProtocolOpenAIChatCompletion,
		},
		Keys:   []model.ChannelKeyConfig{{Name: "key", Key: "secret", Enabled: true}},
		Models: []string{"old-model"},
		Grants: []model.ChannelGrantConfig{{ModelName: "old-model", KeyName: "key", Protocols: model.ProtocolOpenAIChatCompletion}},
	}, t.Context())
	if err != nil {
		t.Fatal(err)
	}
	result, err := RefreshChannelModelsWithClient(t.Context(), detail.ID, model.ChannelModelRefreshOptions{}, newRefreshHTTPClient(t))
	if err != nil || !result.Success {
		t.Fatalf("chat-only refresh failed: result=%+v err=%v", result, err)
	}
	updated, err := ChannelDetailGet(detail.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(updated.Models) != 1 || updated.Models[0] != "chat-model" || len(updated.Grants) != 1 || updated.Grants[0].Protocols != model.ProtocolOpenAIChatCompletion {
		t.Fatalf("chat-only refresh result = %+v", updated)
	}
}

func TestRefreshChatOnlyChannelUsesChatPathForModelList(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/custom/v1/models" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"chat-path-model"}]}`))
	}))
	defer server.Close()

	detail, err := ChannelCreate(&model.ChannelDetail{
		ChannelConfig: model.ChannelConfig{
			Name:                     fmt.Sprintf("%s-%d", t.Name(), channelRefreshFixtureID.Add(1)),
			BaseURL:                  server.URL,
			AllowedProtocols:         model.ProtocolOpenAIChatCompletion,
			OpenAIChatCompletionPath: "/custom/v1/chat/completions",
			OpenAIResponsePath:       "/v1/responses",
		},
		Keys: []model.ChannelKeyConfig{{Name: "key", Key: "secret", Enabled: true}},
	}, t.Context())
	if err != nil {
		t.Fatal(err)
	}

	result, err := RefreshChannelModelsWithClient(t.Context(), detail.ID, model.ChannelModelRefreshOptions{}, newRefreshHTTPClient(t))
	if err != nil || !result.Success || result.ZeroModels {
		t.Fatalf("chat-only custom path refresh = %+v, err = %v", result, err)
	}
	updated, err := ChannelDetailGet(detail.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(updated.Models, []string{"chat-path-model"}) {
		t.Fatalf("chat-only custom path models = %v", updated.Models)
	}
}
