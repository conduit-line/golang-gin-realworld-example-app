package common

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestParseAllowedOrigins(t *testing.T) {
	asserts := assert.New(t)
	tests := []struct {
		raw      string
		origins  []string
		allowAll bool
	}{
		{"", []string{DefaultCORSOrigin}, false},
		{"   ", []string{DefaultCORSOrigin}, false},
		{" , ,", []string{DefaultCORSOrigin}, false},
		{"https://conduit.example.com", []string{"https://conduit.example.com"}, false},
		{"https://conduit.example.com/", []string{"https://conduit.example.com"}, false},
		{" http://localhost:4200 , https://a.example ", []string{"http://localhost:4200", "https://a.example"}, false},
		{"*", nil, true},
		{"https://a.example,*", []string{"https://a.example"}, true},
	}
	for _, tt := range tests {
		cfg := ParseAllowedOrigins(tt.raw)
		asserts.Equal(tt.origins, cfg.AllowedOrigins, "origins for %q", tt.raw)
		asserts.Equal(tt.allowAll, cfg.AllowAll, "allowAll for %q", tt.raw)
	}
}

func TestCORSConfigFromEnv(t *testing.T) {
	asserts := assert.New(t)

	t.Setenv("CORS_ALLOWED_ORIGINS", "")
	cfg := CORSConfigFromEnv()
	asserts.False(cfg.AllowAll, "the default must never allow every origin")
	asserts.Equal([]string{"http://localhost:4200"}, cfg.AllowedOrigins)

	t.Setenv("CORS_ALLOWED_ORIGINS", "https://a.example,https://b.example")
	cfg = CORSConfigFromEnv()
	asserts.False(cfg.AllowAll)
	asserts.Equal([]string{"https://a.example", "https://b.example"}, cfg.AllowedOrigins)

	t.Setenv("CORS_ALLOWED_ORIGINS", "*")
	asserts.True(CORSConfigFromEnv().AllowAll)
}

// corsTestRouter has one GET route behind the CORS middleware; the handler
// records whether it ran.
func corsTestRouter(cfg CORSConfig, reached *bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORSMiddleware(cfg))
	r.GET("/api/tags", func(c *gin.Context) {
		*reached = true
		c.JSON(http.StatusOK, gin.H{"tags": []string{}})
	})
	return r
}

func corsRequest(r *gin.Engine, method, origin string, preflight bool) *httptest.ResponseRecorder {
	req, _ := http.NewRequest(method, "/api/tags", nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	if preflight {
		req.Header.Set("Access-Control-Request-Method", "GET")
		req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestCORSMiddlewarePreflightAllowed(t *testing.T) {
	asserts := assert.New(t)
	reached := false
	r := corsTestRouter(ParseAllowedOrigins(""), &reached)

	w := corsRequest(r, http.MethodOptions, "http://localhost:4200", true)
	asserts.Equal(http.StatusNoContent, w.Code)
	asserts.Equal("http://localhost:4200", w.Header().Get("Access-Control-Allow-Origin"))
	asserts.Equal("GET, POST, PUT, DELETE, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"))
	asserts.Equal("Authorization, Content-Type", w.Header().Get("Access-Control-Allow-Headers"))
	asserts.Equal("600", w.Header().Get("Access-Control-Max-Age"))
	asserts.Equal("Origin", w.Header().Get("Vary"))
	asserts.Empty(w.Header().Get("Access-Control-Allow-Credentials"))
	asserts.Empty(w.Body.String())
	asserts.False(reached, "a preflight must not reach the handler")
}

func TestCORSMiddlewarePreflightDisallowed(t *testing.T) {
	asserts := assert.New(t)
	reached := false
	r := corsTestRouter(ParseAllowedOrigins(""), &reached)

	w := corsRequest(r, http.MethodOptions, "https://evil.example", true)
	asserts.Equal(http.StatusNoContent, w.Code)
	asserts.Equal("Origin", w.Header().Get("Vary"))
	asserts.Empty(w.Header().Get("Access-Control-Allow-Origin"))
	asserts.Empty(w.Header().Get("Access-Control-Allow-Methods"))
	asserts.Empty(w.Header().Get("Access-Control-Allow-Headers"))
	asserts.False(reached)
}

func TestCORSMiddlewareActualRequest(t *testing.T) {
	asserts := assert.New(t)
	reached := false
	r := corsTestRouter(ParseAllowedOrigins("https://a.example, http://localhost:4200"), &reached)

	w := corsRequest(r, http.MethodGet, "http://localhost:4200", false)
	asserts.Equal(http.StatusOK, w.Code)
	asserts.True(reached)
	asserts.Equal("http://localhost:4200", w.Header().Get("Access-Control-Allow-Origin"))
	asserts.Equal("Origin", w.Header().Get("Vary"))
	asserts.Empty(w.Header().Get("Access-Control-Allow-Methods"), "allow headers are for preflights only")

	w = corsRequest(r, http.MethodGet, "https://evil.example", false)
	asserts.Equal(http.StatusOK, w.Code)
	asserts.Equal("Origin", w.Header().Get("Vary"))
	asserts.Empty(w.Header().Get("Access-Control-Allow-Origin"))
}

func TestCORSMiddlewareNoOrigin(t *testing.T) {
	asserts := assert.New(t)
	reached := false
	r := corsTestRouter(ParseAllowedOrigins(""), &reached)

	w := corsRequest(r, http.MethodGet, "", false)
	asserts.Equal(http.StatusOK, w.Code)
	asserts.True(reached)
	asserts.Empty(w.Header().Get("Access-Control-Allow-Origin"))
	asserts.Empty(w.Header().Get("Vary"))

	// OPTIONS without preflight headers is routed as before (no OPTIONS route here).
	w = corsRequest(r, http.MethodOptions, "", false)
	asserts.Equal(http.StatusNotFound, w.Code)
}

func TestCORSMiddlewareWildcard(t *testing.T) {
	asserts := assert.New(t)
	reached := false
	r := corsTestRouter(ParseAllowedOrigins("*"), &reached)

	w := corsRequest(r, http.MethodOptions, "https://anything.example", true)
	asserts.Equal(http.StatusNoContent, w.Code)
	asserts.Equal("*", w.Header().Get("Access-Control-Allow-Origin"))
	asserts.Equal("Authorization, Content-Type", w.Header().Get("Access-Control-Allow-Headers"))
	asserts.Empty(w.Header().Get("Vary"))

	w = corsRequest(r, http.MethodGet, "https://anything.example", false)
	asserts.Equal(http.StatusOK, w.Code)
	asserts.Equal("*", w.Header().Get("Access-Control-Allow-Origin"))
	asserts.Empty(w.Header().Get("Vary"))
}
