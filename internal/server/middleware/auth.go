package middleware

import (
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Ink-lotus/octopus-roam/internal/op"
	"github.com/Ink-lotus/octopus-roam/internal/server/auth"
	"github.com/Ink-lotus/octopus-roam/internal/server/resp"
	"github.com/gin-gonic/gin"
)

func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("auth")
		if err != nil || token == "" {
			resp.Error(c, http.StatusUnauthorized, resp.ErrUnauthorized)
			c.Abort()
			return
		}
		if !auth.VerifyJWTToken(token) {
			c.SetCookie("auth", "", -1, "/", "", false, false)
			resp.Error(c, http.StatusUnauthorized, resp.ErrUnauthorized)
			c.Abort()
			return
		}
		c.Next()
	}
}

func APIKeyAuth() gin.HandlerFunc {
	return apiKeyAuth(false)
}

func GeminiAPIKeyAuth() gin.HandlerFunc {
	return apiKeyAuth(true)
}

const geminiKeyContext = "gemini_gateway_key"

func geminiPath(path string) bool {
	return path == "/v1beta/models" || strings.HasPrefix(path, "/v1beta/models/")
}

// Remove Gemini credentials before Gin captures the URI or dumps a request on panic.
func GeminiCredentials() gin.HandlerFunc {
	return func(c *gin.Context) {
		if geminiPath(c.Request.URL.Path) {
			consumeGeminiKey(c)
		}
		c.Next()
	}
}

func consumeGeminiKey(c *gin.Context) string {
	if key, ok := c.Get(geminiKeyContext); ok {
		return key.(string)
	}
	r := c.Request
	values := r.Header.Values("x-goog-api-key")
	r.Header.Del("x-goog-api-key")
	q, err := url.ParseQuery(r.URL.RawQuery)
	values = append(values, q["key"]...)
	q.Del("key")
	r.URL.RawQuery = q.Encode()
	r.URL.ForceQuery = false
	r.RequestURI = r.URL.RequestURI()
	var key string
	if err == nil {
		for _, value := range values {
			if value == "" {
				continue
			}
			if key != "" && value != key {
				key = ""
				break
			}
			key = value
		}
	}
	c.Set(geminiKeyContext, key)
	return key
}

func apiKeyAuth(gemini bool) gin.HandlerFunc {
	fail := resp.Error
	if gemini {
		fail = resp.GeminiError
	}
	return func(c *gin.Context) {
		var apiKey string

		if gemini {
			apiKey = consumeGeminiKey(c)
			c.Set(geminiKeyContext, "")
		} else if key := c.Request.Header.Get("x-api-key"); key != "" {
			apiKey = key
		} else if authorization := c.Request.Header.Get("Authorization"); authorization != "" {
			apiKey = strings.TrimPrefix(authorization, "Bearer ")
		}

		if apiKey == "" {
			fail(c, http.StatusUnauthorized, resp.ErrUnauthorized)
			return
		}

		apiKeyObj, err := op.APIKeyGetByAPIKey(apiKey, c.Request.Context())
		if err != nil {
			fail(c, http.StatusUnauthorized, resp.ErrUnauthorized)
			return
		}
		if !apiKeyObj.Enabled {
			fail(c, http.StatusUnauthorized, "API key is disabled")
			return
		}
		if apiKeyObj.ExpireAt > 0 && apiKeyObj.ExpireAt < time.Now().Unix() {
			fail(c, http.StatusUnauthorized, "API key has expired")
			return
		}
		statsAPIKey := op.StatsAPIKeyGet(apiKeyObj.ID)
		if apiKeyObj.MaxCost > 0 && apiKeyObj.MaxCost < statsAPIKey.StatsMetrics.OutputCost+statsAPIKey.StatsMetrics.InputCost {
			fail(c, http.StatusUnauthorized, "API key has reached the max cost")
			return
		}
		c.Set("supported_models", apiKeyObj.SupportedModels)
		c.Set("api_key_id", apiKeyObj.ID)
		c.Next()
	}
}
