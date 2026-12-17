package router

import (
	"net/http"

	"annotations/internal/config"
	"annotations/internal/handlers"
	"annotations/internal/middleware"
)

type Handlers struct {
	Health    *handlers.HealthHandler
	Campaigns *handlers.CampaignHandler
	Dzis      *handlers.DziHandler
	Streams   *handlers.StreamHandler
	Archives  *handlers.ArchiveHandler
	Tools     *handlers.ToolsHandler
}

// New builds the HTTP handler. Legacy routes are registered without a method
// so they accept whatever the frontend sends today; new routes use method
// patterns such as "GET /api/...".
func New(cfg config.Config, h Handlers) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", h.Health.GetHealth)
	mux.HandleFunc("/check-tools", h.Tools.CheckTools)
	mux.HandleFunc("/check-extractCSV", h.Tools.CheckExtractCSV)
	mux.HandleFunc("/downloadZip", h.Archives.DownloadZip)
	mux.HandleFunc("/uploadZip", h.Archives.UploadZip)

	mux.HandleFunc("/campaigns/getAll", h.Campaigns.List)
	mux.HandleFunc("/campaigns/create", h.Campaigns.Create)
	mux.HandleFunc("/campaigns/edit", h.Campaigns.Edit)
	mux.HandleFunc("/campaigns/delete", h.Campaigns.Delete)
	mux.HandleFunc("/campaigns/export", h.Campaigns.Export)
	mux.HandleFunc("/campaigns/import", h.Campaigns.Import)

	mux.HandleFunc("/dzis/create", h.Dzis.Create)
	mux.HandleFunc("/dzis/createFromFolder", h.Dzis.CreateFromFolder)
	mux.HandleFunc("/dzis/edit", h.Dzis.Edit)
	mux.HandleFunc("/dzis/delete", h.Dzis.Delete)
	mux.HandleFunc("/dzis/export", h.Dzis.Export)
	mux.HandleFunc("/dzis/import", h.Dzis.Import)
	mux.HandleFunc("/dzis/exportCsv", h.Dzis.ExportCsv)
	mux.HandleFunc("/dzis/testStream", h.Streams.TestStream)
	mux.HandleFunc("/dzis/testStream/hls/", h.Streams.TestStream)

	// Files under data_path, despite the prefix name (the viewer loads
	// /dzi_output/<campaign>/<dzi>/<dzi>.dzi).
	mux.Handle("/dzi_output/", http.StripPrefix("/dzi_output/", http.FileServer(http.Dir(cfg.DataPath))))

	// React build.
	mux.Handle("/", http.FileServer(http.Dir(cfg.BuildDir)))

	var handler http.Handler = mux
	handler = middleware.Logging(handler)
	handler = middleware.Recovery(handler)
	return handler
}
