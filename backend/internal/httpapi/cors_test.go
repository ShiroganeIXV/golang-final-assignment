package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORSPreflight(t *testing.T) {
	api := newTestAPI(t)
	r, _ := NewRouter(Options{
		Services: api.svc, Ping: api.store.Ping,
		CORSOrigins: []string{"https://sachviet.vercel.app"},
	})
	for _, tc := range []struct {
		name, origin string
		status       int
	}{
		{"production frontend", "https://sachviet.vercel.app", http.StatusNoContent},
		{"unapproved preview", "https://sachviet-preview.vercel.app", http.StatusForbidden},
		{"different website", "https://untrusted.example", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, "/api/cart/items/1", nil)
			req.Header.Set("Origin", tc.origin)
			req.Header.Set("Access-Control-Request-Method", "PUT")
			req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != tc.status {
				t.Fatalf("preflight status = %d, want %d", w.Code, tc.status)
			}
			if tc.status != http.StatusNoContent {
				if origin := w.Header().Get("Access-Control-Allow-Origin"); origin != "" {
					t.Fatalf("unapproved origin was allowed: %q", origin)
				}
				return
			}
			if w.Header().Get("Access-Control-Allow-Origin") != tc.origin {
				t.Fatal("preflight must allow the exact frontend origin")
			}
			headers := strings.ToLower(w.Header().Get("Access-Control-Allow-Headers"))
			if !strings.Contains(headers, "authorization") || !strings.Contains(headers, "content-type") {
				t.Fatalf("missing required headers: %s", headers)
			}
			if !strings.Contains(w.Header().Get("Access-Control-Allow-Methods"), "PUT") {
				t.Fatal("PUT must be allowed")
			}
			if w.Header().Get("Access-Control-Allow-Credentials") != "" {
				t.Fatal("Bearer authentication does not need cross-site cookies")
			}
		})
	}
}

func TestCORSPreservesAuthenticationErrors(t *testing.T) {
	api := newTestAPI(t)
	r, _ := NewRouter(Options{
		Services: api.svc, Ping: api.store.Ping,
		CORSOrigins: []string{"https://sachviet.vercel.app"},
	})
	req := httptest.NewRequest(http.MethodGet, "/api/cart", nil)
	req.Header.Set("Origin", "https://sachviet.vercel.app")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing token must return 401, got %d", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "https://sachviet.vercel.app" {
		t.Fatal("browser must be able to read the 401 response")
	}
}
