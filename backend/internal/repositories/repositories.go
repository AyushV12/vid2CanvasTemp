// Package repositories defines storage interfaces. Services depend on these,
// never on a concrete store. The filesystem implementation reproduces the
// legacy folder layout; a Postgres one can be added later beside it.
package repositories

import (
	"context"
	"errors"
	"fmt"

	"annotations/internal/models"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	// ErrInvalidData marks stored data that exists but cannot be parsed.
	ErrInvalidData = errors.New("invalid data")
)

// RenameStep is one move in a DZI rename.
type RenameStep string

const (
	RenameInfoFile RenameStep = "info file"
	RenameTiles    RenameStep = "tiles folder"
	RenameImage    RenameStep = "dzi file"
	RenameFolder   RenameStep = "dzi folder"
)

// RenameError says which step of a DZI rename failed. Steps before it have
// already happened.
type RenameError struct {
	Step RenameStep
	Err  error
}

func (e *RenameError) Error() string { return fmt.Sprintf("rename %s: %v", e.Step, e.Err) }
func (e *RenameError) Unwrap() error { return e.Err }

type CampaignRepository interface {
	// List returns every campaign with its DZIs. A DZI whose JSON is
	// missing or unreadable is still listed, with a zero DziInfo.
	List(ctx context.Context) ([]*models.Campaign, error)
	Exists(ctx context.Context, name string) (bool, error)
	Create(ctx context.Context, name string) error
	Rename(ctx context.Context, oldName, newName string) error
	// Delete removes the campaign and everything in it. Deleting a missing
	// campaign is not an error.
	Delete(ctx context.Context, name string) error
}

type DziRepository interface {
	Exists(ctx context.Context, campaign, dzi string) (bool, error)
	// ReadInfo returns ErrNotFound when there is no <dzi>.json and
	// ErrInvalidData when it does not parse.
	ReadInfo(ctx context.Context, campaign, dzi string) (*models.DziInfo, error)
	WriteInfo(ctx context.Context, campaign, dzi string, info *models.DziInfo) error
	// Rename moves <old>.json, <old>_files, <old>.dzi and finally the DZI
	// folder to the new name. It does not change the stored DziInfo. A
	// failed move is reported as a *RenameError.
	Rename(ctx context.Context, campaign, oldName, newName string) error
	// Delete removes the DZI folder. Deleting a missing DZI is not an error.
	Delete(ctx context.Context, campaign, dzi string) error

	// SaveVideos stores uploads in uploaded_videos, ordered by Index. With
	// replace set, the folder is emptied first.
	SaveVideos(ctx context.Context, campaign, dzi string, uploads []models.Upload, replace bool) (paths, names []string, err error)
	// SaveCSVs stores uploads in uploaded_csvs, ordered by Index.
	SaveCSVs(ctx context.Context, campaign, dzi string, uploads []models.Upload) (paths, names []string, err error)
	// CSVPath returns the path of a stored CSV, or ErrNotFound.
	CSVPath(ctx context.Context, campaign, dzi, name string) (string, error)
}
