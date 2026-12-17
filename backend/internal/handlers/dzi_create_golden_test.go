package handlers

import (
	"bytes"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"annotations/internal/media"
)

type dziStep struct {
	name   string
	folder bool
	form   map[string]string
	files  map[string]string // field -> file name; content from fileContent
}

func fileContent(name string) []byte {
	switch name {
	case "a.csv":
		return []byte(testCSV(10))
	case "b.csv":
		return []byte(testCSV(7.3))
	case "c.csv":
		return []byte(testCSV(13))
	case "header.csv":
		return []byte("time,distance\n")
	}
	return []byte("video " + name)
}

// runDziCreateScript builds DZIs in every mode, direction and reverse
// setting, from uploads and from a folder, plus the request errors. tools
// records the commands each step runs.
func runDziCreateScript(t *testing.T, root string, tools *fakeTools, create, createFromFolder http.HandlerFunc) string {
	// The folder build reads videos from a folder inside each data root.
	os.MkdirAll(filepath.Join(root, "c", "src"), 0755)
	for _, name := range []string{"v2.mp4", "v1.mp4", "notes.txt"} {
		os.WriteFile(filepath.Join(root, "c", "src", name), fileContent(name), 0644)
	}

	base := func(name string, extra map[string]string) map[string]string {
		form := map[string]string{"campaign_name": "c", "new_dzi_name": name, "row_val": "1.1", "col_val": "2.7", "direction": "0", "reverse0": "false"}
		for k, v := range extra {
			form[k] = v
		}
		return form
	}
	one := map[string]string{"video0": "v1.mp4", "csv0": "a.csv"}
	three := map[string]string{"video0": "v1.mp4", "csv0": "a.csv", "video1": "v2.mp4", "csv1": "b.csv", "video2": "v3.mp4", "csv2": "c.csv"}
	videosOnly := map[string]string{"video0": "v1.mp4", "video1": "v2.mp4"}

	var steps []dziStep
	for _, dir := range []string{"0", "1"} {
		for _, rev := range []string{"false", "true"} {
			k := dir + rev
			steps = append(steps,
				dziStep{name: "csv " + k, form: base("m0"+k, map[string]string{"dzi_meta_data": "0", "direction": dir, "reverse0": rev, "length0": "7", "length1": "4", "length2": "9"}), files: three},
				dziStep{name: "structure " + k, form: base("m1"+k, map[string]string{"dzi_meta_data": "1", "direction": dir, "reverse0": rev, "length0": "6", "fullStructureLength0": "40", "fullStructureLength1": "33"}), files: videosOnly},
				dziStep{name: "skipping " + k, form: base("m2"+k, map[string]string{"dzi_meta_data": "2", "direction": dir, "reverse0": rev, "frameSkippingNumber0": "7"}), files: videosOnly},
				dziStep{name: "offsets " + k, form: base("m3"+k, map[string]string{"dzi_meta_data": "3", "direction": dir, "reverse0": rev, "reverse1": "true", "reverse2": rev, "length0": "6", "offset0": "5", "offset1": "", "offset2": "12"}), files: three},
				// One video: with several, the legacy server paired CSVs and videos at random.
				dziStep{name: "extracted " + k, form: base("m4"+k, map[string]string{"dzi_meta_data": "4", "direction": dir, "reverse0": rev, "length0": "3"}), files: map[string]string{"video0": "v1.mp4"}},
			)
		}
	}
	steps = append(steps,
		dziStep{name: "single video", form: base("single", map[string]string{"dzi_meta_data": "0", "length0": "10"}), files: one},
		dziStep{name: "debug", form: map[string]string{"debug_mode": "true", "dzi_meta_data": "0", "direction": "0", "length0": "7", "reverse0": "true"}, files: one},
		dziStep{name: "folder", folder: true, form: base("fold", map[string]string{"source_folder": "src", "dzi_meta_data": "2", "frameSkippingNumber0": "5"}), files: map[string]string{"x": "a.csv"}},
		dziStep{name: "folder missing source", folder: true, form: base("f2", map[string]string{"dzi_meta_data": "2"}), files: map[string]string{"x": "a.csv"}},
		dziStep{name: "folder empty", folder: true, form: base("f3", map[string]string{"source_folder": "empty", "dzi_meta_data": "2"}), files: map[string]string{"x": "a.csv"}},
		dziStep{name: "folder bad reverse", folder: true, form: base("f4", map[string]string{"source_folder": "src", "dzi_meta_data": "2", "reverse0": "maybe"}), files: map[string]string{"x": "a.csv"}},
		dziStep{name: "folder not multipart", folder: true},
		dziStep{name: "not multipart"},
		dziStep{name: "missing name", form: base("", map[string]string{"dzi_meta_data": "0"}), files: one},
		dziStep{name: "bad row", form: base("x", map[string]string{"row_val": "abc", "dzi_meta_data": "0"}), files: one},
	)
	// Field errors. The legacy server saved the uploads before checking the
	// other fields; the new one checks first, so files are compared only for
	// successful builds.
	for _, bad := range []struct {
		name  string
		extra map[string]string
		files map[string]string
	}{
		{"bad mode", map[string]string{"dzi_meta_data": "x"}, nil},
		{"mode out of range", map[string]string{"dzi_meta_data": "7"}, nil},
		{"bad direction", map[string]string{"dzi_meta_data": "0", "length0": "7", "direction": "down"}, nil},
		{"bad length", map[string]string{"dzi_meta_data": "0", "length0": "seven"}, nil},
		{"bad length key", map[string]string{"dzi_meta_data": "0", "length0": "7", "lengthX": "1"}, nil},
		{"bad reverse", map[string]string{"dzi_meta_data": "0", "length0": "7", "reverse0": "maybe"}, nil},
		{"bad structure", map[string]string{"dzi_meta_data": "1", "length0": "7", "fullStructureLength0": "z"}, nil},
		{"bad skipping", map[string]string{"dzi_meta_data": "2", "frameSkippingNumber0": "z"}, nil},
		{"bad offset", map[string]string{"dzi_meta_data": "3", "length0": "7", "offset0": "q"}, nil},
		{"bad csv key", map[string]string{"dzi_meta_data": "0", "length0": "7"}, map[string]string{"video0": "v1.mp4", "csvX": "a.csv"}},
		{"bad video key", map[string]string{"dzi_meta_data": "0", "length0": "7"}, map[string]string{"videoX": "v1.mp4", "csv0": "a.csv"}},
	} {
		files := bad.files
		if files == nil {
			files = one
		}
		steps = append(steps, dziStep{name: bad.name, form: base("err", bad.extra), files: files})
	}

	var snap snapshot
	for _, step := range steps {
		tools.commands = nil
		h := create
		if step.folder {
			h = createFromFolder
		}
		rec := serveDzi(t, h, step)
		snap.step(step.name)
		fmt.Fprintf(&snap, "%d Content-Type=%q\n%s\n", rec.Code, rec.Header().Get("Content-Type"),
			maskRoot(string(normalizeDziInfo(rec.Body.Bytes())), root))
		snap.section("commands", strings.Join(tools.commands, "\n"))
		if rec.Code == http.StatusOK {
			campaign, name := step.form["campaign_name"], step.form["new_dzi_name"]
			if step.form["debug_mode"] == "true" {
				campaign, name = "debug", "debug"
			}
			snap.section("files", tree(t, filepath.Join(root, campaign, name)))
		}
	}
	return snap.String()
}

func TestDziCreateGolden(t *testing.T) {
	root := t.TempDir()
	tools := &fakeTools{root: root}
	h := NewDziHandler(newDziService(root, media.New(media.Tools{Dir: "tools"}, tools)))
	checkGolden(t, "dzi_create", runDziCreateScript(t, root, tools, h.Create, h.CreateFromFolder))
}

func serveDzi(t *testing.T, h http.HandlerFunc, step dziStep) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	req := httptest.NewRequest(http.MethodPost, "/dzis/create", &body)
	if step.form != nil || step.files != nil {
		mw := multipart.NewWriter(&body)
		for _, k := range sortedKeys(step.form) {
			mw.WriteField(k, step.form[k])
		}
		for _, k := range sortedKeys(step.files) {
			part, _ := mw.CreateFormFile(k, step.files[k])
			part.Write(fileContent(step.files[k]))
		}
		mw.Close()
		req = httptest.NewRequest(http.MethodPost, "/dzis/create", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
	} else {
		req = httptest.NewRequest(http.MethodPost, "/dzis/create", strings.NewReader("a=b"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}
