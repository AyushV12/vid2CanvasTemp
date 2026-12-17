package services

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"annotations/internal/api"
	"annotations/internal/models"
	"annotations/internal/repositories"
	"annotations/internal/workspace"
)

var dziImportMessages = ExtractMessages{
	UnsafePath: "Invalid file path inside zip: ",
	MakeDir:    "Failed to create directory: ",
	CreateFile: "Failed to create file: ",
	OpenEntry:  "Failed to open zip entry: ",
	CopyEntry:  "Failed to extract file: ",
}

// Edit renames a DZI and sets its row and column (rounded to one decimal).
// The stored DziInfo is rewritten first, then the files and folder are
// renamed, as the legacy route does.
func (s *DziService) Edit(ctx context.Context, campaign, oldName, newName string, rowVal, colVal float64) error {
	internal := func(msg string, err error) error { return api.WrapError(api.ErrorTypeInternal, msg, err) }
	if validNames(campaign, oldName, newName) != nil {
		return internal("Failed to parse names", nil)
	}
	info, err := s.repo.ReadInfo(ctx, campaign, oldName)
	if errors.Is(err, repositories.ErrInvalidData) {
		return internal("Failed to unmarshal data", err)
	}
	if err != nil {
		return internal("Failed to read file", err)
	}
	if oldName != newName {
		// The legacy route renamed the files inside the folder before
		// finding the new name taken, leaving the DZI half renamed.
		exists, err := s.repo.Exists(ctx, campaign, newName)
		if err != nil || exists {
			return internal("Failed to edit main dzi folder", err)
		}
	}

	info.RowVal = models.Round1(rowVal)
	info.ColVal = models.Round1(colVal)
	info.DziImage = workspace.DziImageField(newName)
	info.FolderName = newName
	if err := s.repo.WriteInfo(ctx, campaign, oldName, info); err != nil {
		return internal("Failed to write data", err)
	}

	err = s.repo.Rename(ctx, campaign, oldName, newName)
	var renameErr *repositories.RenameError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &renameErr) && renameErr.Step == repositories.RenameInfoFile:
		return internal("Failed to rename", err)
	case errors.As(err, &renameErr) && renameErr.Step != repositories.RenameFolder:
		return internal("Failed to edit dzi", err)
	default:
		return internal("Failed to edit main dzi folder", err)
	}
}

// Delete removes a DZI folder. Deleting a missing DZI succeeds.
func (s *DziService) Delete(ctx context.Context, campaign, name string) error {
	if validNames(campaign, name) != nil {
		return api.NewError(api.ErrorTypeInternal, "Failed to parse names")
	}
	if err := s.repo.Delete(ctx, campaign, name); err != nil {
		return api.WrapError(api.ErrorTypeInternal, "Failed to delete dzi", err)
	}
	return nil
}

// Export zips a DZI folder into the zipper folder, which is cleared first,
// and returns the zip's path.
func (s *DziService) Export(ctx context.Context, campaign, name string) (string, error) {
	if campaign == "" || name == "" {
		// The legacy route answered an empty 200 here.
		return "", api.NewError(api.ErrorTypeValidation, "Missing campaign_name or dzi_name")
	}
	if err := resetDir(s.ws.ZipDir()); err != nil {
		return "", err
	}
	if err := validNames(campaign, name); err != nil {
		return "", api.WrapError(api.ErrorTypeValidation, "Failed to parse names", err)
	}
	zipPath := filepath.Join(s.ws.ZipDir(), name+".zip")
	if err := ZipDir(s.ws.DziDir(campaign, name), zipPath); err != nil {
		return "", api.WrapError(api.ErrorTypeInternal, "Failed to create zip: "+err.Error(), err)
	}
	return zipPath, nil
}

// Import unpacks an uploaded DZI zip into the campaign, as a DZI named
// after the file (xyz.zip becomes xyz). It returns the DZI folder.
func (s *DziService) Import(ctx context.Context, campaign, filename string, content io.Reader) (string, error) {
	if campaign == "" {
		return "", api.NewError(api.ErrorTypeValidation, "Missing campaign_name in form data")
	}
	name := strings.TrimSuffix(filename, filepath.Ext(filename))
	if err := validNames(campaign, name); err != nil {
		return "", api.WrapError(api.ErrorTypeValidation, "Failed to parse names", err)
	}
	destDir := s.ws.DziDir(campaign, name)
	if _, err := os.Stat(destDir); err == nil {
		return "", api.WrapError(api.ErrorTypeValidation, "DZI folder already exists for this campaign", repositories.ErrAlreadyExists)
	}
	if err := os.MkdirAll(s.ws.CampaignDir(campaign), 0755); err != nil {
		return "", api.WrapError(api.ErrorTypeInternal, "Failed to create campaign directory: "+err.Error(), err)
	}
	tmp, err := saveToTemp(s.ws.Root, content)
	if err != nil {
		return "", api.WrapError(api.ErrorTypeInternal, "Failed to save uploaded file: "+err.Error(), err)
	}
	defer os.Remove(tmp)
	if err := ExtractZip(tmp, destDir, dziImportMessages); err != nil {
		return "", err
	}
	return destDir, nil
}

// CSVPath returns a stored CSV's path for download.
func (s *DziService) CSVPath(ctx context.Context, campaign, name, csvName string) (string, error) {
	path, err := s.repo.CSVPath(ctx, campaign, name, csvName)
	if err != nil {
		// An unsafe name is reported as not found too: it cannot be in the
		// CSV folder.
		return "", api.WrapError(api.ErrorTypeNotFound, "CSV file not found: "+csvName, err)
	}
	return path, nil
}

func validNames(names ...string) error {
	for _, n := range names {
		if err := workspace.ValidateName(n); err != nil {
			return err
		}
	}
	return nil
}
