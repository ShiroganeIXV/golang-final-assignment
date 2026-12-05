package config

import "testing"

func TestHTTPListenAddress(t *testing.T) {
	// Do not let a developer's local .env override the isolated test environment.
	t.Chdir(t.TempDir())
	t.Setenv("DATABASE_URL", "postgresql://example.invalid/test")
	t.Setenv("JWT_SECRET", "deployment-test-secret-at-least-32-characters")
	for _, tc := range []struct {
		name, port, addr, want string
	}{
		{"local default", "", "", ":8080"},
		{"Render assigned port", "10000", "", ":10000"},
		{"explicit override", "10000", ":8081", ":8081"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PORT", tc.port)
			t.Setenv("HTTP_ADDR", tc.addr)
			cfg, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if cfg.HTTPAddr != tc.want {
				t.Fatalf("HTTPAddr = %q, want %q", cfg.HTTPAddr, tc.want)
			}
		})
	}
}
