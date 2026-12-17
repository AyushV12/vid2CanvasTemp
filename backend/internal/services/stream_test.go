package services

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"annotations/internal/api"
	"annotations/internal/media"
)

type fakeProcess struct {
	done    chan struct{}
	stopped bool
	once    sync.Once
}

func (p *fakeProcess) Stop() {
	p.stopped = true
	p.once.Do(func() { close(p.done) })
}
func (p *fakeProcess) Done() <-chan struct{} { return p.done }

// fakeStarter records starts. With writePlaylist it writes a playlist with a
// segment, as ffmpeg does once the camera feed arrives.
type fakeStarter struct {
	writePlaylist bool
	exitAtOnce    bool
	fail          bool
	args          [][]string
	procs         []*fakeProcess
}

func (f *fakeStarter) Start(name string, args ...string) (media.Process, error) {
	if f.fail {
		return nil, errors.New("not found")
	}
	f.args = append(f.args, append([]string{name}, args...))
	p := &fakeProcess{done: make(chan struct{})}
	f.procs = append(f.procs, p)
	if f.exitAtOnce {
		p.Stop()
	}
	if f.writePlaylist {
		playlist := args[len(args)-1]
		go func() {
			time.Sleep(20 * time.Millisecond)
			os.WriteFile(playlist, []byte("#EXTM3U\n#EXTINF:2.0,\noutput-00001.ts\n"), 0644)
		}()
	}
	return p, nil
}

func newStreamService(t *testing.T, starter *fakeStarter) (*StreamService, string) {
	t.Helper()
	build := t.TempDir()
	s := NewStreamService(nil, "rtsp://cam/live", build, "ffmpeg", starter)
	s.ReadyTimeout = 300 * time.Millisecond
	s.PollInterval = 5 * time.Millisecond
	return s, filepath.Join(build, "static", "tempHls")
}

func TestStartDTG3(t *testing.T) {
	starter := &fakeStarter{writePlaylist: true}
	s, hlsDir := newStreamService(t, starter)

	url, err := s.StartDTG3(context.Background(), "localhost:8081")
	if err != nil || url != "http://localhost:8081/static/tempHls/output.m3u8" {
		t.Fatalf("StartDTG3 = %q, %v", url, err)
	}
	want := "ffmpeg -i rtsp://cam/live -c:v libx264 -c:a copy -hls_time 2 -hls_list_size 10 -hls_flags delete_segments -start_number 1 -hls_segment_filename " +
		filepath.Join(hlsDir, "output-%05d.ts") + " " + filepath.Join(hlsDir, "output.m3u8")
	if got := strings.Join(starter.args[0], " "); got != want {
		t.Fatalf("args:\n got %s\nwant %s", got, want)
	}

	// A second start replaces the first stream, and the old playlist is
	// gone before the new ffmpeg starts, so it cannot count as ready.
	os.WriteFile(filepath.Join(hlsDir, "stale.ts"), nil, 0644)
	if _, err := s.StartDTG3(context.Background(), "h"); err != nil {
		t.Fatal(err)
	}
	if !starter.procs[0].stopped || starter.procs[1].stopped {
		t.Fatalf("stopped: first %v, second %v", starter.procs[0].stopped, starter.procs[1].stopped)
	}
	if _, err := os.Stat(filepath.Join(hlsDir, "stale.ts")); err == nil {
		t.Fatal("old HLS files kept")
	}

	s.StopDTG3()
	if !starter.procs[1].stopped {
		t.Fatal("StopDTG3 left ffmpeg running")
	}
	if _, err := os.Stat(hlsDir); err == nil {
		t.Fatal("StopDTG3 left the HLS folder")
	}
}

func TestStartDTG3Failures(t *testing.T) {
	cases := map[string]struct {
		starter *fakeStarter
		status  int
		message string
	}{
		"no playlist":  {&fakeStarter{}, http.StatusBadGateway, "DTG3 HLS stream failed to start"},
		"ffmpeg exits": {&fakeStarter{exitAtOnce: true}, http.StatusBadGateway, "DTG3 HLS stream failed to start"},
		"cannot start": {&fakeStarter{fail: true}, http.StatusInternalServerError, "Failed to start DTG3 FFmpeg process"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			s, hlsDir := newStreamService(t, c.starter)
			started := time.Now()
			_, err := s.StartDTG3(context.Background(), "h")
			if api.StatusCode(err) != c.status || api.PublicMessage(err) != c.message {
				t.Fatalf("err = %v (%d)", err, api.StatusCode(err))
			}
			if name == "ffmpeg exits" && time.Since(started) > 200*time.Millisecond {
				t.Fatal("waited for the timeout after ffmpeg exited")
			}
			for _, p := range c.starter.procs {
				if !p.stopped {
					t.Fatal("ffmpeg left running")
				}
			}
			if _, err := os.Stat(hlsDir); err == nil {
				t.Fatal("HLS folder left behind")
			}
		})
	}
}

func TestResolveSegmentUsesPlainPlaylist(t *testing.T) {
	s := NewStreamService(map[string]string{"hls": "http://h/hls/stream.m3u8", "hls_rta": "http://r/rta/s.m3u8"}, "", t.TempDir(), "ffmpeg", &fakeStarter{})
	up, err := s.Resolve(StreamHLSPath+"seg-1.ts", nil)
	if err != nil || up.URL != "http://h/hls/seg-1.ts" || up.Playlist {
		t.Fatalf("Resolve = %+v, %v", up, err)
	}
}
