package handlers

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"annotations/internal/media"
)

// seedDzi writes a complete DZI folder: info, image, tiles and a CSV.
func seedDzi(root, campaign, name string) {
	dir := filepath.Join(root, campaign, name)
	os.MkdirAll(filepath.Join(dir, name+"_files", "0"), 0755)
	os.MkdirAll(filepath.Join(dir, "uploaded_csvs"), 0755)
	os.WriteFile(filepath.Join(dir, name+".json"), []byte(`{
  "dzi_image": "/`+name+`/`+name+`.dzi",
  "folder_name": "`+name+`",
  "dzi_meta_data": 0,
  "row_val": 1.1,
  "col_val": 2,
  "csv_names": ["a.csv"],
  "frame_lengths": [7]
}`), 0644)
	os.WriteFile(filepath.Join(dir, name+".dzi"), []byte("<Image/>"), 0644)
	os.WriteFile(filepath.Join(dir, name+"_files", "0", "0_0.jpeg"), []byte("tile"), 0644)
	os.WriteFile(filepath.Join(dir, "uploaded_csvs", "a.csv"), []byte("time,distance\n0,0\n"), 0644)
}

// runDziRoutesScript drives edit, delete, export, import and exportCsv.
func runDziRoutesScript(t *testing.T, root string, routes map[string]http.HandlerFunc) string {
	seed := func(campaign, name string) func(*testing.T, string) {
		return func(_ *testing.T, root string) { seedDzi(root, campaign, name) }
	}
	edit := func(campaign, old, new, row, col string) map[string]string {
		return map[string]string{"campaign_name": campaign, "dzi_name": old, "new_dzi_name": new, "row_val": row, "col_val": col}
	}
	var exported []byte
	exportZip := func() []byte { return exported }
	notZip := func() []byte { return []byte("not a zip") }

	steps := []parityRequest{
		{name: "edit missing names", method: "POST", path: "/dzis/edit", form: map[string]string{"campaign_name": "c"}, setup: seed("c", "d1")},
		{name: "edit missing meta", method: "POST", path: "/dzis/edit", form: map[string]string{"campaign_name": "c", "dzi_name": "d1", "row_val": "1"}},
		{name: "edit bad row", method: "POST", path: "/dzis/edit", form: edit("c", "d1", "d1", "x", "1")},
		{name: "edit missing dzi", method: "POST", path: "/dzis/edit", form: edit("c", "nope", "x", "1", "1")},
		{name: "edit same name", method: "POST", path: "/dzis/edit", form: edit("c", "d1", "d1", "3.26", "4.04")},
		{name: "edit rename", method: "POST", path: "/dzis/edit", form: edit("c", "d1", "d2", "5", "6.15")},
		{name: "edit corrupt info", method: "POST", path: "/dzis/edit", form: edit("c", "bad", "bad2", "1", "1"), setup: func(_ *testing.T, root string) {
			seedDzi(root, "c", "bad")
			os.WriteFile(filepath.Join(root, "c", "bad", "bad.json"), []byte("{"), 0644)
		}},
		{name: "edit without tiles", method: "POST", path: "/dzis/edit", form: edit("c", "notiles", "nt2", "1", "1"), setup: func(_ *testing.T, root string) {
			seedDzi(root, "c", "notiles")
			os.RemoveAll(filepath.Join(root, "c", "notiles", "notiles_files"))
		}},
		{name: "csv", method: "GET", path: "/dzis/exportCsv", query: url.Values{"campaign_name": {"c"}, "dzi_name": {"d2"}, "csv_name": {"a.csv"}}},
		{name: "csv missing params", method: "GET", path: "/dzis/exportCsv", query: url.Values{"campaign_name": {"c"}}},
		{name: "csv not found", method: "GET", path: "/dzis/exportCsv", query: url.Values{"campaign_name": {"c"}, "dzi_name": {"d2"}, "csv_name": {"b.csv"}}},
		{name: "export", method: "POST", path: "/dzis/export", query: url.Values{"campaign_name": {"c"}, "dzi_name": {"d2"}}},
		{name: "export missing dzi", method: "POST", path: "/dzis/export", query: url.Values{"campaign_name": {"c"}, "dzi_name": {"nope"}}},
		{name: "import", method: "POST", path: "/dzis/import", form: map[string]string{"campaign_name": "c2"}, file: &namedFile{"file", "d2.zip", exportZip}},
		{name: "import duplicate", method: "POST", path: "/dzis/import", form: map[string]string{"campaign_name": "c2"}, file: &namedFile{"file", "d2.zip", exportZip}},
		{name: "import without campaign", method: "POST", path: "/dzis/import", file: &namedFile{"file", "d3.zip", exportZip}},
		{name: "import without file", method: "POST", path: "/dzis/import", form: map[string]string{"campaign_name": "c2"}},
		{name: "import not a zip", method: "POST", path: "/dzis/import", form: map[string]string{"campaign_name": "c2"}, file: &namedFile{"file", "d4.zip", notZip}},
		{name: "import not multipart", method: "POST", path: "/dzis/import"},
		{name: "delete missing names", method: "POST", path: "/dzis/delete", form: map[string]string{"campaign_name": "c"}},
		{name: "delete", method: "POST", path: "/dzis/delete", form: map[string]string{"campaign_name": "c", "dzi_name": "d2"}},
		{name: "delete again", method: "POST", path: "/dzis/delete", form: map[string]string{"campaign_name": "c", "dzi_name": "d2"}},
	}

	var snap snapshot
	for _, step := range steps {
		if step.setup != nil {
			step.setup(t, root)
		}
		h, ok := routes[step.path]
		if !ok {
			t.Fatalf("no handler for %s", step.path)
		}
		rec := serve(t, h, step)
		if step.name == "export" {
			exported = rec.Body.Bytes()
		}
		snap.step(step.name)
		snap.response(rec, root, "Content-Type", "Content-Disposition")
		snap.section("files", tree(t, root))
	}
	if len(exported) == 0 {
		t.Fatal("export returned nothing")
	}
	return snap.String()
}

func TestDziRoutesGolden(t *testing.T) {
	root := t.TempDir()
	h := NewDziHandler(newDziService(root, media.Toolset{}))
	checkGolden(t, "dzi_routes", runDziRoutesScript(t, root, map[string]http.HandlerFunc{
		"/dzis/edit":      h.Edit,
		"/dzis/delete":    h.Delete,
		"/dzis/export":    h.Export,
		"/dzis/import":    h.Import,
		"/dzis/exportCsv": h.ExportCsv,
	}))
}
