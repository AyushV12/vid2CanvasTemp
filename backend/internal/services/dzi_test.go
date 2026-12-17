package services

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"annotations/internal/api"
)

func seedDziFolder(t *testing.T, root, campaign, name string) {
	t.Helper()
	dir := filepath.Join(root, campaign, name)
	for path, content := range map[string]string{
		name + ".json":           `{"folder_name":"` + name + `"}`,
		name + ".dzi":            "<Image/>",
		name + "_files/0/0.jpeg": "tile",
	} {
		os.MkdirAll(filepath.Dir(filepath.Join(dir, path)), 0755)
		if err := os.WriteFile(filepath.Join(dir, path), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
}

// The legacy edit renamed the files inside the folder before finding the
// new name taken, and left the DZI half renamed.
func TestEditOntoExistingDziChangesNothing(t *testing.T) {
	service, _, root := newDziService(t, false)
	seedDziFolder(t, root, "c", "a")
	seedDziFolder(t, root, "c", "b")
	before, _ := os.ReadFile(filepath.Join(root, "c", "a", "a.json"))

	err := service.Edit(context.Background(), "c", "a", "b", 1, 1)
	if api.PublicMessage(err) != "Failed to edit main dzi folder" || api.StatusCode(err) != http.StatusInternalServerError {
		t.Fatalf("err = %v", err)
	}
	after, _ := os.ReadFile(filepath.Join(root, "c", "a", "a.json"))
	if string(before) != string(after) {
		t.Fatalf("info rewritten: %s", after)
	}
	for _, f := range []string{"a.json", "a.dzi", "a_files"} {
		if _, err := os.Stat(filepath.Join(root, "c", "a", f)); err != nil {
			t.Errorf("%s moved: %v", f, err)
		}
	}
}

func TestEditRenamesAndRounds(t *testing.T) {
	service, _, root := newDziService(t, false)
	seedDziFolder(t, root, "c", "a")
	if err := service.Edit(context.Background(), "c", "a", "z", 1.26, 3.04); err != nil {
		t.Fatal(err)
	}
	info, err := os.ReadFile(filepath.Join(root, "c", "z", "z.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"row_val": 1.3`, `"col_val": 3`, `"folder_name": "z"`, `z.dzi"`} {
		if !strings.Contains(string(info), want) {
			t.Errorf("info missing %s:\n%s", want, info)
		}
	}
}

// Names that would leave the data folder are refused. Before, deleting
// dzi_name=".." removed the whole campaign, and csv_name could read any file.
func TestUnsafeDziNames(t *testing.T) {
	service, _, root := newDziService(t, false)
	seedDziFolder(t, root, "c", "a")
	ctx := context.Background()

	if err := service.Delete(ctx, "c", ".."); api.PublicMessage(err) != "Failed to parse names" {
		t.Fatalf("delete: %v", err)
	}
	if err := service.Edit(ctx, "c", "a", "../x", 1, 1); api.PublicMessage(err) != "Failed to parse names" {
		t.Fatalf("edit: %v", err)
	}
	if _, err := service.Export(ctx, "c", ".."); api.StatusCode(err) != http.StatusBadRequest {
		t.Fatalf("export: %v", err)
	}
	if _, err := service.Import(ctx, "..", "a.zip", strings.NewReader("")); api.StatusCode(err) != http.StatusBadRequest {
		t.Fatalf("import: %v", err)
	}
	if _, err := service.CSVPath(ctx, "c", "a", "../a.json"); api.StatusCode(err) != http.StatusNotFound {
		t.Fatalf("csv: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "c", "a", "a.json")); err != nil {
		t.Fatal("DZI was touched")
	}
}
