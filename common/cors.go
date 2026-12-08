package common

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// DefaultCORSOrigin is the Angular dev server, allowed when CORS_ALLOWED_ORIGINS is unset or empty.
const DefaultCORSOrigin = "http://localhost:4200"

const (
	corsAllowMethods = "GET, POST, PUT, DELETE, OPTIONS"
	corsAllowHeaders = "Authorization, Content-Type"
	corsMaxAge       = "600"
)

// CORSConfig lists the browser origins allowed to call the API.
type CORSConfig struct {
	AllowedOrigins []string
	AllowAll       bool
}

// ParseAllowedOrigins parses a comma-separated origin list. Entries are trimmed
// (spaces and a trailing "/"), empty entries are dropped, and "*" allows every
// origin. An empty list falls back to DefaultCORSOrigin.
func ParseAllowedOrigins(raw string) CORSConfig {
	var cfg CORSConfig
	for _, entry := range strings.Split(raw, ",") {
		origin := strings.TrimSuffix(strings.TrimSpace(entry), "/")
		switch origin {
		case "":
			continue
		case "*":
			cfg.AllowAll = true
		default:
			cfg.AllowedOrigins = append(cfg.AllowedOrigins, origin)
		}
	}
	if !cfg.AllowAll && len(cfg.AllowedOrigins) == 0 {
		cfg.AllowedOrigins = []string{DefaultCORSOrigin}
	}
	return cfg
}

// CORSConfigFromEnv reads CORS_ALLOWED_ORIGINS and warns when it allows every origin.
func CORSConfigFromEnv() CORSConfig {
	cfg := ParseAllowedOrigins(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if cfg.AllowAll {
		log.Println("WARNING: CORS_ALLOWED_ORIGINS contains \"*\": any website can call this API from a browser. Do not use this in production.")
	}
	return cfg
}

func (cfg CORSConfig) allows(origin string) bool {
	if cfg.AllowAll {
		return true
	}
	for _, allowed := range cfg.AllowedOrigins {
		if origin == allowed {
			return true
		}
	}
	return false
}

// CORSMiddleware adds CORS headers for allowed origins and answers preflight
// requests with 204 before routing and auth run. Requests without an Origin
// header pass through unchanged.
func CORSMiddleware(cfg CORSConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			c.Next()
			return
		}

		h := c.Writer.Header()
		allowed := cfg.allows(origin)
		if cfg.AllowAll {
			h.Set("Access-Control-Allow-Origin", "*")
		} else {
			h.Add("Vary", "Origin")
			if allowed {
				h.Set("Access-Control-Allow-Origin", origin)
			}
		}

		if c.Request.Method == http.MethodOptions && c.GetHeader("Access-Control-Request-Method") != "" {
			if allowed {
				h.Set("Access-Control-Allow-Methods", corsAllowMethods)
				h.Set("Access-Control-Allow-Headers", corsAllowHeaders)
				h.Set("Access-Control-Max-Age", corsMaxAge)
			}
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
