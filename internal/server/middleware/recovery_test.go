package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Ink-lotus/octopus-roam/internal/server/resp"
	"github.com/gin-gonic/gin"
)

func TestRecoveryPreservesDiagnosticsAndOriginalResponseScope(t *testing.T) {
	previousMode, previousWriter := gin.Mode(), gin.DefaultErrorWriter
	var output bytes.Buffer
	gin.SetMode(gin.DebugMode)
	gin.DefaultErrorWriter = &output
	defer func() { gin.SetMode(previousMode); gin.DefaultErrorWriter = previousWriter }()
	engine := gin.New()
	engine.Use(Recovery())
	engine.POST("/panic", func(c *gin.Context) {
		panic("fixture failure " + c.GetHeader("X-Private-Custom"))
	})
	request := httptest.NewRequest(http.MethodPost, "/panic?api_key=fixture-query-value", strings.NewReader("fixture-uncollected-body"))
	request.Header.Set("X-API-Key", "fixture-header-value")
	request.Header.Set("X-Private-Custom", "fixture-custom-value")
	response := httptest.NewRecorder()
	engine.ServeHTTP(response, request)
	var envelope resp.ResponseStruct
	if err := json.Unmarshal(response.Body.Bytes(), &envelope); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusInternalServerError || envelope.Message != resp.ErrInternalServer {
		t.Fatal("panic recovery response changed")
	}
	for _, text := range []string{"fixture-query-value", "fixture-header-value", "fixture-custom-value", "panic recovered"} {
		if !strings.Contains(output.String(), text) {
			t.Fatal("panic diagnostic lost original content")
		}
		if strings.Contains(response.Body.String(), text) {
			t.Fatal("panic response acquired internal diagnostic content")
		}
	}
	if strings.Contains(output.String(), "fixture-uncollected-body") || strings.Contains(output.String(), "[redacted:") {
		t.Fatal("panic diagnostics expanded collection or replaced content")
	}
}

func TestGeminiCredentialsAreRemovedBeforeAccessAndPanicLogs(t *testing.T) {
	oldMode, oldWriter, oldErrors := gin.Mode(), gin.DefaultWriter, gin.DefaultErrorWriter
	var log bytes.Buffer
	gin.SetMode(gin.DebugMode)
	gin.DefaultWriter, gin.DefaultErrorWriter = &log, &log
	t.Cleanup(func() { gin.SetMode(oldMode); gin.DefaultWriter, gin.DefaultErrorWriter = oldWriter, oldErrors })
	router := gin.New()
	router.Use(GeminiCredentials(), Recovery(), Logger())
	router.POST("/v1beta/models/*resource", func(c *gin.Context) {
		if c.Request.URL.Query().Has("key") || c.GetHeader("x-goog-api-key") != "" || !strings.Contains(c.Request.RequestURI, "trace=ok") {
			t.Error("forwarding request did not isolate the credential")
		}
		panic("fixture panic")
	})
	req := httptest.NewRequest("POST", "/v1beta/models/alias:generateContent?%6bey=fixture-query-secret&trace=ok", nil)
	req.Header.Set("x-goog-api-key", "fixture-header-secret")
	res := httptest.NewRecorder()
	router.ServeHTTP(res, req)
	if res.Code != 500 || !strings.Contains(res.Body.String(), "INTERNAL") || strings.Contains(log.String()+res.Body.String(), "fixture-query-secret") ||
		strings.Contains(log.String()+res.Body.String(), "fixture-header-secret") || !strings.Contains(log.String(), "trace=ok") {
		t.Fatal("Gemini error or redaction failed")
	}
}
