package services

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"annotations/internal/api"
	"annotations/internal/models"
	"annotations/internal/repositories"
	"annotations/internal/workspace"
)

// CampaignService holds the campaign use cases. Error messages and status
// types reproduce the legacy routes exactly (see docs/refactor/api-contract.md),
// including the ones that are odd, such as a 500 for a bad delete request.
type CampaignService struct {
	repo repositories.CampaignRepository
	ws   workspace.Workspace
}

func NewCampaignService(repo repositories.CampaignRepository, ws workspace.Workspace) *CampaignService {
	return &CampaignService{repo: repo, ws: ws}
}

var campaignImportMessages = ExtractMessages{
	UnsafePath: "Invalid file path in zip: ",
	MakeDir:    "Failed to create directory: ",
	CreateFile: "Failed to create file: ",
	OpenEntry:  "Failed to read zip content: ",
	CopyEntry:  "Failed to copy file content: ",
}

func (s *CampaignService) List(ctx context.Context) ([]*models.Campaign, error) {
	campaigns, err := s.repo.List(ctx)
	if err != nil {
		return nil, api.WrapError(api.ErrorTypeInternal, "Unable to read home directory: "+err.Error(), err)
	}
	return campaigns, nil
}

func (s *CampaignService) Create(ctx context.Context, name string) error {
	if !validCampaignName(name) {
		return api.NewError(api.ErrorTypeValidation, "Failed to parse names")
	}
	if err := s.ensureFree(ctx, name); err != nil {
		return err
	}
	if err := s.repo.Create(ctx, name); err != nil {
		return api.WrapError(api.ErrorTypeInternal, "Failed to create Campaign", err)
	}
	return nil
}

func (s *CampaignService) Rename(ctx context.Context, oldName, newName string) error {
	if !validCampaignName(oldName) || !validCampaignName(newName) {
		return api.NewError(api.ErrorTypeValidation, "Failed to parse names")
	}
	if oldName == newName {
		return api.NewError(api.ErrorTypeValidation, "New Campaign Name should be different")
	}
	if err := s.ensureFree(ctx, newName); err != nil {
		return err
	}
	if err := s.repo.Rename(ctx, oldName, newName); err != nil {
		return api.WrapError(api.ErrorTypeInternal, "Failed to edit campaign directory name", err)
	}
	return nil
}

func (s *CampaignService) Delete(ctx context.Context, name string) error {
	if !validCampaignName(name) {
		// The legacy route answers 500 here, not 400.
		return api.NewError(api.ErrorTypeInternal, "Failed to parse names")
	}
	if err := s.repo.Delete(ctx, name); err != nil {
		return api.WrapError(api.ErrorTypeInternal, "Failed to delete Campaign", err)
	}
	return nil
}

// Export zips the campaign into the zipper folder and returns the zip's path.
// The zipper folder is cleared first, as before.
func (s *CampaignService) Export(ctx context.Context, name string) (string, error) {
	if name == "" {
		// The legacy route answered an empty 200 here.
		return "", api.NewError(api.ErrorTypeValidation, "Missing campaign_name")
	}
	if err := resetDir(s.ws.ZipDir()); err != nil {
		return "", err
	}
	if err := workspace.ValidateName(name); err != nil {
		return "", api.WrapError(api.ErrorTypeValidation, "Failed to parse names", err)
	}
	zipPath := filepath.Join(s.ws.ZipDir(), name+".zip")
	if err := ZipDir(s.ws.CampaignDir(name), zipPath); err != nil {
		return "", api.WrapError(api.ErrorTypeInternal, "Failed to create zip: "+err.Error(), err)
	}
	return zipPath, nil
}

// Import unpacks an uploaded campaign zip into a new campaign named after the
// file (xyz.zip becomes campaign xyz). It returns the campaign folder.
func (s *CampaignService) Import(ctx context.Context, filename string, content io.Reader) (string, error) {
	name := strings.TrimSuffix(filename, filepath.Ext(filename))
	if err := workspace.ValidateName(name); err != nil {
		return "", api.WrapError(api.ErrorTypeValidation, "Failed to parse names", err)
	}
	if err := s.ensureFree(ctx, name); err != nil {
		return "", err
	}
	destDir := s.ws.CampaignDir(name)
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return "", api.WrapError(api.ErrorTypeInternal, "Failed to create directory: "+err.Error(), err)
	}
	tmp, err := saveToTemp(s.ws.Root, content)
	if err != nil {
		return "", api.WrapError(api.ErrorTypeInternal, "Failed to save uploaded file: "+err.Error(), err)
	}
	defer os.Remove(tmp)
	if err := ExtractZip(tmp, destDir, campaignImportMessages); err != nil {
		return "", err
	}
	return destDir, nil
}

// ensureFree fails when a campaign with this name exists. The legacy server
// answers 400 for a taken name, so this is a validation error, not a conflict.
func (s *CampaignService) ensureFree(ctx context.Context, name string) error {
	exists, err := s.repo.Exists(ctx, name)
	if err != nil {
		return api.WrapError(api.ErrorTypeInternal, "Failed to check campaign names", err)
	}
	if exists {
		return api.WrapError(api.ErrorTypeValidation, "Campaign Name already exists", repositories.ErrAlreadyExists)
	}
	return nil
}

func validCampaignName(name string) bool {
	return name != "" && !workspace.IsReservedCampaign(name) && workspace.ValidateName(name) == nil
}

// resetDir empties dir, creating it if needed, with the legacy messages.
func resetDir(dir string) error {
	if err := os.RemoveAll(dir); err != nil {
		return api.WrapError(api.ErrorTypeInternal, "Failed to delete zipper directory", err)
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return api.WrapError(api.ErrorTypeInternal, "Failed to create zipper directory", fmt.Errorf("create %s: %w", dir, err))
	}
	return nil
}
