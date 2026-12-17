package handlers

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"annotations/internal/repositories/filesystem"
	"annotations/internal/services"
	"annotations/internal/workspace"
)

// campaignRoutes maps each /campaigns path to its handler.
type campaignRoutes map[string]http.HandlerFunc

// runCampaignScript drives the campaign routes through create, edit, list,
// export, import and delete on an empty data folder.
func runCampaignScript(t *testing.T, root string, routes campaignRoutes) string {
	seedDzi := func(t *testing.T, root string) {
		dir := filepath.Join(root, "c2", "d1")
		os.MkdirAll(filepath.Join(dir, "d1_files", "0"), 0755)
		os.WriteFile(filepath.Join(dir, "d1.json"), []byte(`{"folder_name":"d1","row_val":2.5,"csv_names":["a.csv"]}`), 0644)
		os.WriteFile(filepath.Join(dir, "d1_files", "0", "0_0.jpeg"), []byte("tile"), 0644)
		os.WriteFile(filepath.Join(dir, "d1.dzi"), []byte("<Image/>"), 0644)
	}
	var exported []byte
	exportZip := func() []byte { return exported }

	steps := []parityRequest{
		{name: "list empty", method: "GET", path: "/campaigns/getAll"},
		{name: "create", method: "POST", path: "/campaigns/create", form: map[string]string{"campaign_name": "c1"}},
		{name: "create duplicate", method: "POST", path: "/campaigns/create", form: map[string]string{"campaign_name": "c1"}},
		{name: "create empty", method: "POST", path: "/campaigns/create", form: map[string]string{"campaign_name": ""}},
		{name: "create reserved", method: "POST", path: "/campaigns/create", form: map[string]string{"campaign_name": "debug"}},
		{name: "edit same", method: "POST", path: "/campaigns/edit", form: map[string]string{"campaign_name": "c1", "new_campaign_name": "c1"}},
		{name: "edit missing field", method: "POST", path: "/campaigns/edit", form: map[string]string{"campaign_name": "c1"}},
		{name: "edit reserved", method: "POST", path: "/campaigns/edit", form: map[string]string{"campaign_name": "c1", "new_campaign_name": "zipper"}},
		{name: "edit", method: "POST", path: "/campaigns/edit", form: map[string]string{"campaign_name": "c1", "new_campaign_name": "c2"}},
		{name: "edit missing campaign", method: "POST", path: "/campaigns/edit", form: map[string]string{"campaign_name": "nope", "new_campaign_name": "x"}},
		{name: "create c3", method: "POST", path: "/campaigns/create", form: map[string]string{"campaign_name": "c3"}},
		{name: "edit onto existing", method: "POST", path: "/campaigns/edit", form: map[string]string{"campaign_name": "c2", "new_campaign_name": "c3"}},
		{name: "list with dzi", method: "GET", path: "/campaigns/getAll", setup: seedDzi},
		{name: "export", method: "POST", path: "/campaigns/export", query: url.Values{"campaign_name": {"c2"}}},
		{name: "list skips zipper", method: "GET", path: "/campaigns/getAll"},
		{name: "import", method: "POST", path: "/campaigns/import", file: &namedFile{"file", "imported.zip", exportZip}},
		{name: "import duplicate", method: "POST", path: "/campaigns/import", file: &namedFile{"file", "imported.zip", exportZip}},
		{name: "import without file", method: "POST", path: "/campaigns/import", form: map[string]string{"x": "y"}},
		{name: "list after import", method: "GET", path: "/campaigns/getAll"},
		{name: "delete empty", method: "POST", path: "/campaigns/delete", form: map[string]string{"campaign_name": ""}},
		{name: "delete", method: "POST", path: "/campaigns/delete", form: map[string]string{"campaign_name": "c2"}},
		{name: "delete again", method: "POST", path: "/campaigns/delete", form: map[string]string{"campaign_name": "c2"}},
		{name: "list final", method: "GET", path: "/campaigns/getAll"},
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
		snap.response(rec, root, "Content-Type")
	}
	if len(exported) == 0 {
		t.Fatal("export returned nothing")
	}
	return snap.String()
}

func TestCampaignGolden(t *testing.T) {
	root := t.TempDir()
	ws := workspace.New(root)
	h := NewCampaignHandler(services.NewCampaignService(filesystem.NewCampaignRepository(ws), ws))
	checkGolden(t, "campaigns", runCampaignScript(t, root, campaignRoutes{
		"/campaigns/getAll": h.List,
		"/campaigns/create": h.Create,
		"/campaigns/edit":   h.Edit,
		"/campaigns/delete": h.Delete,
		"/campaigns/export": h.Export,
		"/campaigns/import": h.Import,
	}))
}
