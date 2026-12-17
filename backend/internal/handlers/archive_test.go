package handlers

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"annotations/internal/media"
	"annotations/internal/models"
	"annotations/internal/repositories/filesystem"
	"annotations/internal/services"
	"annotations/internal/workspace"
)

func newDziService(root string, tools media.Toolset) *services.DziService {
	ws := workspace.New(root)
	return services.NewDziService(filesystem.NewDziRepository(ws), ws, tools, false)
}

func TestArchiveRoundTrip(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	seedDzi(src, "dzi_output", "d1")
	seedDzi(dst, "dzi_output", "d1")
	seedDzi(dst, "dzi_output", "other")
	os.WriteFile(filepath.Join(dst, "dzi_output", "d1", "stale.txt"), []byte("old"), 0644)

	rec := serve(t, NewArchiveHandler(newDziService(src, media.Toolset{})).DownloadZip,
		parityRequest{method: "GET", path: "/downloadZip", query: url.Values{"name": {"d1"}}})
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/zip" ||
		rec.Header().Get("Content-Disposition") != "attachment; filename=d1.zip" {
		t.Fatalf("download: %d %v", rec.Code, rec.Header())
	}
	zipped := rec.Body.Bytes()
	if _, err := zip.NewReader(bytes.NewReader(zipped), int64(len(zipped))); err != nil {
		t.Fatalf("download is not a zip: %v", err)
	}

	rec = serve(t, NewArchiveHandler(newDziService(dst, media.Toolset{})).UploadZip,
		parityRequest{method: "POST", path: "/uploadZip", file: &namedFile{"zipFile", "d1.zip", func() []byte { return zipped }}})
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body)
	}
	var info models.DziInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil || info.FolderName != "d1" {
		t.Fatalf("upload body %s: %v", rec.Body, err)
	}
	// Only d1 is replaced: other DZIs stay, and d1 loses its stale file.
	for path, want := range map[string]bool{
		"dzi_output/other/other.json": true,
		"dzi_output/d1/d1.json":       true,
		"dzi_output/d1/stale.txt":     false,
		"zipper/d1/d1.zip":            true,
	} {
		if _, err := os.Stat(filepath.Join(dst, path)); (err == nil) != want {
			t.Errorf("%s exists = %v, want %v", path, err == nil, want)
		}
	}
}

func TestArchiveErrors(t *testing.T) {
	root := t.TempDir()
	h := NewArchiveHandler(newDziService(root, media.Toolset{}))
	notZip := func() []byte { return []byte("not a zip") }
	cases := []struct {
		name   string
		h      http.HandlerFunc
		req    parityRequest
		status int
		body   string
	}{
		{"download without name", h.DownloadZip, parityRequest{method: "GET", path: "/downloadZip"}, 400, "Missing name"},
		{"download unsafe name", h.DownloadZip, parityRequest{method: "GET", path: "/downloadZip", query: url.Values{"name": {".."}}}, 400, "Failed to parse names"},
		{"upload not multipart", h.UploadZip, parityRequest{method: "POST", path: "/uploadZip"}, 400, "Failed to parse form data"},
		{"upload without file", h.UploadZip, parityRequest{method: "POST", path: "/uploadZip", form: map[string]string{"x": "y"}}, 400, "Failed to read zip file"},
		{"upload bad name", h.UploadZip, parityRequest{method: "POST", path: "/uploadZip", file: &namedFile{"zipFile", ".zip", notZip}}, 400, "Invalid zip file name"},
		{"upload not a zip", h.UploadZip, parityRequest{method: "POST", path: "/uploadZip", file: &namedFile{"zipFile", "x.zip", notZip}}, 500, "Failed to extract zip: zip: not a valid zip file"},
	}
	for _, c := range cases {
		rec := serve(t, c.h, c.req)
		if rec.Code != c.status || strings.TrimSpace(rec.Body.String()) != c.body {
			t.Errorf("%s: %d %q, want %d %q", c.name, rec.Code, rec.Body, c.status, c.body)
		}
	}
}

func TestExportWithoutNames(t *testing.T) {
	root := t.TempDir()
	ws := workspace.New(root)
	campaigns := NewCampaignHandler(services.NewCampaignService(filesystem.NewCampaignRepository(ws), ws))
	dzis := NewDziHandler(newDziService(root, media.Toolset{}))
	cases := []struct {
		name string
		h    http.HandlerFunc
		req  parityRequest
		body string
	}{
		{"campaign", campaigns.Export, parityRequest{method: "POST", path: "/campaigns/export"}, "Missing campaign_name"},
		{"dzi", dzis.Export, parityRequest{method: "POST", path: "/dzis/export", query: url.Values{"campaign_name": {"c"}}}, "Missing campaign_name or dzi_name"},
	}
	for _, c := range cases {
		rec := serve(t, c.h, c.req)
		if rec.Code != 400 || strings.TrimSpace(rec.Body.String()) != c.body {
			t.Errorf("%s: %d %q, want 400 %q", c.name, rec.Code, rec.Body, c.body)
		}
	}
}

// scriptedRunner answers every command with out, or fails with err.
type scriptedRunner struct {
	out  string
	err  error
	cmds []string
}

func (r *scriptedRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	r.cmds = append(r.cmds, name+" "+strings.Join(args, " "))
	return []byte(r.out), r.err
}

func TestCheckTools(t *testing.T) {
	run := &scriptedRunner{out: "v1\n"}
	tools := media.New(media.Tools{Dir: "/tools"}, run)
	rec := serve(t, NewToolsHandler(tools, "").CheckTools, parityRequest{method: "GET", path: "/check-tools"})
	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got) != 5 || got["vips"] != "✅ Available:\nv1\n" {
		t.Fatalf("check-tools: %d %s %v", rec.Code, rec.Body, err)
	}
}

func TestCheckExtractCSV(t *testing.T) {
	csvTool := filepath.Join("/tools", "CSVdist", "dist", "extractCSV", "extractCSV")
	cases := []struct {
		name, sample, query string
		err                 error
		want, cmd           string
	}{
		{name: "no sample", want: "⚠️ Skipped: pass ?path= with a video, or set extract_csv_sample in config"},
		{name: "config sample", sample: "s.mp4", want: "✅ Available:\nok", cmd: csvTool + " -av s.mp4"},
		{name: "query wins", sample: "s.mp4", query: "q.mp4", want: "✅ Available:\nok", cmd: csvTool + " -av q.mp4"},
		{name: "failure", query: "q.mp4", err: errors.New("exit status 1"), want: "❌ Failed: exit status 1\nok"},
	}
	for _, c := range cases {
		run := &scriptedRunner{out: "ok", err: c.err}
		h := NewToolsHandler(media.New(media.Tools{Dir: "/tools"}, run), c.sample)
		req := parityRequest{method: "GET", path: "/check-extractCSV"}
		if c.query != "" {
			req.query = url.Values{"path": {c.query}}
		}
		rec := serve(t, h.CheckExtractCSV, req)
		var got string
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || rec.Code != 200 || got != c.want {
			t.Errorf("%s: %d %s %v", c.name, rec.Code, rec.Body, err)
		}
		if c.cmd != "" && (len(run.cmds) != 1 || run.cmds[0] != c.cmd) {
			t.Errorf("%s: ran %q, want %q", c.name, run.cmds, c.cmd)
		}
	}
}
