package handlers

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"annotations/internal/config"
	"annotations/internal/media"
	"annotations/internal/services"
)

// streamUpstream serves every path except ones containing "missing", with
// fixed caching headers so the proxied headers can be compared.
func streamUpstream() *httptest.Server {
	modified := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "missing") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Header().Set("Cache-Control", "max-age=60")
		http.ServeContent(w, r, r.URL.Path, modified, strings.NewReader("content of "+r.URL.Path))
	}))
}

// streamConfigJSON is a config.json with every legacy stream field pointing
// at upstream u.
func streamConfigJSON(u string) string {
	return `{"data_path":"d","stream_url":"` + u + `/default.mp4","stream_url_ballast":"` + u + `/ballast.mp4",
		"stream_url_outland":"` + u + `/outland.mp4","stream_url_cal1":"` + u + `/missing.mp4",
		"stream_url_s3_rta1":"` + u + `/rta1.mp4","stream_url_s3_rta2":"` + u + `/rta2.mp4","stream_url_s3_rta3":"` + u + `/rta3.mp4","stream_url_s3_rta4":"` + u + `/rta4.mp4",
		"stream_url_hls":"` + u + `/hls/stream.m3u8","stream_url_hls_rta":"` + u + `/rta/stream.m3u8",
		"stream_url_hls_rta1":"` + u + `/rta1/s.m3u8","stream_url_hls_rta2":"` + u + `/rta2/s.m3u8","stream_url_hls_rta3":"` + u + `/rta3/s.m3u8","stream_url_hls_rta4":"` + u + `/rta4/s.m3u8"}`
}

// runStreamScript requests every stream key and HLS form through h.
func runStreamScript(upstreamURL string, h http.HandlerFunc) string {
	cases := []struct{ target, rangeHeader string }{
		{target: "/dzis/testStream?type=s3"},
		{target: "/dzis/testStream?type=s3", rangeHeader: "bytes=3-9"},
		{target: "/dzis/testStream?type=s3&key=ballast"},
		{target: "/dzis/testStream?type=s3&key=outland"},
		{target: "/dzis/testStream?type=s3&key=cal1"},
		{target: "/dzis/testStream?type=s3&key=cal2"},
		{target: "/dzis/testStream?derived=true&type=s3&key=1"},
		{target: "/dzis/testStream?derived=true&type=s3&key=4"},
		{target: "/dzis/testStream?type=s3&key=other"},
		{target: "/dzis/testStream/hls/?type=s3"},
		{target: "/dzis/testStream/hls/?type=hls"},
		{target: "/dzis/testStream/hls/?type=hls&derived=true"},
		{target: "/dzis/testStream/hls/?type=hls&derived=true&rtaStreamKey=2"},
		{target: "/dzis/testStream/hls/?type=hls&derived=true&rtaStreamKey=9"},
		{target: "/dzis/testStream/hls/stream-800.ts"},
		{target: "/dzis/testStream/hls/sub/seg.ts", rangeHeader: "bytes=0-4"},
		{target: "/dzis/testStream/hls/missing.ts"},
		{target: "/dzis/testStream/hls/"},
		{target: "/dzis/testStream?type=hls"},
		{target: "/dzis/testStream"},
	}
	headers := []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Last-Modified", "ETag", "Cache-Control", "Access-Control-Allow-Origin"}
	var snap snapshot
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodGet, c.target, nil)
		if c.rangeHeader != "" {
			req.Header.Set("Range", c.rangeHeader)
		}
		rec := httptest.NewRecorder()
		h(rec, req)
		snap.step(fmt.Sprintf("%s range=%q", c.target, c.rangeHeader))
		snap.response(rec, upstreamURL, headers...)
	}
	return snap.String()
}

func TestStreamGolden(t *testing.T) {
	upstream := streamUpstream()
	defer upstream.Close()
	dir := t.TempDir()
	write(t, dir, config.FileName, streamConfigJSON(upstream.URL))
	cfg, err := config.LoadFrom(dir, func(string) (string, bool) { return "", false })
	if err != nil {
		t.Fatal(err)
	}
	h := NewStreamHandler(services.NewStreamService(cfg.Streams, cfg.RtspURL, t.TempDir(), "ffmpeg", media.ExecStarter{}))
	checkGolden(t, "stream", runStreamScript(upstream.URL, h.TestStream))
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}
