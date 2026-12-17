package handlers

import (
	"net/http"

	"annotations/internal/api"
	"annotations/internal/media"
)

// ToolsHandler serves the tool checks the frontend runs on load.
type ToolsHandler struct {
	tools     media.Toolset
	csvSample string
}

// NewToolsHandler builds the handler. csvSample is the video
// /check-extractCSV uses when the request names none.
func NewToolsHandler(tools media.Toolset, csvSample string) *ToolsHandler {
	return &ToolsHandler{tools: tools, csvSample: csvSample}
}

// CheckTools handles GET /check-tools: each tool's version output by name.
func (h *ToolsHandler) CheckTools(w http.ResponseWriter, r *http.Request) {
	api.WriteLegacyJSON(w, http.StatusOK, h.tools.Check(r.Context()))
}

// CheckExtractCSV handles GET /check-extractCSV?path=, running extractCSV on
// path, or on the configured sample video. The answer is a JSON string in
// both cases, as before; the frontend only logs it.
func (h *ToolsHandler) CheckExtractCSV(w http.ResponseWriter, r *http.Request) {
	video := r.URL.Query().Get("path")
	if video == "" {
		video = h.csvSample
	}
	if video == "" {
		api.WriteLegacyJSON(w, http.StatusOK, "⚠️ Skipped: pass ?path= with a video, or set extract_csv_sample in config")
		return
	}
	api.WriteLegacyJSON(w, http.StatusOK, h.tools.CheckExtractCSV(r.Context(), video))
}
