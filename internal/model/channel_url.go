package model

import (
	"cmp"
	"errors"
	"net/url"
	"path"
	"strings"
)

const (
	DefaultChatPath     = "/v1/chat/completions"
	DefaultResponsePath = "/v1/responses"
	DefaultMessagePath  = "/v1/messages"
)

// MergeV1ForBaseURL 仅在新建或改址时选择拼接方式。去掉末尾斜杠再比较，
// 让只改名称、开关或斜杠的旧渠道继续访问原来的地址。
func (c ChannelConfig) MergeV1ForBaseURL(baseURL string) bool {
	baseURL = strings.TrimSpace(baseURL)
	base, err := url.Parse(baseURL)
	if err != nil || base.Host == "" || strings.HasSuffix(baseURL, "##") {
		return false
	}
	// 普通前缀直接拼接就能得到相同结果。带查询或片段时应将端点追加到 URL 的路径部分。
	needsPathJoin := strings.HasSuffix(strings.TrimRight(base.EscapedPath(), "/"), "/v1") || strings.ContainsAny(baseURL, "?#")
	return needsPathJoin && (c.MergeV1Path || comparableBaseURL(baseURL) != comparableBaseURL(c.BaseURL))
}

func comparableBaseURL(raw string) string {
	end := strings.IndexAny(raw, "?#")
	if end < 0 {
		end = len(raw)
	}
	return strings.TrimRight(raw[:end], "/") + raw[end:]
}

func (c ChannelConfig) protocolPath(protocol Protocol) string {
	switch protocol {
	case ProtocolOpenAIChatCompletion:
		return cmp.Or(strings.TrimSpace(c.OpenAIChatCompletionPath), DefaultChatPath)
	case ProtocolOpenAIResponse:
		return cmp.Or(strings.TrimSpace(c.OpenAIResponsePath), DefaultResponsePath)
	case ProtocolAnthropicMessage:
		return cmp.Or(strings.TrimSpace(c.AnthropicMessagePath), DefaultMessagePath)
	}
	return ""
}

// Endpoint 为转换器提供 Base URL 和端点，两者相加即为出站 URL。
func (c ChannelConfig) Endpoint(protocol Protocol) (string, string) {
	endpoint := c.protocolPath(protocol)
	return c.endpointParts(endpoint, endpoint)
}

// ModelsURL 从选中协议的原始端点找同级模型列表；chat/completions 要回退两级。
func (c ChannelConfig) ModelsURL(protocol Protocol) string {
	if protocol == ProtocolGeminiContents {
		base, query, err := c.GeminiBaseURL()
		if err != nil {
			return ""
		}
		address := base + "/models"
		if len(query) > 0 {
			address += "?" + query.Encode()
		}
		return address
	}
	endpoint := c.protocolPath(protocol)
	pathname, _, _ := strings.Cut(endpoint, "?")
	parent := path.Dir(strings.TrimRight(pathname, "/"))
	if strings.HasSuffix(parent, "/chat") {
		parent = path.Dir(parent)
	}
	if parent == "." {
		parent = ""
	}
	base, modelsPath := c.endpointParts(endpoint, strings.TrimRight(parent, "/")+"/models")
	return strings.TrimRight(base, "/") + modelsPath
}

// GeminiBaseURL supplies the same versioned prefix to model discovery and generation.
func (c ChannelConfig) GeminiBaseURL() (string, url.Values, error) {
	base, err := url.Parse(strings.TrimSpace(c.BaseURL))
	if err != nil || (base.Scheme != "http" && base.Scheme != "https") || base.Host == "" {
		return "", nil, errors.New("invalid Gemini base URL")
	}
	query, err := url.ParseQuery(base.RawQuery)
	if err != nil {
		return "", nil, errors.New("invalid Gemini base URL query")
	}
	query.Del("key")
	query.Del("alt")
	base.RawQuery, base.ForceQuery, base.Fragment, base.RawFragment = "", false, "", ""
	address := strings.TrimRight(base.String(), "/")
	if !strings.HasSuffix(address, "/v1beta") && !strings.HasSuffix(address, "/v1") {
		address += "/v1beta"
	}
	return address, query, nil
}

func (c ChannelConfig) endpointParts(endpoint, requestPath string) (string, string) {
	if !c.MergeV1Path {
		return c.BaseURL, requestPath
	}
	base, err := url.Parse(c.BaseURL)
	if err != nil || base.Host == "" {
		return c.BaseURL, requestPath
	}
	prefix := strings.TrimRight(base.EscapedPath(), "/")
	first := strings.TrimPrefix(endpoint, "/")
	if i := strings.IndexAny(first, "/?#"); i >= 0 {
		first = first[:i]
	}
	if first == "v1" {
		prefix = strings.TrimSuffix(prefix, "/v1")
	}
	if base.RawQuery != "" {
		requestPath, _, _ = strings.Cut(requestPath, "#")
		separator := "?"
		if strings.Contains(requestPath, "?") {
			separator = "&"
		}
		requestPath += separator + base.RawQuery
	}
	origin := url.URL{Scheme: base.Scheme, Host: base.Host, User: base.User}
	return origin.String(), prefix + requestPath
}
