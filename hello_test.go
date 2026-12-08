package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"github.com/gothinkster/golang-gin-realworld-example-app/common"
)

// The CORS contract agreed with the web app (round 3) for
// conduit-line/angular-realworld-example-app#1.
const (
	corsContractPath   = "docs/work/work-2612080504-bellows-4e1fe430/contract.md"
	corsContractSHA256 = "267c9b3720b41c3bacfdaa0af01ffafd3a80e9edd869d3dc24ac03b06d99db1d"
	webAppOrigin       = "http://localhost:4200"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	// Start clean: a test DB left by an interrupted run would already hold the test user.
	if err := os.Remove(common.GetTestDBPath()); err != nil && !os.IsNotExist(err) {
		fmt.Println("could not remove old test DB:", err)
		os.Exit(1)
	}
	db := common.TestDBInit()
	Migrate(db)
	code := m.Run()
	if err := common.TestDBFree(db); err != nil {
		code = 1
	}
	os.Exit(code)
}

func serve(r *gin.Engine, method, path string, headers map[string]string, body []byte) *httptest.ResponseRecorder {
	req, _ := http.NewRequest(method, path, bytes.NewReader(body))
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func preflight(origin, method string) map[string]string {
	return map[string]string{
		"Origin":                         origin,
		"Access-Control-Request-Method":  method,
		"Access-Control-Request-Headers": "authorization,content-type",
	}
}

func TestCORSContractHash(t *testing.T) {
	data, err := os.ReadFile(corsContractPath)
	if !assert.NoError(t, err) {
		return
	}
	sum := sha256.Sum256(data)
	assert.Equal(t, corsContractSHA256, hex.EncodeToString(sum[:]), "contract.md changed after it was agreed")
}

// Contract §4a, and the issue's repro (OPTIONS /api/articles used to 404).
func TestRouterPreflightAllowedOrigin(t *testing.T) {
	asserts := assert.New(t)
	r := setupRouter(common.ParseAllowedOrigins(""))

	for _, tc := range []struct{ path, method string }{
		{"/api/user", http.MethodPut},     // auth-only route, no token
		{"/api/articles", http.MethodGet}, // no OPTIONS route
		{"/api/articles/some-slug/favorite", http.MethodPost},
		{"/api/no-such-route", http.MethodGet}, // NoRoute
	} {
		w := serve(r, http.MethodOptions, tc.path, preflight(webAppOrigin, tc.method), nil)
		asserts.Equal(http.StatusNoContent, w.Code, tc.path)
		asserts.Equal(webAppOrigin, w.Header().Get("Access-Control-Allow-Origin"), tc.path)
		asserts.Equal("GET, POST, PUT, DELETE, OPTIONS", w.Header().Get("Access-Control-Allow-Methods"), tc.path)
		asserts.Equal("Authorization, Content-Type", w.Header().Get("Access-Control-Allow-Headers"), tc.path)
		asserts.Equal("600", w.Header().Get("Access-Control-Max-Age"), tc.path)
		asserts.Equal("Origin", w.Header().Get("Vary"), tc.path)
		asserts.Empty(w.Header().Get("Access-Control-Allow-Credentials"), tc.path)
	}
}

// Contract §4a, disallowed origin.
func TestRouterPreflightDisallowedOrigin(t *testing.T) {
	asserts := assert.New(t)
	r := setupRouter(common.ParseAllowedOrigins(""))

	w := serve(r, http.MethodOptions, "/api/user", preflight("https://evil.example", http.MethodPut), nil)
	asserts.Equal(http.StatusNoContent, w.Code)
	asserts.Equal("Origin", w.Header().Get("Vary"))
	asserts.Empty(w.Header().Get("Access-Control-Allow-Origin"))
	asserts.Empty(w.Header().Get("Access-Control-Allow-Methods"))
	asserts.Empty(w.Header().Get("Access-Control-Allow-Headers"))
}

// Contract §4a, wildcard configured explicitly.
func TestRouterPreflightWildcard(t *testing.T) {
	asserts := assert.New(t)
	r := setupRouter(common.ParseAllowedOrigins("*"))

	w := serve(r, http.MethodOptions, "/api/articles", preflight("https://any.example", http.MethodGet), nil)
	asserts.Equal(http.StatusNoContent, w.Code)
	asserts.Equal("*", w.Header().Get("Access-Control-Allow-Origin"))
	asserts.Empty(w.Header().Get("Vary"))
}

// Contract §4b: an authenticated request from the web app, then the same from
// a disallowed origin, then the 401 example.
func TestRouterActualRequests(t *testing.T) {
	asserts := assert.New(t)
	r := setupRouter(common.ParseAllowedOrigins(""))

	register := []byte(`{"user":{"username":"corsuser","email":"cors@example.com","password":"password123"}}`)
	w := serve(r, http.MethodPost, "/api/users", map[string]string{"Origin": webAppOrigin, "Content-Type": "application/json"}, register)
	if !asserts.Equal(http.StatusCreated, w.Code, w.Body.String()) {
		return
	}
	asserts.Equal(webAppOrigin, w.Header().Get("Access-Control-Allow-Origin"))
	var created struct {
		User struct {
			Token string `json:"token"`
		} `json:"user"`
	}
	asserts.NoError(json.Unmarshal(w.Body.Bytes(), &created))

	auth := map[string]string{"Origin": webAppOrigin, "Authorization": "Token " + created.User.Token}
	w = serve(r, http.MethodGet, "/api/articles", auth, nil)
	asserts.Equal(http.StatusOK, w.Code)
	asserts.Equal(webAppOrigin, w.Header().Get("Access-Control-Allow-Origin"))
	asserts.Equal("Origin", w.Header().Get("Vary"))

	w = serve(r, http.MethodGet, "/api/user", auth, nil)
	asserts.Equal(http.StatusOK, w.Code)
	asserts.Equal(webAppOrigin, w.Header().Get("Access-Control-Allow-Origin"))

	w = serve(r, http.MethodGet, "/api/articles", map[string]string{"Origin": "https://evil.example"}, nil)
	asserts.Equal(http.StatusOK, w.Code)
	asserts.Equal("Origin", w.Header().Get("Vary"))
	asserts.Empty(w.Header().Get("Access-Control-Allow-Origin"))

	w = serve(r, http.MethodGet, "/api/user", map[string]string{"Origin": webAppOrigin}, nil)
	asserts.Equal(http.StatusUnauthorized, w.Code)
	asserts.Equal(webAppOrigin, w.Header().Get("Access-Control-Allow-Origin"))
	asserts.JSONEq(`{"errors":{"token":["is missing"]}}`, w.Body.String())
}

// Contract §4c: no Origin header, nothing changes.
func TestRouterNoOrigin(t *testing.T) {
	asserts := assert.New(t)
	r := setupRouter(common.ParseAllowedOrigins(""))

	w := serve(r, http.MethodGet, "/api/tags", nil, nil)
	asserts.Equal(http.StatusOK, w.Code)
	asserts.Empty(w.Header().Get("Access-Control-Allow-Origin"))
	asserts.Empty(w.Header().Get("Vary"))

	w = serve(r, http.MethodOptions, "/api/articles", nil, nil)
	asserts.Equal(http.StatusNotFound, w.Code)
}
