package handlers

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"annotations/internal/api"
	"annotations/internal/models"
	"annotations/internal/services"
)

// DziHandler serves the /dzis/* routes with the legacy request fields and
// response shapes.
type DziHandler struct {
	service *services.DziService
}

func NewDziHandler(service *services.DziService) *DziHandler {
	return &DziHandler{service: service}
}

// Create handles POST /dzis/create. See docs/refactor/api-contract.md for
// the fields.
func (h *DziHandler) Create(w http.ResponseWriter, r *http.Request) {
	in, err := parseCreateDzi(r, false)
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	h.create(w, r, in)
}

// CreateFromFolder handles POST /dzis/createFromFolder: the same build, from
// the videos in source_folder instead of uploads.
func (h *DziHandler) CreateFromFolder(w http.ResponseWriter, r *http.Request) {
	in, err := parseCreateDzi(r, true)
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	h.create(w, r, in)
}

func (h *DziHandler) create(w http.ResponseWriter, r *http.Request, in services.CreateDziInput) {
	info, err := h.service.Create(r.Context(), in)
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	api.WriteLegacyJSON(w, http.StatusOK, info)
}

// Edit handles POST /dzis/edit (campaign_name, dzi_name, new_dzi_name,
// row_val, col_val).
func (h *DziHandler) Edit(w http.ResponseWriter, r *http.Request) {
	campaign, oldName := r.FormValue("campaign_name"), r.FormValue("dzi_name")
	if campaign == "" || oldName == "" {
		api.WriteLegacyError(w, api.NewError(api.ErrorTypeInternal, "Failed to parse names"))
		return
	}
	newName, row, col := r.FormValue("new_dzi_name"), r.FormValue("row_val"), r.FormValue("col_val")
	rowVal, err1 := strconv.ParseFloat(row, 32)
	colVal, err2 := strconv.ParseFloat(col, 32)
	if newName == "" || row == "" || col == "" || err1 != nil || err2 != nil {
		api.WriteLegacyError(w, api.NewError(api.ErrorTypeInternal, "Failed to parse meta data"))
		return
	}
	if err := h.service.Edit(r.Context(), campaign, oldName, newName, rowVal, colVal); err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	// The legacy route says "deleted" here too.
	api.WriteLegacyJSON(w, http.StatusOK, "Dzi successfully deleted")
}

// Delete handles POST /dzis/delete (campaign_name, dzi_name).
func (h *DziHandler) Delete(w http.ResponseWriter, r *http.Request) {
	campaign, name := r.FormValue("campaign_name"), r.FormValue("dzi_name")
	if campaign == "" || name == "" {
		api.WriteLegacyError(w, api.NewError(api.ErrorTypeInternal, "Failed to parse names"))
		return
	}
	if err := h.service.Delete(r.Context(), campaign, name); err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	api.WriteLegacyJSON(w, http.StatusOK, "Dzi successfully deleted")
}

// Export handles POST /dzis/export?campaign_name=&dzi_name= and streams a zip.
func (h *DziHandler) Export(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("dzi_name")
	zipPath, err := h.service.Export(r.Context(), r.URL.Query().Get("campaign_name"), name)
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	sendZip(w, zipPath, name+".zip")
}

// Import handles POST /dzis/import (campaign_name, and a zip in "file").
func (h *DziHandler) Import(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		http.Error(w, "Failed to parse form: "+err.Error(), http.StatusBadRequest)
		return
	}
	campaign := r.FormValue("campaign_name")
	if campaign == "" {
		http.Error(w, "Missing campaign_name in form data", http.StatusBadRequest)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Failed to read uploaded file: "+err.Error(), http.StatusBadRequest)
		return
	}
	defer file.Close()

	destDir, err := h.service.Import(r.Context(), campaign, header.Filename, file)
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	// The body is plain text despite the content type, as before.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Uploaded and extracted to %s successfully", destDir)
}

// ExportCsv handles GET /dzis/exportCsv?campaign_name=&dzi_name=&csv_name=.
func (h *DziHandler) ExportCsv(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	campaign, name, csvName := q.Get("campaign_name"), q.Get("dzi_name"), q.Get("csv_name")
	if campaign == "" || name == "" || csvName == "" {
		http.Error(w, "Missing required query parameters", http.StatusBadRequest)
		return
	}
	path, err := h.service.CSVPath(r.Context(), campaign, name, csvName)
	if err != nil {
		api.WriteLegacyError(w, err)
		return
	}
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", csvName))
	w.Header().Set("Content-Type", "text/csv")
	http.ServeFile(w, r, path)
}

// parseCreateDzi reads a create form. Checks run in the legacy order with
// the legacy messages and statuses (mostly 500), so the first problem
// reported is the one the old server reported. Nothing is written to disk
// until the whole request has parsed.
func parseCreateDzi(r *http.Request, fromFolder bool) (services.CreateDziInput, error) {
	internal := func(msg string) error { return api.NewError(api.ErrorTypeInternal, msg) }
	var in services.CreateDziInput

	in.Debug, _ = strconv.ParseBool(r.FormValue("debug_mode"))
	if fromFolder {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			return in, api.NewError(api.ErrorTypeValidation, "Failed to parse multipart form")
		}
	}
	if !in.Debug {
		in.Campaign = r.FormValue("campaign_name")
		in.Name = r.FormValue("new_dzi_name")
		row, col := r.FormValue("row_val"), r.FormValue("col_val")
		if in.Campaign == "" || in.Name == "" || row == "" || col == "" {
			return in, internal("Failed to parse dzi meta values")
		}
		var err1, err2 error
		// 32-bit parsing, as the legacy server stored these values.
		in.RowVal, err1 = strconv.ParseFloat(row, 32)
		in.ColVal, err2 = strconv.ParseFloat(col, 32)
		if err1 != nil || err2 != nil {
			return in, internal("Failed to parse dzi meta values")
		}
	}

	if fromFolder {
		in.SourceFolder = r.FormValue("source_folder")
		if in.SourceFolder == "" {
			return in, api.NewError(api.ErrorTypeValidation, "Failed to load videos from folder: source_folder is required")
		}
		reverse, err := indexedValues(r.MultipartForm.Value, "reverse", strconv.ParseBool)
		if err != nil {
			return in, api.NewError(api.ErrorTypeValidation, "Failed to load videos from folder: "+err.Error())
		}
		in.Reverse = reverse
	} else {
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			return in, internal("Failed to save uploaded videos")
		}
		videos, err := indexedFiles(r.MultipartForm.File, "video")
		if err != nil {
			return in, internal("Failed to save uploaded videos")
		}
		in.Videos = videos
	}

	mode, err := strconv.Atoi(r.FormValue("dzi_meta_data"))
	if err != nil {
		return in, internal("Failed to fetch dziMetaData")
	}
	if mode < services.ModeCSV || mode > services.ModeExtractedCSV {
		return in, api.NewError(api.ErrorTypeValidation, "Invalid value for dziMetaData")
	}
	in.Mode = mode

	values := r.MultipartForm.Value
	switch mode {
	case services.ModeCSV, services.ModeCSVWithOffsets:
		if in.CSVs, err = indexedFiles(r.MultipartForm.File, "csv"); err != nil {
			return in, internal("Failed to save uploaded csvs")
		}
	case services.ModeFullStructure:
		if in.FullStructureLengths, err = indexedValues(values, "fullStructureLength", parseFloat); err != nil {
			return in, internal("Failed to fetch full structure lengths")
		}
	case services.ModeFrameSkipping:
		if in.FrameLengths, err = indexedValues(values, "frameSkippingNumber", parseFloat); err != nil {
			return in, internal("Failed to fetch frame skipping numbers")
		}
	}
	if mode != services.ModeFrameSkipping {
		if in.FrameLengths, err = indexedValues(values, "length", parseFloat); err != nil {
			return in, internal("Failed to fetch frame lengths")
		}
	}
	if mode == services.ModeCSVWithOffsets {
		// An empty offset means 0.
		parseOffset := func(s string) (float64, error) {
			if s == "" {
				return 0, nil
			}
			return parseFloat(s)
		}
		if in.Offsets, err = indexedValues(values, "offset", parseOffset); err != nil {
			return in, internal("Failed to fetch offset lengths")
		}
	}
	if !fromFolder {
		if in.Reverse, err = indexedValues(values, "reverse", strconv.ParseBool); err != nil {
			return in, internal("Failed to fetch is reverse")
		}
	}
	if in.Direction, err = strconv.Atoi(r.FormValue("direction")); err != nil {
		return in, internal("Failed to fetch direction")
	}
	return in, nil
}

func parseFloat(s string) (float64, error) { return strconv.ParseFloat(s, 64) }

// indexedValues collects fields named prefix0, prefix1, … in index order. A
// field whose suffix is not a number is an error, as in the legacy parser.
func indexedValues[T any](form map[string][]string, prefix string, parse func(string) (T, error)) ([]T, error) {
	type entry struct {
		index int
		value T
	}
	var entries []entry
	for key, vals := range form {
		if !strings.HasPrefix(key, prefix) || len(vals) == 0 {
			continue
		}
		index, err := strconv.Atoi(strings.TrimPrefix(key, prefix))
		if err != nil {
			return nil, err
		}
		v, err := parse(vals[0])
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry{index, v})
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].index < entries[j].index })
	out := make([]T, len(entries))
	for i, e := range entries {
		out[i] = e.value
	}
	return out, nil
}

// indexedFiles collects the first file of each prefixN field.
func indexedFiles(files map[string][]*multipart.FileHeader, prefix string) ([]models.Upload, error) {
	var uploads []models.Upload
	for key, headers := range files {
		if !strings.HasPrefix(key, prefix) || len(headers) == 0 {
			continue
		}
		index, err := strconv.Atoi(strings.TrimPrefix(key, prefix))
		if err != nil {
			return nil, err
		}
		fh := headers[0]
		uploads = append(uploads, models.Upload{
			Index:    index,
			Filename: fh.Filename,
			Open:     func() (io.ReadCloser, error) { return fh.Open() },
		})
	}
	return uploads, nil
}
