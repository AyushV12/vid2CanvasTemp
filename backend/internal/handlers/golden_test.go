package handlers

// Golden tests: the request scripts in the *_golden_test.go files run
// against the handlers, and each step's response (and, where it matters,
// the tool commands and files written) must match testdata/<name>.golden.
// The golden files were recorded from the legacy server before it was
// removed, so they pin the behaviour the frontend was built against.
//
// After an intentional behaviour change, rewrite them with
//
//	go test ./internal/handlers -update
//
// and list the change in docs/refactor/api-contract.md.

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"annotations/internal/models"
)

var update = flag.Bool("update", false, "rewrite the testdata/*.golden files")

// checkGolden compares a snapshot with testdata/<name>.golden, step by step.
func checkGolden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden")
	if *update {
		if err := os.MkdirAll("testdata", 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	want := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if got == want {
		return
	}
	wantSteps, gotSteps := splitSteps(want), splitSteps(got)
	for i := 0; i < len(wantSteps) || i < len(gotSteps); i++ {
		var w, g string
		if i < len(wantSteps) {
			w = wantSteps[i]
		}
		if i < len(gotSteps) {
			g = gotSteps[i]
		}
		if w != g {
			t.Errorf("step %d differs from %s\n--- want:\n%s\n--- got:\n%s", i, path, w, g)
		}
	}
}

func splitSteps(s string) []string {
	return strings.Split(s, "\n=== ")
}

// snapshot collects the steps of one golden run.
type snapshot struct{ strings.Builder }

func (s *snapshot) step(name string) { fmt.Fprintf(s, "=== %s\n", name) }

func (s *snapshot) section(name, body string) {
	fmt.Fprintf(s, "--- %s\n%s\n", name, body)
}

// response records the status, the given headers and the body.
func (s *snapshot) response(rec *httptest.ResponseRecorder, root string, headers ...string) {
	fmt.Fprintf(s, "%d", rec.Code)
	for _, h := range headers {
		if v := rec.Header().Get(h); v != "" {
			fmt.Fprintf(s, " %s=%q", h, v)
		}
	}
	fmt.Fprintf(s, "\n%s\n", describe(rec, root))
}

type parityRequest struct {
	name   string
	method string
	path   string
	query  url.Values
	form   map[string]string
	file   *namedFile
	setup  func(t *testing.T, root string)
}

type namedFile struct {
	field, filename string
	content         func() []byte
}

func serve(t *testing.T, h http.HandlerFunc, step parityRequest) *httptest.ResponseRecorder {
	t.Helper()
	target := step.path
	if len(step.query) > 0 {
		target += "?" + step.query.Encode()
	}
	var body bytes.Buffer
	contentType := ""
	if step.form != nil || step.file != nil {
		mw := multipart.NewWriter(&body)
		for _, k := range sortedKeys(step.form) {
			mw.WriteField(k, step.form[k])
		}
		if step.file != nil {
			part, _ := mw.CreateFormFile(step.file.field, step.file.filename)
			part.Write(step.file.content())
		}
		mw.Close()
		contentType = mw.FormDataContentType()
	}
	req := httptest.NewRequest(step.method, target, &body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	h(rec, req)
	return rec
}

// describe renders a response body for comparison: zips as their sorted
// entries, everything else as text with the data folder masked.
func describe(rec *httptest.ResponseRecorder, root string) string {
	data := rec.Body.Bytes()
	if zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data))); err == nil {
		var entries []string
		for _, f := range zr.File {
			// Zips made on Windows name entries with backslashes.
			name := strings.ReplaceAll(f.Name, `\`, "/")
			entries = append(entries, fmt.Sprintf("%s:%d:%08x", name, f.UncompressedSize64, f.CRC32))
		}
		sort.Strings(entries)
		return "zip[" + strings.Join(entries, " ") + "]"
	}
	return maskRoot(string(data), root)
}

// missingFile matches a not-found error on a masked path, as Linux and
// Windows word it.
var missingFile = regexp.MustCompile(`\w+ (<DATA>[^:]*): (no such file or directory|The system cannot find the (file|path) specified\.)`)

// maskRoot replaces root with <DATA> and writes the path after it with
// forward slashes, and words not-found errors one way, so snapshots read the
// same on Windows. It also catches root as escaped inside JSON strings.
func maskRoot(s, root string) string {
	for _, r := range []string{strings.ReplaceAll(root, `\`, `\\`), root} {
		var b strings.Builder
		for {
			i := strings.Index(s, r)
			if i < 0 {
				b.WriteString(s)
				break
			}
			b.WriteString(s[:i] + "<DATA>")
			s = s[i+len(r):]
			end := strings.IndexAny(s, " \"\n:,")
			if end < 0 {
				end = len(s)
			}
			b.WriteString(strings.ReplaceAll(strings.ReplaceAll(s[:end], `\\`, "/"), `\`, "/"))
			s = s[end:]
		}
		s = b.String()
	}
	return missingFile.ReplaceAllString(s, "not found: $1")
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// tree lists the files under dir with a hash of each.
func tree(t *testing.T, dir string) string {
	t.Helper()
	var lines []string
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, _ := os.ReadFile(path)
		if filepath.Ext(path) == ".json" {
			data = normalizeDziInfo(data)
		}
		rel, _ := filepath.Rel(dir, path)
		lines = append(lines, fmt.Sprintf("%s %x", filepath.ToSlash(rel), sha256.Sum256(data)))
		return nil
	})
	return strings.Join(lines, "\n")
}

// normalizeDziInfo sorts csv_names in a DziInfo, since the legacy server
// listed CSV names in random order (an intentional change in the contract
// doc), and writes dzi_image with forward slashes, since it holds a
// filepath.Join result.
func normalizeDziInfo(data []byte) []byte {
	var info models.DziInfo
	if json.Unmarshal(data, &info) != nil || (info.CsvNames == nil && info.DziImage == "") {
		return data
	}
	sort.Strings(info.CsvNames)
	info.DziImage = strings.ReplaceAll(info.DziImage, `\`, "/")
	out, _ := json.Marshal(info)
	return out
}

// fakeTools answers tool commands without running anything. ffmpeg writes
// its output file, since the pipeline checks the frame exists; extractCSV
// writes a CSV beside each video.
type fakeTools struct {
	root     string
	commands []string
}

func (f *fakeTools) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	line := filepath.Base(name) + " " + strings.Join(args, " ")
	line = strings.ReplaceAll(filepath.ToSlash(line), filepath.ToSlash(f.root), "<DATA>")
	f.commands = append(f.commands, line)
	switch filepath.Base(name) {
	case "ffprobe":
		if strings.Contains(line, "format=duration") {
			return []byte("5.000000\n"), nil
		}
		return []byte(`{"streams":[{"nb_frames":"50"}]}`), nil
	case "ffmpeg":
		return nil, os.WriteFile(args[len(args)-1], []byte("frame"), 0644)
	case "vipsheader":
		if args[1] == "width" {
			return []byte("160\n"), nil
		}
		return []byte("120\n"), nil
	case "extractCSV":
		videos, _ := filepath.Glob(filepath.Join(args[1], "*.mp4"))
		for i, v := range videos {
			name := strings.Split(filepath.Base(v), ".")[0] + ".csv"
			os.WriteFile(filepath.Join(args[1], name), []byte(testCSV(1+float64(i))), 0644)
		}
	}
	return nil, nil
}

// testCSV is 5 seconds of timing data at speed units per second.
func testCSV(speed float64) string {
	var b strings.Builder
	b.WriteString("time,distance\n")
	for i := 0; i <= 50; i++ {
		fmt.Fprintf(&b, "%.1f,%.3f\n", float64(i)/10, speed*float64(i)/10)
	}
	return b.String()
}
