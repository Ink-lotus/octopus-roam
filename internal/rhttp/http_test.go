package rhttp

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestChannelProxyConcurrentLookup(t *testing.T) {
	clients := make([]*http.Client, 16)
	var wg sync.WaitGroup
	for i := range clients {
		wg.Go(func() {
			client, err := ChannelProxy("socks5h://fixture.invalid")
			if err != nil {
				t.Error(err)
			}
			clients[i] = client
		})
	}
	wg.Wait()
	for _, client := range clients {
		if client == nil || client != clients[0] {
			t.Fatal("concurrent lookups returned different pools")
		}
	}
	for _, invalid := range []string{"", "invalid://fixture"} {
		if _, err := ChannelProxy(invalid); err == nil {
			t.Fatal("invalid channel proxy was accepted")
		}
	}
}

func TestChannelProxyEvictionPreservesActiveStream(t *testing.T) {
	release := make(chan struct{})
	closed := make(chan struct{}, 2)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/stream" {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = io.WriteString(w, "data: first\n\n")
			w.(http.Flusher).Flush()
			select {
			case <-release:
				_, _ = io.WriteString(w, "data: last\n\n")
			case <-r.Context().Done():
			}
		}
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateClosed {
			closed <- struct{}{}
		}
	}
	server.Start()
	defer server.Close()

	get := func(proxyURL string) *http.Client {
		t.Helper()
		client, err := ChannelProxy(proxyURL)
		if err != nil {
			t.Fatal(err)
		}
		return client
	}
	otherURL := "http://other@" + server.Listener.Addr().String()
	other := get(otherURL)
	client := get(server.URL)
	if client == other {
		t.Fatal("different proxy credentials shared a pool")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	request := func(path string) *http.Response {
		t.Helper()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://fixture.invalid"+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	stream := request("/stream")
	defer stream.Body.Close()
	idle := request("/idle")
	_, err := io.Copy(io.Discard, idle.Body)
	idle.Body.Close()
	if err != nil {
		t.Fatal(err)
	}

	for i := range maxChannelProxyClients - 2 {
		get(fmt.Sprintf("http://slot-%d.invalid", i))
	}
	get(otherURL) // Keep this configuration hot while the streaming pool is evicted.
	get("http://new-slot.invalid")
	select {
	case <-closed:
	case <-ctx.Done():
		t.Fatal("eviction did not close the idle connection")
	}
	if get(otherURL) != other || get(server.URL) == client {
		t.Fatal("eviction did not replace the least recently used pool")
	}
	close(release)
	body, err := io.ReadAll(stream.Body)
	if err != nil || string(body) != "data: first\n\ndata: last\n\n" {
		t.Fatalf("stream interrupted by eviction: %q, %v", body, err)
	}
}

func TestProxyForURLCapturedDestinationAndReuse(t *testing.T) {
	proxy := func(body string) *httptest.Server {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Host != "fixture.invalid" {
				t.Error("proxy did not receive the synthetic target")
			}
			_, _ = io.WriteString(w, body)
		}))
		t.Cleanup(server.Close)
		return server
	}
	first, second := proxy("first"), proxy("second")
	client, err := ProxyForURL(first.URL)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			copy, err := ProxyForURL(first.URL)
			if err != nil || copy != client {
				t.Error("unchanged captured URL lost shared pool")
			}
		}()
	}
	wg.Wait()
	newClient, err := ProxyForURL(second.URL)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		client *http.Client
		want   string
	}{{client, "first"}, {newClient, "second"}} {
		response, err := tc.client.Get("http://fixture.invalid/v1/fixture")
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || string(body) != tc.want {
			t.Fatalf("captured proxy destination=%q want=%q error=%v", body, tc.want, err)
		}
		tc.client.CloseIdleConnections()
	}
	for _, value := range []string{"", "invalid://fixture"} {
		if _, err := ProxyForURL(value); err == nil {
			t.Fatal("invalid captured proxy accepted")
		}
	}
}
