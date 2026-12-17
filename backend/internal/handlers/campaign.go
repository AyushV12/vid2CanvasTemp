package handlers

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"

	"annotations/internal/api"
	"annotations/internal/services"
)

// CampaignHandler serves the /campaigns/* routes with the legacy request
// fields and response shapes.
type CampaignHandler struct {
	service *services.CampaignService
}

func NewCampaignHandler(service *services.CampaignService) *CampaignHandler {
	return &CampaignHandler{service: service}
}

// List handles GET /campaigns/getAll.
func (h *CampaignHandler) List(w http.ResponseWriter, r *http.Request) {
	campaigns, err := h.service.List(r.Context())
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	api.WriteLegacyJSON(w, http.StatusOK, campaigns)
}

// Create handles POST /campaigns/create (campaign_name).
func (h *CampaignHandler) Create(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Create(r.Context(), r.FormValue("campaign_name")); err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	api.WriteLegacyJSON(w, http.StatusOK, "Campaign successfully created")
}

// Edit handles POST /campaigns/edit (campaign_name, new_campaign_name).
func (h *CampaignHandler) Edit(w http.ResponseWriter, r *http.Request) {
	err := h.service.Rename(r.Context(), r.FormValue("campaign_name"), r.FormValue("new_campaign_name"))
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	// The legacy route says "created" here too; the frontend ignores the text.
	api.WriteLegacyJSON(w, http.StatusOK, "Campaign successfully created")
}

// Delete handles POST /campaigns/delete (campaign_name).
func (h *CampaignHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Delete(r.Context(), r.FormValue("campaign_name")); err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	api.WriteLegacyJSON(w, http.StatusOK, "Campaign successfully deleted")
}

// Export handles POST /campaigns/export?campaign_name= and streams a zip.
func (h *CampaignHandler) Export(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("campaign_name")
	zipPath, err := h.service.Export(r.Context(), name)
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	sendZip(w, zipPath, name+".zip")
}

// Import handles POST /campaigns/import with a zip in the "file" field.
func (h *CampaignHandler) Import(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Failed to get uploaded file: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	destDir, err := h.service.Import(r.Context(), header.Filename, file)
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Uploaded and extracted to %s successfully", destDir)
}

// sendZip streams a zip file as an attachment.
func sendZip(w http.ResponseWriter, path, downloadName string) {
	f, err := os.Open(path)
	if err != nil {
		http.Error(w, "Failed to open zip: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer f.Close()
	w.Header().Set("Content-Disposition", "attachment; filename="+downloadName)
	w.Header().Set("Content-Type", "application/zip")
	if _, err := io.Copy(w, f); err != nil {
		slog.Error("sending zip failed", "file", path, "error", err)
	}
}
