package rhttp

import (
	"container/list"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/Ink-lotus/octopus-roam/internal/model"
	"github.com/Ink-lotus/octopus-roam/internal/op"
	"golang.org/x/net/proxy"
)

var (
	directClient   *http.Client // directClient 不经代理的共享客户端。
	proxyClient    *http.Client // proxyClient 按应用设置代理地址构建的共享客户端。
	proxyClientURL string       // proxyClientURL proxyClient 当前所用的代理地址, 设置变更时据此重建。
	clientLock     sync.RWMutex

	channelProxyLock    sync.Mutex
	channelProxyClients = make(map[string]*list.Element)
	channelProxyLRU     list.List
)

const maxChannelProxyClients = 32

type channelProxyEntry struct {
	url    string
	client *http.Client
}

// ChannelProxy 按完整的渠道代理地址（含认证信息）复用连接池。
func ChannelProxy(proxyURL string) (*http.Client, error) {
	if proxyURL == "" {
		return nil, fmt.Errorf("proxy url is empty")
	}
	channelProxyLock.Lock()
	if elem := channelProxyClients[proxyURL]; elem != nil {
		channelProxyLRU.MoveToFront(elem)
		client := elem.Value.(channelProxyEntry).client
		channelProxyLock.Unlock()
		return client, nil
	}
	client, err := newCustomProxyClient(proxyURL)
	if err != nil {
		channelProxyLock.Unlock()
		return nil, err
	}
	channelProxyClients[proxyURL] = channelProxyLRU.PushFront(channelProxyEntry{proxyURL, client})
	var evicted *http.Client
	if channelProxyLRU.Len() > maxChannelProxyClients {
		old := channelProxyLRU.Remove(channelProxyLRU.Back()).(channelProxyEntry)
		delete(channelProxyClients, old.url)
		evicted = old.client
	}
	channelProxyLock.Unlock()
	if evicted != nil {
		evicted.CloseIdleConnections()
	}
	return client, nil
}

// Proxy 返回按应用设置(setting key: proxy_url)代理地址构建的共享客户端。
// 设置未填代理地址时报错而不静默直连: 调用方要的就是走代理, 直连需求由 Direct 表达。
func Proxy() (*http.Client, error) {
	currentProxyURL, err := op.SettingGetString(model.SettingKeyProxyURL)
	if err != nil {
		return nil, err
	}
	return ProxyForURL(currentProxyURL)
}

// ProxyForURL keeps the shared pool while binding an immutable Relay snapshot
// to the exact effective proxy used by that attempt.
func ProxyForURL(currentProxyURL string) (*http.Client, error) {
	if currentProxyURL == "" {
		return nil, fmt.Errorf("proxy url is empty")
	}

	clientLock.RLock()
	if proxyClient != nil && proxyClientURL == currentProxyURL {
		clientLock.RUnlock()
		return proxyClient, nil
	}
	clientLock.RUnlock()

	clientLock.Lock()
	defer clientLock.Unlock()

	// 取写锁期间设置可能已被其他协程重建, 故再核对一次地址。
	if proxyClient != nil && proxyClientURL == currentProxyURL {
		return proxyClient, nil
	}

	client, err := newCustomProxyClient(currentProxyURL)
	if err != nil {
		return nil, err
	}
	// 代理地址变更后旧客户端不再被引用, 关掉空闲连接免得连接池残留。
	if proxyClient != nil {
		proxyClient.CloseIdleConnections()
	}
	proxyClient = client
	proxyClientURL = currentProxyURL
	return proxyClient, nil
}

// Direct 返回不经任何代理的共享客户端。
func Direct() (*http.Client, error) {
	clientLock.RLock()
	if directClient != nil {
		clientLock.RUnlock()
		return directClient, nil
	}
	clientLock.RUnlock()

	clientLock.Lock()
	defer clientLock.Unlock()

	if directClient != nil {
		return directClient, nil
	}
	cloned, err := clonedDefaultTransport()
	if err != nil {
		return nil, err
	}
	// 克隆自 http.DefaultTransport 会带上 ProxyFromEnvironment, 直连须显式清掉。
	cloned.Proxy = nil
	directClient = &http.Client{Transport: cloned}
	return directClient, nil
}

func clonedDefaultTransport() (*http.Transport, error) {
	transport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, fmt.Errorf("default transport is not *http.Transport")
	}
	return transport.Clone(), nil
}

func newCustomProxyClient(proxyURLStr string) (*http.Client, error) {
	cloned, err := clonedDefaultTransport()
	if err != nil {
		return nil, err
	}

	proxyURL, err := url.Parse(proxyURLStr)
	if err != nil {
		return nil, fmt.Errorf("invalid proxy url: %w", err)
	}

	switch proxyURL.Scheme {
	case "http", "https":
		cloned.Proxy = http.ProxyURL(proxyURL)
	case "socks5", "socks5h":
		// forward 必须显式给出带 Timeout 的 Dialer: proxy.Direct 用的是零值 net.Dialer, 拨到 SOCKS 服务器这一跳没有超时,
		// 而替换 DialContext 又会覆盖掉 DefaultTransport 自带的 30s 拨号超时。
		socksDialer, err := proxy.FromURL(proxyURL, &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second})
		if err != nil {
			return nil, fmt.Errorf("invalid socks proxy: %w", err)
		}
		// SOCKS 握手要走 ctx 才能被上层的超时和取消打断; Dialer.Dial 内部把 ctx 写死成 Background 且已被标记弃用。
		contextDialer, ok := socksDialer.(proxy.ContextDialer)
		if !ok {
			return nil, fmt.Errorf("socks proxy dialer does not support context")
		}
		// SOCKS 代理无法通过 Transport.Proxy 表达, 只能改拨号入口。
		cloned.Proxy = nil
		cloned.DialContext = contextDialer.DialContext
	default:
		return nil, fmt.Errorf("unsupported proxy scheme: %s", proxyURL.Scheme)
	}

	return &http.Client{Transport: cloned}, nil
}
