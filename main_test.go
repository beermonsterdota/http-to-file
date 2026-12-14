package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestFetchHeaders(t *testing.T) {
	for _, tc := range []struct {
		name, headers, host, auth, custom, agent string
	}{
		{name: "without headers"},
		{
			name: "configured headers",
			headers: `[headers]
authorization = "Bearer test"
"X-Client.Id" = "example"
User-Agent = "custom-agent"
hOsT = "virtual.example"`,
			host: "virtual.example", auth: "Bearer test", custom: "example", agent: "custom-agent",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.host != "" && r.Host != tc.host {
					t.Errorf("Host = %q, want %q", r.Host, tc.host)
				}
				if got := r.Header.Get("Authorization"); got != tc.auth {
					t.Errorf("Authorization = %q, want %q", got, tc.auth)
				}
				if got := r.Header.Get("X-Client.Id"); got != tc.custom {
					t.Errorf("X-Client.Id = %q, want %q", got, tc.custom)
				}
				if tc.agent != "" && r.UserAgent() != tc.agent {
					t.Errorf("User-Agent = %q, want %q", r.UserAgent(), tc.agent)
				}
				fmt.Fprint(w, "ok")
			}))
			defer server.Close()

			path := filepath.Join(t.TempDir(), "config.toml")
			data := fmt.Sprintf("url = %q\nfile = \"out\"\n%s", server.URL, tc.headers)
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			cfg, _, err := loadConfig(path)
			if err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if err := fetchToFile(server.Client(), cfg); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestExampleConfig(t *testing.T) {
	cfg, _, err := loadConfig("config.example.toml")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Headers["Accept"] != "text/html" {
		t.Error("expected an active Accept header in the release config")
	}
}
