package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"go.laravel.com/web"
)

// CacheHeaders enforces stateless HTTP caching and conditional revalidation:
//   - Content-hashed Vite bundles (/build/assets/*): immutable 1-year browser cache.
//   - Authenticated pages & APIs: private, no-cache, must-revalidate (never cached by shared proxies,
//     always revalidatable via stateless ETag / If-None-Match -> 304 Not Modified).
//   - Stateless SHA-256 ETag on buffered 200 GET/HEAD responses (zero server-side cache state).
type CacheHeaders struct{}

func (CacheHeaders) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	if res == nil {
		return nil
	}

	path := r.URL.Path

	if strings.HasPrefix(path, "/build/assets/") {
		if res.Header.Get("Cache-Control") == "" {
			res.Header.Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		return res
	}

	if res.Header.Get("Cache-Control") == "" {
		if strings.HasPrefix(path, "/admin") ||
			strings.HasPrefix(path, "/hotelier") ||
			strings.HasPrefix(path, "/hotels") ||
			strings.HasPrefix(path, "/account") ||
			strings.HasPrefix(path, "/me") ||
			(strings.HasPrefix(path, "/api/v1/") && path != "/api/v1/branding") {
			res.Header.Set("Cache-Control", "private, no-cache, must-revalidate")
		}
	}

	// Stateless ETag + 304 Not Modified for buffered 200 GET/HEAD responses.
	status := res.Status
	if status == 0 {
		status = http.StatusOK
	}
	if (r.Method == http.MethodGet || r.Method == http.MethodHead) && status == http.StatusOK && len(res.Body) > 0 {
		etag := res.Header.Get("ETag")
		if etag == "" {
			sum := sha256.Sum256(res.Body)
			etag = `"` + hex.EncodeToString(sum[:8]) + `"`
			res.Header.Set("ETag", etag)
		}
		if etagMatches(r.Header.Get("If-None-Match"), etag) {
			res.Status = http.StatusNotModified
			res.Body = nil
			res.Header.Del("Content-Length")
		}
	}

	return res
}

func etagMatches(headerVal, etag string) bool {
	if strings.TrimSpace(headerVal) == "" {
		return false
	}
	target := strings.Trim(strings.TrimPrefix(etag, "W/"), `"`)
	for _, candidate := range strings.Split(headerVal, ",") {
		c := strings.TrimSpace(candidate)
		if c == "*" || c == etag {
			return true
		}
		if strings.Trim(strings.TrimPrefix(c, "W/"), `"`) == target {
			return true
		}
	}
	return false
}

