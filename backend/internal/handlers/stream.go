package handlers

import (
	"io"
	"log/slog"
	"net/http"

	"annotations/internal/api"
	"annotations/internal/services"
)

// StreamHandler serves /dzis/testStream and /dzis/testStream/hls/.
type StreamHandler struct {
	service *services.StreamService
}

func NewStreamHandler(service *services.StreamService) *StreamHandler {
	return &StreamHandler{service: service}
}

// proxiedHeaders are copied from the upstream response.
var proxiedHeaders = []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Last-Modified", "ETag", "Cache-Control"}

// TestStream proxies recorded and HLS streams (?type=s3, ?type=hls and HLS
// segments), starts the DTG3 stream (?type=dtg3) and stops it
// (?type=hlsStop).
func (h *StreamHandler) TestStream(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	switch q.Get("type") {
	case "dtg3":
		hlsURL, err := h.service.StartDTG3(r.Context(), r.Host)
		if err != nil {
			api.WriteLegacyError(w, err)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		api.WriteLegacyJSON(w, http.StatusOK, map[string]string{"hlsUrl": hlsURL})
		return
	case "hlsStop":
		h.service.StopDTG3()
		w.Header().Set("Access-Control-Allow-Origin", "*")
		api.WriteLegacyJSON(w, http.StatusOK, "DTG3 stream stopped")
		return
	}

	upstream, err := h.service.Resolve(r.URL.Path, q)
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	slog.Debug("proxying stream", "path", r.URL.Path, "upstream", upstream.URL)
	resp, err := h.service.Fetch(r.Context(), upstream.URL, r.Header.Get("Range"))
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		http.Error(w, "Failed to fetch upstream stream", resp.StatusCode)
		return
	}

	for _, name := range proxiedHeaders {
		if v := resp.Header.Get(name); v != "" {
			w.Header().Set(name, v)
		}
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if upstream.Playlist {
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	}
	w.WriteHeader(resp.StatusCode)
	if _, err := io.Copy(w, resp.Body); err != nil {
		slog.Debug("stream copy ended", "error", err)
	}
}
