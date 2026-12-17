package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"annotations/internal/media"
	"annotations/internal/services"
)

type playlistStarter struct{ stopped chan struct{} }

func (s *playlistStarter) Start(name string, args ...string) (media.Process, error) {
	os.WriteFile(args[len(args)-1], []byte("#EXTM3U\n#EXTINF:2,\na.ts\n"), 0644)
	return &stoppable{done: s.stopped}, nil
}

type stoppable struct {
	done chan struct{}
	once sync.Once
}

func (p *stoppable) Stop()                 { p.once.Do(func() { close(p.done) }) }
func (p *stoppable) Done() <-chan struct{} { return make(chan struct{}) }

func TestDTG3StartAndStop(t *testing.T) {
	starter := &playlistStarter{stopped: make(chan struct{})}
	service := services.NewStreamService(nil, "rtsp://cam", t.TempDir(), "ffmpeg", starter)
	service.PollInterval = time.Millisecond
	h := NewStreamHandler(service)

	rec := httptest.NewRecorder()
	h.TestStream(rec, httptest.NewRequest(http.MethodGet, "http://example:8081/dzis/testStream?type=dtg3", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "{\"hlsUrl\":\"http://example:8081/static/tempHls/output.m3u8\"}\n" ||
		rec.Header().Get("Content-Type") != "application/json" || rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("start: %d %q %v", rec.Code, rec.Body.String(), rec.Header())
	}

	// The scanner page calls this when it stops the DTG3 stream. The legacy
	// server had no stop and answered 400 Missing HLS resource.
	rec = httptest.NewRecorder()
	h.TestStream(rec, httptest.NewRequest(http.MethodGet, "/dzis/testStream/hls/?type=hlsStop", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("stop: %d %q", rec.Code, rec.Body.String())
	}
	select {
	case <-starter.stopped:
	default:
		t.Fatal("ffmpeg not stopped")
	}
}
