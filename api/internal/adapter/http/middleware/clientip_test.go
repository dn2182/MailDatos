package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTrustedRealIP(t *testing.T) {
	tests := []struct {
		name, remote, header, proto, want, wantProto string
	}{
		{"loopback proxy", "127.0.0.1:4321", "203.0.113.8", "https", "203.0.113.8:4321", "https"},
		{"public peer cannot spoof", "198.51.100.4:4321", "203.0.113.8", "https", "198.51.100.4:4321", ""},
		{"invalid header ignored", "127.0.0.1:4321", "not-an-ip", "https", "127.0.0.1:4321", "https"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remote
			req.Header.Set("X-Real-IP", tt.header)
			req.Header.Set("X-Forwarded-Proto", tt.proto)
			TrustedRealIP(http.HandlerFunc(func(_ http.ResponseWriter, got *http.Request) {
				if got.RemoteAddr != tt.want {
					t.Fatalf("RemoteAddr = %q, want %q", got.RemoteAddr, tt.want)
				}
				if proto := got.Header.Get("X-Forwarded-Proto"); proto != tt.wantProto {
					t.Fatalf("X-Forwarded-Proto = %q, want %q", proto, tt.wantProto)
				}
			})).ServeHTTP(httptest.NewRecorder(), req)
		})
	}
}
