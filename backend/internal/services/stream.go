package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"annotations/internal/api"
	"annotations/internal/media"
)

// Stream request paths.
const (
	StreamPath    = "/dzis/testStream"
	StreamHLSPath = "/dzis/testStream/hls/"
)

// s3StreamKeys maps the ?key= values to config stream names. Any other
// non-empty key means the ballast stream, as before.
var s3StreamKeys = map[string]string{
	"ballast": "ballast",
	"outland": "outland",
	"cal1":    "cal1",
	"cal2":    "cal2",
	"1":       "s3_rta1",
	"2":       "s3_rta2",
	"3":       "s3_rta3",
	"4":       "s3_rta4",
}

// StreamService resolves the live and recorded video sources the scanner
// page plays, and runs the DTG3 RTSP-to-HLS ffmpeg process.
type StreamService struct {
	streams map[string]string
	rtspURL string
	hlsDir  string
	ffmpeg  string
	starter media.Starter
	client  *http.Client

	// ReadyTimeout and PollInterval bound the wait for the DTG3 playlist.
	ReadyTimeout time.Duration
	PollInterval time.Duration

	mu   sync.Mutex
	dtg3 media.Process
}

// NewStreamService takes the configured stream URLs (config "streams"), the
// DTG3 camera's RTSP URL and the React build folder, under which the DTG3
// HLS files are served at /static/tempHls/.
func NewStreamService(streams map[string]string, rtspURL, buildDir, ffmpeg string, starter media.Starter) *StreamService {
	return &StreamService{
		streams:      streams,
		rtspURL:      rtspURL,
		hlsDir:       filepath.Join(buildDir, "static", "tempHls"),
		ffmpeg:       ffmpeg,
		starter:      starter,
		client:       &http.Client{},
		ReadyTimeout: 15 * time.Second,
		PollInterval: 250 * time.Millisecond,
	}
}

// Upstream is a resolved stream request.
type Upstream struct {
	URL string
	// Playlist marks the HLS playlist itself, which must not be cached.
	Playlist bool
}

// Resolve maps a /dzis/testStream request to the URL to fetch:
//
//   - ?type=s3 (any path): the recorded video, chosen by ?key=.
//   - /hls/?type=hls: the HLS playlist, or with derived=true the RTA
//     playlist chosen by ?rtaStreamKey=.
//   - /hls/<resource>: a segment, resolved against the plain HLS playlist
//     URL (hls.js drops the playlist's query string).
func (s *StreamService) Resolve(path string, q url.Values) (Upstream, error) {
	streamType := q.Get("type")
	switch {
	case streamType == "s3":
		return Upstream{URL: s.s3URL(q.Get("key"))}, nil
	case streamType == "hls" && path == StreamHLSPath:
		return Upstream{URL: s.playlistURL(q), Playlist: true}, nil
	case strings.HasPrefix(path, StreamHLSPath):
		resource := strings.TrimPrefix(path, StreamHLSPath)
		if resource == "" {
			return Upstream{}, api.NewError(api.ErrorTypeValidation, "Missing HLS resource")
		}
		playlist, err := url.Parse(s.playlistURL(q))
		if err != nil {
			return Upstream{}, api.WrapError(api.ErrorTypeInternal, err.Error(), err)
		}
		ref, err := url.Parse(resource)
		if err != nil {
			return Upstream{}, api.WrapError(api.ErrorTypeValidation, err.Error(), err)
		}
		return Upstream{URL: playlist.ResolveReference(ref).String()}, nil
	}
	return Upstream{}, api.NewError(api.ErrorTypeValidation, "Invalid stream request")
}

func (s *StreamService) s3URL(key string) string {
	if key == "" {
		return s.streams["default"]
	}
	if name, ok := s3StreamKeys[key]; ok {
		return s.streams[name]
	}
	return s.streams["ballast"]
}

func (s *StreamService) playlistURL(q url.Values) string {
	if q.Get("derived") != "true" {
		return s.streams["hls"]
	}
	switch key := q.Get("rtaStreamKey"); key {
	case "1", "2", "3", "4":
		return s.streams["hls_rta"+key]
	}
	return s.streams["hls_rta"]
}

// Fetch starts a GET of the upstream URL, forwarding a Range header. The
// request ends when ctx does, so a viewer leaving stops the download.
func (s *StreamService) Fetch(ctx context.Context, upstream, rangeHeader string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, upstream, nil)
	if err != nil {
		return nil, api.WrapError(api.ErrorTypeInternal, err.Error(), err)
	}
	if rangeHeader != "" {
		req.Header.Set("Range", rangeHeader)
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, api.WrapError(api.ErrorTypeUpstream, err.Error(), err)
	}
	return resp, nil
}

// StartDTG3 (re)starts ffmpeg converting the DTG3 RTSP feed to HLS files
// under the build folder and returns the playlist URL once it has segments.
// A running DTG3 stream is stopped first, so there is never more than one.
func (s *StreamService) StartDTG3(ctx context.Context, host string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopDTG3Locked()

	if err := os.MkdirAll(s.hlsDir, 0755); err != nil {
		return "", api.WrapError(api.ErrorTypeInternal, "Failed to create DTG3 HLS directory", err)
	}
	playlist := filepath.Join(s.hlsDir, "output.m3u8")
	proc, err := s.starter.Start(s.ffmpeg,
		"-i", s.rtspURL,
		"-c:v", "libx264",
		"-c:a", "copy",
		"-hls_time", "2",
		"-hls_list_size", "10",
		"-hls_flags", "delete_segments",
		"-start_number", "1",
		"-hls_segment_filename", filepath.Join(s.hlsDir, "output-%05d.ts"),
		playlist,
	)
	if err != nil {
		s.removeHLSDir()
		return "", api.WrapError(api.ErrorTypeInternal, "Failed to start DTG3 FFmpeg process", err)
	}
	s.dtg3 = proc

	if err := s.waitForPlaylist(ctx, playlist, proc); err != nil {
		slog.Error("DTG3 stream did not start", "rtsp", s.rtspURL, "error", err)
		s.stopDTG3Locked()
		return "", api.WrapError(api.ErrorTypeUpstream, "DTG3 HLS stream failed to start", err)
	}
	hlsURL := fmt.Sprintf("http://%s/static/tempHls/output.m3u8", host)
	slog.Info("DTG3 stream ready", "url", hlsURL)
	return hlsURL, nil
}

// waitForPlaylist polls until the playlist lists a segment, ffmpeg exits,
// the request is abandoned or ReadyTimeout passes.
func (s *StreamService) waitForPlaylist(ctx context.Context, playlist string, proc media.Process) error {
	deadline := time.NewTimer(s.ReadyTimeout)
	defer deadline.Stop()
	tick := time.NewTicker(s.PollInterval)
	defer tick.Stop()
	for {
		if data, err := os.ReadFile(playlist); err == nil {
			text := string(data)
			if strings.Contains(text, "#EXTM3U") && strings.Contains(text, "#EXTINF") {
				return nil
			}
		}
		select {
		case <-tick.C:
		case <-proc.Done():
			return errors.New("ffmpeg exited")
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return fmt.Errorf("no playlist within %v", s.ReadyTimeout)
		}
	}
}

// StopDTG3 stops the DTG3 stream, if one runs, and removes its HLS files.
func (s *StreamService) StopDTG3() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopDTG3Locked()
}

func (s *StreamService) stopDTG3Locked() {
	if s.dtg3 != nil {
		s.dtg3.Stop()
		s.dtg3 = nil
	}
	s.removeHLSDir()
}

func (s *StreamService) removeHLSDir() {
	if err := os.RemoveAll(s.hlsDir); err != nil {
		slog.Warn("remove DTG3 HLS folder", "error", err)
	}
}
