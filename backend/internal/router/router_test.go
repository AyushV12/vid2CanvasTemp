package router

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"annotations/internal/config"
	"annotations/internal/handlers"
)

func TestRoutes(t *testing.T) {
	data, build := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(data, "camp", "d1"), 0755)
	os.WriteFile(filepath.Join(data, "camp", "d1", "d1.dzi"), []byte("<Image/>"), 0644)
	os.WriteFile(filepath.Join(build, "index.html"), []byte("<html>app</html>"), 0644)

	srv := httptest.NewServer(New(config.Config{DataPath: data, BuildDir: build}, Handlers{Health: handlers.NewHealthHandler(), Campaigns: handlers.NewCampaignHandler(nil)}))
	defer srv.Close()

	cases := []struct {
		method, path string
		status       int
		body         string
	}{
		{http.MethodGet, "/health", 200, `{"status":"ok"}`},
		{http.MethodPost, "/health", 200, `{"status":"ok"}`},
		{http.MethodGet, "/dzi_output/camp/d1/d1.dzi", 200, "<Image/>"},
		{http.MethodGet, "/", 200, "<html>app</html>"},
		{http.MethodGet, "/dzi_output/missing.dzi", 404, ""},
	}
	for _, c := range cases {
		req, _ := http.NewRequest(c.method, srv.URL+c.path, nil)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != c.status || (c.body != "" && strings.TrimSpace(string(body)) != c.body) {
			t.Errorf("%s %s = %d %q, want %d %q", c.method, c.path, resp.StatusCode, body, c.status, c.body)
		}
	}
}
