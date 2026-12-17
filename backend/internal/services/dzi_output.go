package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"annotations/internal/api"
	"annotations/internal/models"
	"annotations/internal/workspace"
)

// The dzi_output folder holds DZIs opened on their own (the single-DZI
// viewer) rather than in a campaign. /uploadZip puts a DZI zip there and
// /downloadZip zips one back up.

// DownloadOutput zips dzi_output/<name> into the zipper folder, which is
// cleared first, and returns the zip's path.
func (s *DziService) DownloadOutput(ctx context.Context, name string) (string, error) {
	if name == "" {
		// The legacy route answered an empty 200 here.
		return "", api.NewError(api.ErrorTypeValidation, "Missing name")
	}
	if err := workspace.ValidateName(name); err != nil {
		return "", api.WrapError(api.ErrorTypeValidation, "Failed to parse names", err)
	}
	if err := resetDir(s.ws.ZipDir()); err != nil {
		return "", err
	}
	zipPath := filepath.Join(s.ws.ZipDir(), name+".zip")
	if err := ZipDir(s.ws.DziDir(workspace.DziOutputName, name), zipPath); err != nil {
		return "", api.WrapError(api.ErrorTypeInternal, "Failed to create zip: "+err.Error(), err)
	}
	return zipPath, nil
}

// UploadOutput unpacks an uploaded DZI zip into dzi_output/<name>, where
// name is the zip's file name without .zip, replacing any DZI of that name,
// and returns its DziInfo. The zip is kept in zipper/<name>/ as before.
func (s *DziService) UploadOutput(ctx context.Context, filename string, content io.Reader) (*models.DziInfo, error) {
	internal := func(msg string, err error) error { return api.WrapError(api.ErrorTypeInternal, msg, err) }
	name := strings.TrimSuffix(filename, filepath.Ext(filename))
	if workspace.ValidateName(name) != nil || workspace.ValidateName(filepath.Base(filename)) != nil {
		return nil, api.NewError(api.ErrorTypeValidation, "Invalid zip file name")
	}

	zipDir := filepath.Join(s.ws.ZipDir(), name)
	if err := os.RemoveAll(zipDir); err != nil {
		return nil, internal("failed to delete zip directory", err)
	}
	if err := os.MkdirAll(zipDir, 0755); err != nil {
		return nil, internal("failed to create zip directory", err)
	}
	// Only this DZI is replaced. The legacy route emptied all of dzi_output.
	dziDir := s.ws.DziDir(workspace.DziOutputName, name)
	if err := os.RemoveAll(dziDir); err != nil {
		return nil, internal("failed to delete dzi directory", err)
	}
	if err := os.MkdirAll(dziDir, 0755); err != nil {
		return nil, internal("failed to create dzi directory", err)
	}

	zipPath := filepath.Join(zipDir, filename)
	if err := writeFile(zipPath, content); err != nil {
		return nil, internal("Failed to write zip to disk", err)
	}
	msgs := ExtractMessages{UnsafePath: "illegal file path: "}
	if err := ExtractZip(zipPath, dziDir, msgs); err != nil {
		cause := err
		if appErr, ok := api.AsAppError(err); ok {
			cause = fmt.Errorf("%s", strings.TrimPrefix(appErr.Message, "Failed to open zip file: "))
		}
		return nil, internal(fmt.Sprintf("Failed to extract zip: %v", cause), err)
	}

	data, err := os.ReadFile(s.ws.DziInfoPath(workspace.DziOutputName, name))
	if err != nil {
		return nil, internal(fmt.Sprintf("Failed to read json: %v", err), err)
	}
	var info models.DziInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, internal(fmt.Sprintf("Failed to parse json: %v", err), err)
	}
	return &info, nil
}

func writeFile(path string, r io.Reader) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
