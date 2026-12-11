package middleware

import (
	"net/http"
	"os"
	"strings"

	"go.laravel.com/web"
)

// CORS adds Cross-Origin Resource Sharing headers for separate API frontends
// (such as the standalone B2B Travel Agent Portal) and handles OPTIONS preflight.
type CORS struct{}

func (CORS) Handle(r *web.Request, next web.Next) *web.Response {
	origin := strings.TrimSpace(r.Header.Get("Origin"))
	if origin == "" || !strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/api" && !strings.HasPrefix(r.URL.Path, "/storage/") {
		return next(r)
	}

	if !isAllowedOrigin(origin) {
		return next(r)
	}

	if r.Method == http.MethodOptions {
		res := web.NoContent()
		applyCORSHeaders(res, origin)
		return res
	}

	res := next(r)
	applyCORSHeaders(res, origin)
	return res
}

func applyCORSHeaders(res *web.Response, origin string) {
	res.Header.Set("Access-Control-Allow-Origin", origin)
	res.Header.Set("Vary", "Origin")
	res.Header.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
	res.Header.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, X-Requested-With")
	res.Header.Set("Access-Control-Max-Age", "3600")
}

func isAllowedOrigin(origin string) bool {
	if configured := strings.TrimSpace(os.Getenv("CORS_ALLOWED_ORIGINS")); configured != "" {
		if configured == "*" {
			return true
		}
		for _, item := range strings.Split(configured, ",") {
			if strings.EqualFold(strings.TrimSpace(item), origin) {
				return true
			}
		}
		return false
	}

	// Default dev-friendly policy: allow localhost and 127.0.0.1 on any port.
	lower := strings.ToLower(origin)
	return strings.HasPrefix(lower, "http://localhost:") ||
		strings.HasPrefix(lower, "http://127.0.0.1:") ||
		lower == "http://localhost" ||
		lower == "http://127.0.0.1"
}
