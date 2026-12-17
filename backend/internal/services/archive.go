package services

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"annotations/internal/api"
)

// ZipDir writes every file and folder under srcDir into a zip at zipPath.
// Entry names come from filepath.Rel, so they use the OS separator, matching
// the legacy exports byte for byte.
func ZipDir(srcDir, zipPath string) (err error) {
	out, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := out.Close(); err == nil {
			err = cerr
		}
	}()

	archive := zip.NewWriter(out)
	defer func() {
		if cerr := archive.Close(); err == nil {
			err = cerr
		}
	}()

	return filepath.Walk(srcDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if info.IsDir() {
			_, err := archive.Create(rel + "/")
			return err
		}
		entry, err := archive.Create(rel)
		if err != nil {
			return err
		}
		src, err := os.Open(path)
		if err != nil {
			return err
		}
		defer src.Close()
		_, err = io.Copy(entry, src)
		return err
	})
}

// ExtractMessages holds the error texts a caller's legacy route returned for
// each failure, so extraction can be shared without changing responses.
type ExtractMessages struct {
	UnsafePath string // followed by the offending path
	MakeDir    string
	CreateFile string
	OpenEntry  string
	CopyEntry  string
}

// ExtractZip unpacks zipPath into destDir. An entry that would land outside
// destDir is refused as a validation error. Other failures are internal
// errors carrying the legacy message plus the cause.
func ExtractZip(zipPath, destDir string, msgs ExtractMessages) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return api.WrapError(api.ErrorTypeInternal, "Failed to open zip file: "+err.Error(), err)
	}
	defer zr.Close()

	prefix := filepath.Clean(destDir) + string(os.PathSeparator)
	for _, f := range zr.File {
		path := filepath.Join(destDir, f.Name)
		if !strings.HasPrefix(path, prefix) {
			return api.NewError(api.ErrorTypeValidation, msgs.UnsafePath+path)
		}
		if f.FileInfo().IsDir() {
			os.MkdirAll(path, f.Mode())
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return api.WrapError(api.ErrorTypeInternal, msgs.MakeDir+err.Error(), err)
		}
		if err := extractEntry(f, path, msgs); err != nil {
			return err
		}
	}
	return nil
}

func extractEntry(f *zip.File, path string, msgs ExtractMessages) error {
	dst, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, f.Mode())
	if err != nil {
		return api.WrapError(api.ErrorTypeInternal, msgs.CreateFile+err.Error(), err)
	}
	defer dst.Close()
	src, err := f.Open()
	if err != nil {
		return api.WrapError(api.ErrorTypeInternal, msgs.OpenEntry+err.Error(), err)
	}
	defer src.Close()
	if _, err := io.Copy(dst, src); err != nil {
		return api.WrapError(api.ErrorTypeInternal, msgs.CopyEntry+err.Error(), err)
	}
	return nil
}

// saveToTemp copies r into a new temporary file in dir and returns its path.
// The caller removes it.
func saveToTemp(dir string, r io.Reader) (string, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp(dir, "upload-*.zip")
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(tmp, r); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return "", fmt.Errorf("save upload: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return "", err
	}
	return tmp.Name(), nil
}
