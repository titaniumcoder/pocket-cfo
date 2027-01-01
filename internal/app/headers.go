package app

import (
	"net/http"
	"strings"
)

func withSecurityHeaders(address string, next http.Handler) http.Handler {
	https := strings.HasPrefix(address, "https://")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if https {
			// One year. No includeSubDomains and no preload: the rule is for this address only, not
			// for the others under titaniumcoder.com.
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}
