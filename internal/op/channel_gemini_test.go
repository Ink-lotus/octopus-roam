package op

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"sync/atomic"
	"testing"

	"github.com/Ink-lotus/octopus-roam/internal/model"
)

func TestGeminiPagedDiscoveryAndRefresh(t *testing.T) {
	var failPage atomic.Bool
	var pageCalls atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("x-goog-api-key") == "" {
			io.WriteString(w, `{"data":[{"id":"mixed"},{"id":"manual"}]}`)
			return
		}
		pageCalls.Add(1)
		if r.URL.Path != "/prefix/v1/models" || r.Header.Get("x-goog-api-key") != "fixture-target" || r.URL.Query().Get("tenant") != "fixture" || r.URL.Query().Has("key") {
			t.Error("wrong Gemini catalog endpoint or credential")
		}
		if r.URL.Query().Get("pageToken") == "" {
			io.WriteString(w, `{"models":[{"name":"models/mixed","supportedGenerationMethods":["generateContent"]},{"name":"models/embed","supportedGenerationMethods":["embedContent"]},{"name":"models/manual","supportedGenerationMethods":["generateContent"]}],"nextPageToken":"next+page"}`)
			return
		}
		if failPage.Load() {
			w.WriteHeader(503)
			return
		}
		if r.URL.Query().Get("pageToken") != "next+page" {
			t.Error("page token changed")
		}
		io.WriteString(w, `{"models":[{"name":"models/mixed","supportedGenerationMethods":["generateContent"]},{"name":"models/native","supportedGenerationMethods":["generateContent"]}]}`)
	}))
	t.Cleanup(mock.Close)
	const chat, native = model.ProtocolOpenAIChatCompletion, model.ProtocolGeminiContents
	config := model.ChannelConfig{Name: t.Name(), Enabled: true, AllowedProtocols: chat | native, BaseURL: mock.URL + "/prefix/v1/?tenant=fixture"}
	result, err := ChannelFetchModelsWithClient(t.Context(), config, "fixture-target", mock.Client())
	want := []model.ChannelFetchModel{{Name: "mixed", Protocols: chat | native}, {Name: "manual", Protocols: chat | native}, {Name: "native", Protocols: native}}
	if err != nil || result.GeminiError != "" || !reflect.DeepEqual(result.Models, want) || pageCalls.Load() != 2 {
		t.Fatalf("paged probe %+v, err %v", result, err)
	}
	saved, err := ChannelCreate(&model.ChannelDetail{ChannelConfig: config,
		Keys: []model.ChannelKeyConfig{{Name: "one", Enabled: true, Key: "fixture-target"}}, Models: []string{"manual"},
		Grants: []model.ChannelGrantConfig{{ModelName: "manual", KeyName: "one", Protocols: chat}},
	}, t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ChannelDel(saved.ID, context.Background()) })
	refresh := func() model.ChannelModelRefreshResult {
		out, err := RefreshChannelModelsWithClient(t.Context(), saved.ID, model.ChannelModelRefreshOptions{EnabledOnly: true}, mock.Client())
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if !refresh().Success {
		t.Fatal("saved refresh failed")
	}
	before, err := ChannelDetailGet(saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	masks := map[string]model.Protocol{}
	for _, g := range before.Grants {
		masks[g.ModelName] = g.Protocols
	}
	if !reflect.DeepEqual(masks, map[string]model.Protocol{"mixed": chat | native, "manual": chat, "native": native}) {
		t.Fatalf("refreshed grants %v", masks)
	}
	failPage.Store(true)
	if refresh().Success {
		t.Fatal("partial catalog was accepted")
	}
	if err := InitCache(); err != nil {
		t.Fatal(err)
	}
	after, err := ChannelDetailGet(saved.ID)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("partial catalog changed saved grants")
	}
	dump, err := DBExportAll(t.Context())
	if err != nil || dump.Version != 1008 {
		t.Fatalf("Gemini and merge_v1_path version %v %v", dump.Version, err)
	}
	for _, row := range []model.DBDump{
		{Channels: []model.Channel{{ChannelConfig: model.ChannelConfig{AllowedProtocols: native}}}},
		{ChannelGrants: []model.ChannelGrant{{Protocols: native}}},
	} {
		row.Product, row.Version = dumpProduct, 1007
		if err := validateBackupFeatureFields(&row); err == nil {
			t.Error("older content version accepted Gemini")
		}
	}
}

func TestGeminiVersionedModelURLs(t *testing.T) {
	for _, tc := range []struct{ base, want string }{
		{"", "/v1beta/models"}, {"/proxy/", "/proxy/v1beta/models"}, {"/proxy/v1beta///", "/proxy/v1beta/models"},
		{"/proxy/v1/", "/proxy/v1/models"}, {"/v1beta/?tenant=a&key=fixture&alt=other#fragment", "/v1beta/models?tenant=a"},
	} {
		root := "https://example.invalid"
		c := model.ChannelConfig{BaseURL: root + tc.base}
		if got := c.ModelsURL(model.ProtocolGeminiContents); got != root+tc.want {
			t.Errorf("catalog for %q = %q", tc.base, got)
		}
	}
	if model.NormalizeProtocols(0) != 14 || model.ProtocolGeminiContents != 16 {
		t.Fatalf("incompatible protocol masks: %d/%d", model.NormalizeProtocols(0), model.ProtocolGeminiContents)
	}
}
