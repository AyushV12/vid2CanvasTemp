// Package filesystem implements the repositories on folders and JSON files
// under data_path, matching the legacy server's layout.
package filesystem

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"annotations/internal/models"
	"annotations/internal/repositories"
	"annotations/internal/workspace"
)

type CampaignRepository struct {
	ws workspace.Workspace
}

func NewCampaignRepository(ws workspace.Workspace) *CampaignRepository {
	return &CampaignRepository{ws: ws}
}

var _ repositories.CampaignRepository = (*CampaignRepository)(nil)

func (r *CampaignRepository) List(ctx context.Context) ([]*models.Campaign, error) {
	entries, err := os.ReadDir(r.ws.Root)
	if err != nil {
		return nil, fmt.Errorf("read data folder: %w", err)
	}

	var campaigns []*models.Campaign
	for _, entry := range entries {
		if !entry.IsDir() || workspace.IsReservedCampaign(entry.Name()) {
			continue
		}
		dziEntries, err := os.ReadDir(r.ws.CampaignDir(entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read campaign %q: %w", entry.Name(), err)
		}

		var dzis []*models.Dzi
		for _, dziEntry := range dziEntries {
			if !dziEntry.IsDir() {
				continue
			}
			// Unreadable JSON leaves a zero DziInfo, as before.
			var info models.DziInfo
			if data, err := os.ReadFile(r.ws.DziInfoPath(entry.Name(), dziEntry.Name())); err == nil {
				json.Unmarshal(data, &info)
			}
			dzis = append(dzis, &models.Dzi{Name: dziEntry.Name(), DziInfo: info})
		}
		campaigns = append(campaigns, &models.Campaign{Name: entry.Name(), DZIs: dzis})
	}
	return campaigns, nil
}

// Exists ignores the reserved folders, so "debug" and "zipper" never count
// as existing campaigns.
func (r *CampaignRepository) Exists(ctx context.Context, name string) (bool, error) {
	if workspace.IsReservedCampaign(name) {
		return false, nil
	}
	info, err := os.Stat(r.ws.CampaignDir(name))
	switch {
	case err == nil:
		return info.IsDir(), nil
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	default:
		return false, err
	}
}

func (r *CampaignRepository) Create(ctx context.Context, name string) error {
	if err := workspace.ValidateName(name); err != nil {
		return err
	}
	if err := os.MkdirAll(r.ws.CampaignDir(name), 0755); err != nil {
		return fmt.Errorf("create campaign %q: %w", name, err)
	}
	return nil
}

func (r *CampaignRepository) Rename(ctx context.Context, oldName, newName string) error {
	if err := validateNames(oldName, newName); err != nil {
		return err
	}
	if err := os.Rename(r.ws.CampaignDir(oldName), r.ws.CampaignDir(newName)); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("campaign %q: %w", oldName, repositories.ErrNotFound)
		}
		return fmt.Errorf("rename campaign %q: %w", oldName, err)
	}
	return nil
}

func (r *CampaignRepository) Delete(ctx context.Context, name string) error {
	if err := workspace.ValidateName(name); err != nil {
		return err
	}
	if err := os.RemoveAll(r.ws.CampaignDir(name)); err != nil {
		return fmt.Errorf("delete campaign %q: %w", name, err)
	}
	return nil
}

func validateNames(names ...string) error {
	for _, name := range names {
		if err := workspace.ValidateName(name); err != nil {
			return err
		}
	}
	return nil
}
