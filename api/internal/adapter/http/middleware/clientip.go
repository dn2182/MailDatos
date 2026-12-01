package middleware

import (
	"net"
	"net/http"
)

// TrustedRealIP accepts nginx's X-Real-IP only when the immediate peer is
// loopback. Public clients therefore cannot spoof the address used by the
// application ban system, while the installer-managed local reverse proxy can
// still pass the original client address.
func TrustedRealIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, port, err := net.SplitHostPort(r.RemoteAddr)
		if err == nil {
			peer := net.ParseIP(host)
			if peer != nil && peer.IsLoopback() {
				if forwarded := net.ParseIP(r.Header.Get("X-Real-IP")); forwarded != nil {
					r.RemoteAddr = net.JoinHostPort(forwarded.String(), port)
				}
			} else {
				r.Header.Del("X-Real-IP")
				r.Header.Del("X-Forwarded-For")
				r.Header.Del("X-Forwarded-Proto")
			}
		}
		next.ServeHTTP(w, r)
	})
}

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

// LimitRequestBody applies a coarse API-wide ceiling. Endpoints with smaller
// limits (notably webhooks) apply their own tighter MaxBytesReader.
func LimitRequestBody(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}
