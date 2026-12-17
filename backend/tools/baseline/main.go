// Command baseline records how a running vid2canvas server responds to a fixed
// list of requests, and compares two recordings. It is the Phase 0 safety net
// for the refactor: record against the old server, then against the new one,
// and every difference is reported.
//
//	baseline run -server http://localhost:8081 -data C:/scratch/dzi -cases cases.json -out results/old
//	baseline compare results/old results/new
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type Cases struct {
	Steps []Step `json:"steps"`
}

type Step struct {
	Name          string            `json:"name"`
	Method        string            `json:"method"`
	Path          string            `json:"path"`
	Query         map[string]string `json:"query,omitempty"`
	Form          map[string]string `json:"form,omitempty"`
	Files         map[string]string `json:"files,omitempty"`
	Dzi           *DziRef           `json:"dzi,omitempty"`
	Informational bool              `json:"informational,omitempty"`
}

type DziRef struct {
	Campaign string `json:"campaign"`
	Name     string `json:"name"`
}

type Result struct {
	Name          string       `json:"name"`
	Status        int          `json:"status"`
	ContentType   string       `json:"content_type"`
	Body          any          `json:"body"`
	DurationMs    int64        `json:"duration_ms"`
	Informational bool         `json:"informational,omitempty"`
	Snapshot      *DziSnapshot `json:"snapshot,omitempty"`
	Error         string       `json:"error,omitempty"`
}

type DziSnapshot struct {
	Info  any                  `json:"info"`
	Files map[string]FileEntry `json:"files"`
	Dirs  map[string]DirEntry  `json:"dirs"`
}

type FileEntry struct {
	Size   int64  `json:"size"`
	Sha256 string `json:"sha256"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
}

type DirEntry struct {
	Count int   `json:"count"`
	Bytes int64 `json:"bytes"`
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch os.Args[1] {
	case "run":
		run(os.Args[2:])
	case "compare":
		if len(os.Args) != 4 {
			usage()
		}
		os.Exit(compare(os.Args[2], os.Args[3]))
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage:\n  baseline run -server URL -data DATA_PATH -cases cases.json -out DIR\n  baseline compare DIR_A DIR_B")
	os.Exit(2)
}

func run(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	server := fs.String("server", "http://localhost:8081", "server base URL")
	dataPath := fs.String("data", "", "data_path the server is configured with (use an empty scratch folder)")
	casesPath := fs.String("cases", "cases.json", "cases file")
	outDir := fs.String("out", "", "output directory")
	timeout := fs.Duration("timeout", 30*time.Minute, "per-request timeout")
	fs.Parse(args)
	if *dataPath == "" || *outDir == "" {
		fs.Usage()
		os.Exit(2)
	}

	raw, err := os.ReadFile(*casesPath)
	check(err)
	var cases Cases
	check(json.Unmarshal(raw, &cases))

	client := &http.Client{Timeout: *timeout}
	results := make([]Result, 0, len(cases.Steps))
	for _, step := range cases.Steps {
		fmt.Printf("%-32s ", step.Name)
		res := doStep(client, *server, *dataPath, step)
		if res.Error != "" {
			fmt.Printf("ERROR %s\n", res.Error)
		} else {
			fmt.Printf("%d  %dms\n", res.Status, res.DurationMs)
		}
		results = append(results, res)
	}

	check(os.MkdirAll(*outDir, 0755))
	out, err := json.MarshalIndent(results, "", "  ")
	check(err)
	check(os.WriteFile(filepath.Join(*outDir, "results.json"), out, 0644))
	fmt.Println("wrote", filepath.Join(*outDir, "results.json"))
}

func doStep(client *http.Client, server, dataPath string, step Step) Result {
	res := Result{Name: step.Name, Informational: step.Informational}

	u, err := url.Parse(strings.TrimRight(server, "/") + step.Path)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if len(step.Query) > 0 {
		q := u.Query()
		for k, v := range step.Query {
			q.Set(k, v)
		}
		u.RawQuery = q.Encode()
	}

	var body io.Reader
	contentType := ""
	if len(step.Form) > 0 || len(step.Files) > 0 {
		buf := &bytes.Buffer{}
		mw := multipart.NewWriter(buf)
		for _, k := range sortedKeys(step.Form) {
			mw.WriteField(k, step.Form[k])
		}
		for _, k := range sortedKeys(step.Files) {
			if err := addFile(mw, k, step.Files[k]); err != nil {
				res.Error = err.Error()
				return res
			}
		}
		mw.Close()
		body = buf
		contentType = mw.FormDataContentType()
	}

	method := step.Method
	if method == "" {
		method = http.MethodGet
	}
	req, err := http.NewRequest(method, u.String(), body)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	start := time.Now()
	resp, err := client.Do(req)
	res.DurationMs = time.Since(start).Milliseconds()
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		res.Error = err.Error()
		return res
	}

	res.Status = resp.StatusCode
	mediaType, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	res.ContentType = mediaType
	res.Body = describeBody(data, mediaType, dataPath)

	if step.Dzi != nil {
		snap, err := snapshotDzi(filepath.Join(dataPath, step.Dzi.Campaign, step.Dzi.Name), step.Dzi.Name)
		if err != nil {
			res.Error = "snapshot: " + err.Error()
		}
		res.Snapshot = snap
	}
	return res
}

func addFile(mw *multipart.Writer, field, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	part, err := mw.CreateFormFile(field, filepath.Base(path))
	if err != nil {
		return err
	}
	_, err = io.Copy(part, f)
	return err
}

// describeBody turns a response body into something stable to compare: JSON is
// re-encoded canonically, zips become their sorted entry list, short text is
// kept with the data path masked, and anything else becomes a size and hash.
func describeBody(data []byte, mediaType, dataPath string) any {
	text := maskPath(string(data), dataPath)
	var v any
	if json.Unmarshal([]byte(text), &v) == nil {
		return map[string]any{"json": v}
	}
	if zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data))); err == nil {
		entries := make([]string, 0, len(zr.File))
		for _, f := range zr.File {
			entries = append(entries, fmt.Sprintf("%s %d %08x", f.Name, f.UncompressedSize64, f.CRC32))
		}
		sort.Strings(entries)
		return map[string]any{"zip": entries}
	}
	if strings.HasPrefix(mediaType, "text/") || mediaType == "application/json" || mediaType == "" {
		if len(text) > 4096 {
			text = text[:4096]
		}
		return map[string]any{"text": text}
	}
	sum := sha256.Sum256(data)
	return map[string]any{"bytes": len(data), "sha256": hex.EncodeToString(sum[:])}
}

func maskPath(s, dataPath string) string {
	for _, p := range []string{dataPath, filepath.Clean(dataPath), filepath.ToSlash(dataPath), strings.ReplaceAll(dataPath, "/", `\`), strings.ReplaceAll(filepath.Clean(dataPath), `\`, `\\`)} {
		if p != "" && p != "." {
			s = strings.ReplaceAll(s, p, "<DATA>")
		}
	}
	return s
}

// snapshotDzi records a DZI folder: its <name>.json, every ordinary file with
// size, hash and image size, and a count for bulk folders (frames, uploaded
// videos, tile levels).
func snapshotDzi(dir, name string) (*DziSnapshot, error) {
	snap := &DziSnapshot{Files: map[string]FileEntry{}, Dirs: map[string]DirEntry{}}
	if raw, err := os.ReadFile(filepath.Join(dir, name+".json")); err == nil {
		var info any
		if json.Unmarshal(raw, &info) == nil {
			snap.Info = info
		}
	}
	err := filepath.Walk(dir, func(path string, fi os.FileInfo, err error) error {
		if err != nil || fi.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		rel = filepath.ToSlash(rel)
		if bulk := bulkDir(rel); bulk != "" {
			d := snap.Dirs[bulk]
			d.Count++
			d.Bytes += fi.Size()
			snap.Dirs[bulk] = d
			return nil
		}
		entry, err := describeFile(path, fi.Size())
		if err != nil {
			return err
		}
		snap.Files[rel] = entry
		return nil
	})
	return snap, err
}

func bulkDir(rel string) string {
	parts := strings.Split(rel, "/")
	for _, p := range parts[:len(parts)-1] {
		if p == "frames" || p == "uploaded_videos" || strings.HasSuffix(p, "_files") {
			return strings.Join(parts[:len(parts)-1], "/")
		}
	}
	return ""
}

func describeFile(path string, size int64) (FileEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return FileEntry{}, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return FileEntry{}, err
	}
	entry := FileEntry{Size: size, Sha256: hex.EncodeToString(h.Sum(nil))}
	if _, err := f.Seek(0, io.SeekStart); err == nil {
		if cfg, _, err := image.DecodeConfig(f); err == nil {
			entry.Width, entry.Height = cfg.Width, cfg.Height
		}
	}
	return entry, nil
}

// compare prints PASS, WARN or FAIL per step and returns 1 if anything failed.
// A checksum that differs while image size matches is a WARN: different tool
// builds can write different bytes for the same picture.
func compare(dirA, dirB string) int {
	a, b := load(dirA), load(dirB)
	byName := map[string]Result{}
	for _, r := range b {
		byName[r.Name] = r
	}
	failed := false
	for _, ra := range a {
		rb, ok := byName[ra.Name]
		if !ok {
			report("FAIL", ra.Name, "missing from "+dirB)
			failed = true
			continue
		}
		problems, warnings := diffResult(ra, rb)
		switch {
		case len(problems) > 0 && !ra.Informational:
			failed = true
			report("FAIL", ra.Name, strings.Join(problems, "; "))
		case len(problems) > 0 || len(warnings) > 0:
			report("WARN", ra.Name, strings.Join(append(problems, warnings...), "; "))
		default:
			report("PASS", ra.Name, "")
		}
	}
	if failed {
		return 1
	}
	return 0
}

func diffResult(a, b Result) (problems, warnings []string) {
	if a.Error != b.Error {
		problems = append(problems, fmt.Sprintf("error %q vs %q", a.Error, b.Error))
	}
	if a.Status != b.Status {
		problems = append(problems, fmt.Sprintf("status %d vs %d", a.Status, b.Status))
	}
	if a.ContentType != b.ContentType {
		problems = append(problems, fmt.Sprintf("content-type %q vs %q", a.ContentType, b.ContentType))
	}
	if !jsonEqual(a.Body, b.Body) {
		problems = append(problems, "body differs")
	}
	if (a.Snapshot == nil) != (b.Snapshot == nil) {
		problems = append(problems, "snapshot present in only one run")
		return
	}
	if a.Snapshot == nil {
		return
	}
	if !jsonEqual(a.Snapshot.Info, b.Snapshot.Info) {
		problems = append(problems, "dzi json differs")
	}
	for path, fa := range a.Snapshot.Files {
		fb, ok := b.Snapshot.Files[path]
		switch {
		case !ok:
			problems = append(problems, "missing file "+path)
		case fa.Width != fb.Width || fa.Height != fb.Height:
			problems = append(problems, fmt.Sprintf("%s size %dx%d vs %dx%d", path, fa.Width, fa.Height, fb.Width, fb.Height))
		case fa.Sha256 != fb.Sha256 && fa.Width > 0:
			warnings = append(warnings, path+" pixels may differ (same size, different checksum)")
		case fa.Sha256 != fb.Sha256:
			problems = append(problems, path+" content differs")
		}
	}
	for path := range b.Snapshot.Files {
		if _, ok := a.Snapshot.Files[path]; !ok {
			problems = append(problems, "extra file "+path)
		}
	}
	for dir, da := range a.Snapshot.Dirs {
		db := b.Snapshot.Dirs[dir]
		if da.Count != db.Count {
			problems = append(problems, fmt.Sprintf("%s has %d files vs %d", dir, da.Count, db.Count))
		}
	}
	for dir := range b.Snapshot.Dirs {
		if _, ok := a.Snapshot.Dirs[dir]; !ok {
			problems = append(problems, "extra folder "+dir)
		}
	}
	return
}

func jsonEqual(a, b any) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return bytes.Equal(ja, jb)
}

func load(dir string) []Result {
	raw, err := os.ReadFile(filepath.Join(dir, "results.json"))
	check(err)
	var results []Result
	check(json.Unmarshal(raw, &results))
	return results
}

func report(verdict, name, detail string) {
	if detail == "" {
		fmt.Printf("%-4s  %s\n", verdict, name)
		return
	}
	fmt.Printf("%-4s  %s: %s\n", verdict, name, detail)
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
