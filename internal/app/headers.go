package app

import (
	"net/http"
	"strings"
)

var securityHeaders = map[string]string{
	// img-src: browsers ask for /favicon.ico by themselves. connect-src: pages may ask the app
	// itself, which only a script can do.
	// form-action: Chrome and Safari also apply it to the redirects after a form, and "Log in" and
	// "Log out" are forms. Both lead to WorkOS: api.workos.com, and from there to its login page,
	// which has its own address below authkit.app in each WorkOS environment. A missing address
	// locks everyone out.
	"Content-Security-Policy": "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; " +
		"form-action 'self' https://api.workos.com https://*.authkit.app; " +
		"base-uri 'none'; frame-ancestors 'none'; require-trusted-types-for 'script'",
	"Integrity-Policy":       "blocked-destinations=(script style)",
	"X-Content-Type-Options": "nosniff",
	// For browsers that do not know frame-ancestors.
	"X-Frame-Options": "DENY",
	"Referrer-Policy": "strict-origin-when-cross-origin",
	"Permissions-Policy": "accelerometer=(), bluetooth=(), camera=(), display-capture=(), " +
		"geolocation=(), gyroscope=(), hid=(), idle-detection=(), local-fonts=(), magnetometer=(), " +
		"microphone=(), midi=(), payment=(), screen-wake-lock=(), serial=(), usb=(), " +
		"xr-spatial-tracking=()",
	"Cross-Origin-Opener-Policy":   "same-origin",
	"Cross-Origin-Embedder-Policy": "require-corp",
	"Cross-Origin-Resource-Policy": "same-origin",
}

func withSecurityHeaders(address string, next http.Handler) http.Handler {
	https := strings.HasPrefix(address, "https://")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for name, value := range securityHeaders {
			w.Header().Set(name, value)
		}
		if https {
			// One year. No includeSubDomains and no preload: the rule is for this address only, not
			// for the others under titaniumcoder.com.
			w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		}
		next.ServeHTTP(w, r)
	})
}
