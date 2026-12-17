package filesystem

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"annotations/internal/models"
	"annotations/internal/repositories"
	"annotations/internal/workspace"
)

var ctx = context.Background()

func mkdir(t *testing.T, parts ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(parts...), 0755); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, content string, parts ...string) {
	t.Helper()
	mkdir(t, filepath.Dir(filepath.Join(parts...)))
	if err := os.WriteFile(filepath.Join(parts...), []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func upload(index int, name, content string) models.Upload {
	return models.Upload{Index: index, Filename: name, Open: func() (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(content)), nil
	}}
}

func TestCampaignListMatchesLegacy(t *testing.T) {
	root := t.TempDir()
	writeFile(t, `{"folder_name":"d1","row_val":1.5}`, root, "camp", "d1", "d1.json")
	mkdir(t, root, "camp", "broken")
	writeFile(t, `{not json`, root, "camp", "broken", "broken.json")
	mkdir(t, root, "empty")
	mkdir(t, root, "debug", "x")
	mkdir(t, root, "zipper")
	mkdir(t, root, "dzi_output")
	writeFile(t, "loose", root, "file.txt")

	got, err := NewCampaignRepository(workspace.New(root)).List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(got)
	want := `[{"name":"camp","dzis":[` +
		`{"name":"broken","dzi_info":{"dzi_image":"","folder_name":"","dzi_meta_data":0,"direction":0,"is_reverse":false,"pixel_by_unit_ratio":0,"height":0,"width":0,"row_val":0,"col_val":0,"csv_names":null,"full_structure_lengths":null,"frame_lengths":null,"offset_values":null,"single_frame_info":null}},` +
		`{"name":"d1","dzi_info":{"dzi_image":"","folder_name":"d1","dzi_meta_data":0,"direction":0,"is_reverse":false,"pixel_by_unit_ratio":0,"height":0,"width":0,"row_val":1.5,"col_val":0,"csv_names":null,"full_structure_lengths":null,"frame_lengths":null,"offset_values":null,"single_frame_info":null}}]},` +
		`{"name":"dzi_output","dzis":null},{"name":"empty","dzis":null}]`
	if string(data) != want {
		t.Fatalf("got  %s\nwant %s", data, want)
	}
}

func TestCampaignListEmptyIsNull(t *testing.T) {
	got, err := NewCampaignRepository(workspace.New(t.TempDir())).List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if data, _ := json.Marshal(got); string(data) != "null" {
		t.Fatalf("got %s, want null", data)
	}
}

func TestCampaignLifecycle(t *testing.T) {
	root := t.TempDir()
	repo := NewCampaignRepository(workspace.New(root))

	if err := repo.Create(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := repo.Exists(ctx, "a"); !ok {
		t.Fatal("a should exist")
	}
	mkdir(t, root, "debug")
	if ok, _ := repo.Exists(ctx, "debug"); ok {
		t.Fatal("reserved folder must not count as a campaign")
	}
	if err := repo.Rename(ctx, "a", "b"); err != nil {
		t.Fatal(err)
	}
	if ok, _ := repo.Exists(ctx, "b"); !ok {
		t.Fatal("b should exist after rename")
	}
	if err := repo.Rename(ctx, "missing", "c"); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("rename missing = %v, want ErrNotFound", err)
	}
	if err := repo.Delete(ctx, "b"); err != nil {
		t.Fatal(err)
	}
	if err := repo.Delete(ctx, "b"); err != nil {
		t.Fatalf("deleting twice should not fail: %v", err)
	}
	for _, bad := range []string{"../escape", `..\escape`, ""} {
		if err := repo.Create(ctx, bad); !errors.Is(err, workspace.ErrInvalidName) {
			t.Errorf("Create(%q) = %v, want ErrInvalidName", bad, err)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(root), "escape")); err == nil {
		t.Fatal("created a folder outside the data path")
	}
}

func TestDziInfoRoundTripAndRename(t *testing.T) {
	root := t.TempDir()
	repo := NewDziRepository(workspace.New(root))
	info := &models.DziInfo{DziImage: workspace.DziImageField("old"), FolderName: "old", CsvNames: []string{"a.csv"}}
	if err := repo.WriteInfo(ctx, "c", "old", info); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(root, "c", "old", "old.json"))
	if !strings.HasPrefix(string(raw), "{\n  \"dzi_image\"") {
		t.Fatalf("expected indented JSON, got %q", raw)
	}
	mkdir(t, root, "c", "old", "old_files", "0")
	writeFile(t, "<Image/>", root, "c", "old", "old.dzi")

	if err := repo.Rename(ctx, "c", "old", "new"); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{"new.json", "new.dzi", "new_files"} {
		if _, err := os.Stat(filepath.Join(root, "c", "new", p)); err != nil {
			t.Errorf("missing %s after rename: %v", p, err)
		}
	}
	got, err := repo.ReadInfo(ctx, "c", "new")
	if err != nil || got.FolderName != "old" {
		t.Fatalf("ReadInfo = %+v, %v (rename must not rewrite the info)", got, err)
	}
	if _, err := repo.ReadInfo(ctx, "c", "missing"); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("ReadInfo missing = %v", err)
	}
	if err := repo.Rename(ctx, "c", "missing", "x"); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("Rename missing = %v", err)
	}
}

func TestSaveUploadsOrdersByIndex(t *testing.T) {
	root := t.TempDir()
	repo := NewDziRepository(workspace.New(root))
	uploads := []models.Upload{upload(10, "ten.mp4", "10"), upload(2, "two.mp4", "2"), upload(0, "zero.mp4", "0")}

	paths, names, err := repo.SaveVideos(ctx, "c", "d", uploads, false)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(names, ",") != "zero.mp4,two.mp4,ten.mp4" {
		t.Fatalf("names = %v", names)
	}
	if filepath.Base(paths[2]) != "ten.mp4" || filepath.Dir(paths[0]) != filepath.Join(root, "c", "d", "uploaded_videos") {
		t.Fatalf("paths = %v", paths)
	}
	data, _ := os.ReadFile(paths[1])
	if string(data) != "2" {
		t.Fatalf("content = %q", data)
	}

	writeFile(t, "stale", root, "c", "d", "uploaded_videos", "stale.mp4")
	if _, _, err := repo.SaveVideos(ctx, "c", "d", []models.Upload{upload(0, "new.mp4", "n")}, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "c", "d", "uploaded_videos", "stale.mp4")); err == nil {
		t.Fatal("replace should clear old videos")
	}

	csvPaths, csvNames, err := repo.SaveCSVs(ctx, "c", "d", []models.Upload{upload(1, "b.csv", "b"), upload(0, "a.csv", "a")})
	if err != nil || strings.Join(csvNames, ",") != "a.csv,b.csv" || len(csvPaths) != 2 {
		t.Fatalf("SaveCSVs = %v %v %v", csvPaths, csvNames, err)
	}
	if p, err := repo.CSVPath(ctx, "c", "d", "a.csv"); err != nil || p != csvPaths[0] {
		t.Fatalf("CSVPath = %q, %v", p, err)
	}
	if _, err := repo.CSVPath(ctx, "c", "d", "nope.csv"); !errors.Is(err, repositories.ErrNotFound) {
		t.Fatalf("CSVPath missing = %v", err)
	}
	if _, err := repo.CSVPath(ctx, "c", "d", "../../x.csv"); !errors.Is(err, workspace.ErrInvalidName) {
		t.Fatalf("CSVPath traversal = %v", err)
	}
}
