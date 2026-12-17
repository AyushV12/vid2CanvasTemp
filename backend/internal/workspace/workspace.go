// Package workspace is the one place that knows the folder layout under
// data_path:
//
//	<root>/<campaign>/<dzi>/<dzi>.json        DziInfo
//	<root>/<campaign>/<dzi>/<dzi>.dzi         Deep Zoom descriptor
//	<root>/<campaign>/<dzi>/<dzi>_files/      tiles
//	<root>/<campaign>/<dzi>/uploaded_videos/  inputs
//	<root>/<campaign>/<dzi>/uploaded_csvs/
//	<root>/<campaign>/<dzi>/frames/           working files
//	<root>/<campaign>/<dzi>/output/
//	<root>/zipper/                            export scratch
//	<root>/dzi_output/                        zip import target
//	<root>/debug/                             debug-mode builds
package workspace

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const (
	DebugName     = "debug"
	ZipDirName    = "zipper"
	DziOutputName = "dzi_output"
	VideosName    = "uploaded_videos"
	CSVsName      = "uploaded_csvs"
	FramesName    = "frames"
	OutputName    = "output"
	FinalImage    = "final.png"
)

var ErrInvalidName = errors.New("invalid name")

type Workspace struct {
	Root string
}

func New(root string) Workspace {
	return Workspace{Root: root}
}

// ValidateName rejects names that would escape their folder. The legacy
// server joined names into paths unchecked, so "../x" reached outside
// data_path.
func ValidateName(name string) error {
	switch {
	case strings.TrimSpace(name) == "":
		return fmt.Errorf("%w: empty", ErrInvalidName)
	case name == "." || name == "..":
		return fmt.Errorf("%w: %q", ErrInvalidName, name)
	case strings.ContainsAny(name, `/\`+"\x00"):
		return fmt.Errorf("%w: %q contains a path separator", ErrInvalidName, name)
	}
	return nil
}

func (w Workspace) CampaignDir(campaign string) string {
	return filepath.Join(w.Root, campaign)
}

func (w Workspace) DziDir(campaign, dzi string) string {
	return filepath.Join(w.Root, campaign, dzi)
}

func (w Workspace) DziInfoPath(campaign, dzi string) string {
	return filepath.Join(w.DziDir(campaign, dzi), dzi+".json")
}

func (w Workspace) DziImagePath(campaign, dzi string) string {
	return filepath.Join(w.DziDir(campaign, dzi), dzi+".dzi")
}

// DziBasePath is what vips dzsave takes: it writes <base>.dzi and <base>_files.
func (w Workspace) DziBasePath(campaign, dzi string) string {
	return filepath.Join(w.DziDir(campaign, dzi), dzi)
}

func (w Workspace) DziTilesDir(campaign, dzi string) string {
	return filepath.Join(w.DziDir(campaign, dzi), dzi+"_files")
}

func (w Workspace) VideosDir(campaign, dzi string) string {
	return filepath.Join(w.DziDir(campaign, dzi), VideosName)
}

func (w Workspace) CSVsDir(campaign, dzi string) string {
	return filepath.Join(w.DziDir(campaign, dzi), CSVsName)
}

func (w Workspace) FramesDir(campaign, dzi string) string {
	return filepath.Join(w.DziDir(campaign, dzi), FramesName)
}

func (w Workspace) OutputDir(campaign, dzi string) string {
	return filepath.Join(w.DziDir(campaign, dzi), OutputName)
}

func (w Workspace) ZipDir() string {
	return filepath.Join(w.Root, ZipDirName)
}

func (w Workspace) DziOutputDir() string {
	return filepath.Join(w.Root, DziOutputName)
}

// IsReservedCampaign reports folders under the root that are not campaigns.
// dzi_output is deliberately absent: the legacy listing shows it as a
// campaign, and the refactor keeps that until the frontend says otherwise.
func IsReservedCampaign(name string) bool {
	return name == DebugName || name == ZipDirName
}

// DziImageField is the dzi_image value stored in DziInfo. It uses the OS
// separator ("/name\name.dzi" on Windows) exactly as the legacy server does;
// browsers normalise the backslash in the viewer URL.
func DziImageField(dzi string) string {
	return fmt.Sprintf("/%s", filepath.Join(dzi, dzi)) + ".dzi"
}
