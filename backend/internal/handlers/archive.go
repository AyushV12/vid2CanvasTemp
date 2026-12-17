package handlers

import (
	"net/http"

	"annotations/internal/api"
	"annotations/internal/services"
)

// ArchiveHandler serves /downloadZip and /uploadZip, which move single DZIs
// in and out of the dzi_output folder.
type ArchiveHandler struct {
	service *services.DziService
}

func NewArchiveHandler(service *services.DziService) *ArchiveHandler {
	return &ArchiveHandler{service: service}
}

// DownloadZip handles GET /downloadZip?name= and streams the DZI as a zip.
func (h *ArchiveHandler) DownloadZip(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	zipPath, err := h.service.DownloadOutput(r.Context(), name)
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	sendZip(w, zipPath, name+".zip")
}

// UploadZip handles POST /uploadZip with a DZI zip in "zipFile" and answers
// the DZI's info JSON.
func (h *ArchiveHandler) UploadZip(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		http.Error(w, "Failed to parse form data", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("zipFile")
	if err != nil {
		http.Error(w, "Failed to read zip file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	info, err := h.service.UploadOutput(r.Context(), header.Filename, file)
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	api.WriteLegacyJSON(w, http.StatusOK, info)
}
