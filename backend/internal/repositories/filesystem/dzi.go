package filesystem

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"annotations/internal/models"
	"annotations/internal/repositories"
	"annotations/internal/workspace"
)

type DziRepository struct {
	ws workspace.Workspace
}

func NewDziRepository(ws workspace.Workspace) *DziRepository {
	return &DziRepository{ws: ws}
}

var _ repositories.DziRepository = (*DziRepository)(nil)

func (r *DziRepository) Exists(ctx context.Context, campaign, dzi string) (bool, error) {
	if err := validateNames(campaign, dzi); err != nil {
		return false, err
	}
	_, err := os.Stat(r.ws.DziDir(campaign, dzi))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	default:
		return false, err
	}
}

func (r *DziRepository) ReadInfo(ctx context.Context, campaign, dzi string) (*models.DziInfo, error) {
	if err := validateNames(campaign, dzi); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(r.ws.DziInfoPath(campaign, dzi))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("dzi %q in %q: %w", dzi, campaign, repositories.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("read dzi info: %w", err)
	}
	var info models.DziInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("parse dzi info: %w: %w", repositories.ErrInvalidData, err)
	}
	return &info, nil
}

// WriteInfo writes indented JSON, the format the legacy server stores.
func (r *DziRepository) WriteInfo(ctx context.Context, campaign, dzi string, info *models.DziInfo) error {
	if err := validateNames(campaign, dzi); err != nil {
		return err
	}
	path := r.ws.DziInfoPath(campaign, dzi)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return fmt.Errorf("encode dzi info: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write dzi info: %w", err)
	}
	return nil
}

func (r *DziRepository) Rename(ctx context.Context, campaign, oldName, newName string) error {
	if err := validateNames(campaign, oldName, newName); err != nil {
		return err
	}
	if oldName == newName {
		return nil
	}
	dir := r.ws.DziDir(campaign, oldName)
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("dzi %q in %q: %w", oldName, campaign, repositories.ErrNotFound)
	}
	if _, err := os.Stat(r.ws.DziDir(campaign, newName)); err == nil {
		return fmt.Errorf("dzi %q in %q: %w", newName, campaign, repositories.ErrAlreadyExists)
	}
	// Same order as the legacy edit: files inside the folder, then the folder.
	moves := []struct {
		step     repositories.RenameStep
		from, to string
	}{
		{repositories.RenameInfoFile, oldName + ".json", newName + ".json"},
		{repositories.RenameTiles, oldName + "_files", newName + "_files"},
		{repositories.RenameImage, oldName + ".dzi", newName + ".dzi"},
	}
	for _, m := range moves {
		if err := os.Rename(filepath.Join(dir, m.from), filepath.Join(dir, m.to)); err != nil {
			return &repositories.RenameError{Step: m.step, Err: err}
		}
	}
	if err := os.Rename(dir, r.ws.DziDir(campaign, newName)); err != nil {
		return &repositories.RenameError{Step: repositories.RenameFolder, Err: err}
	}
	return nil
}

func (r *DziRepository) Delete(ctx context.Context, campaign, dzi string) error {
	if err := validateNames(campaign, dzi); err != nil {
		return err
	}
	if err := os.RemoveAll(r.ws.DziDir(campaign, dzi)); err != nil {
		return fmt.Errorf("delete dzi: %w", err)
	}
	return nil
}

func (r *DziRepository) SaveVideos(ctx context.Context, campaign, dzi string, uploads []models.Upload, replace bool) ([]string, []string, error) {
	if err := validateNames(campaign, dzi); err != nil {
		return nil, nil, err
	}
	dir := r.ws.VideosDir(campaign, dzi)
	if replace {
		if err := os.RemoveAll(dir); err != nil {
			return nil, nil, fmt.Errorf("clear videos: %w", err)
		}
	}
	return saveUploads(dir, uploads)
}

func (r *DziRepository) SaveCSVs(ctx context.Context, campaign, dzi string, uploads []models.Upload) ([]string, []string, error) {
	if err := validateNames(campaign, dzi); err != nil {
		return nil, nil, err
	}
	return saveUploads(r.ws.CSVsDir(campaign, dzi), uploads)
}

func (r *DziRepository) CSVPath(ctx context.Context, campaign, dzi, name string) (string, error) {
	if err := validateNames(campaign, dzi, name); err != nil {
		return "", err
	}
	path := filepath.Join(r.ws.CSVsDir(campaign, dzi), name)
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("csv %q: %w", name, repositories.ErrNotFound)
		}
		return "", err
	}
	return path, nil
}

// saveUploads writes uploads into dir and returns their paths and original
// names, both ordered by Index. The legacy server returned names in random
// map order, which could pair a CSV name with the wrong video.
func saveUploads(dir string, uploads []models.Upload) ([]string, []string, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, nil, fmt.Errorf("create %s: %w", dir, err)
	}
	sorted := append([]models.Upload(nil), uploads...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Index < sorted[j].Index })

	paths := make([]string, 0, len(sorted))
	names := make([]string, 0, len(sorted))
	for _, u := range sorted {
		name := filepath.Base(u.Filename)
		if err := workspace.ValidateName(name); err != nil {
			return nil, nil, err
		}
		path := filepath.Join(dir, name)
		if err := writeUpload(path, u); err != nil {
			return nil, nil, err
		}
		paths = append(paths, path)
		names = append(names, u.Filename)
	}
	return paths, names, nil
}

func writeUpload(path string, u models.Upload) error {
	src, err := u.Open()
	if err != nil {
		return fmt.Errorf("open upload %q: %w", u.Filename, err)
	}
	defer src.Close()
	dst, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if _, err := io.Copy(dst, src); err != nil {
		dst.Close()
		return fmt.Errorf("save %q: %w", u.Filename, err)
	}
	return dst.Close()
}
