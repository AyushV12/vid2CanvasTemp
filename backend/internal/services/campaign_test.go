package services

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"annotations/internal/api"
	"annotations/internal/repositories/filesystem"
	"annotations/internal/workspace"
)

func newCampaignService(t *testing.T) (*CampaignService, string) {
	root := filepath.Join(t.TempDir(), "data")
	os.MkdirAll(root, 0755)
	ws := workspace.New(root)
	return NewCampaignService(filesystem.NewCampaignRepository(ws), ws), root
}

// Intentional change: names that escape data_path are refused.
func TestCampaignNamesCannotEscapeDataPath(t *testing.T) {
	svc, root := newCampaignService(t)
	ctx := context.Background()
	for _, name := range []string{"../escape", `..\escape`} {
		if err := svc.Create(ctx, name); api.StatusCode(err) != http.StatusBadRequest {
			t.Errorf("Create(%q) = %v, want 400", name, err)
		}
		if _, err := svc.Import(ctx, name+".zip", bytes.NewReader(nil)); api.StatusCode(err) != http.StatusBadRequest {
			t.Errorf("Import(%q) = %v, want 400", name, err)
		}
		if _, err := svc.Export(ctx, name); api.StatusCode(err) != http.StatusBadRequest {
			t.Errorf("Export(%q) = %v, want 400", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "escape")); err == nil {
		t.Fatal("a folder was created outside data_path")
	}
}

func TestZipRoundTrip(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(src, "a", "b"), 0755)
	os.WriteFile(filepath.Join(src, "a", "b", "f.txt"), []byte("hello"), 0644)
	zipPath := filepath.Join(t.TempDir(), "x.zip")
	if err := ZipDir(src, zipPath); err != nil {
		t.Fatal(err)
	}
	if err := ExtractZip(zipPath, dst, campaignImportMessages); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dst, "a", "b", "f.txt"))
	if err != nil || string(data) != "hello" {
		t.Fatalf("round trip = %q, %v", data, err)
	}
}
