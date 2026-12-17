package services

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"annotations/internal/api"
	"annotations/internal/media"
	"annotations/internal/models"
	"annotations/internal/repositories"
	"annotations/internal/workspace"
)

// DZI modes (dzi_meta_data): where each video's time-to-distance data comes from.
const (
	ModeCSV                = 0 // an uploaded CSV per video
	ModeFullStructure      = 1 // full structure length and frame length
	ModeFrameSkipping      = 2 // a fixed number of frames per step
	ModeCSVWithOffsets     = 3 // one CSV for all videos, plus a start offset per video
	ModeExtractedCSV       = 4 // CSVs read from the video overlay by extractCSV
	DirectionDownToUp      = 0
	DirectionLeftToRight   = 1
	partialFrameName       = "partialFrame"
	errorExtractingFrames  = "Error extracting frames: %v"
	errorMergingVideos     = "Error merging video frames : %v"
	errorMergingFinal      = "Error merging final videos : %v"
	errorFinalImageSize    = "Error getting final image width : %v"
	errorGeneratingDZI     = "Error generating DZI: %v"
	errorExtractingCSV     = "Error extracting csv: %v"
	errorSavingVideos      = "Failed to save uploaded videos"
	errorSavingCSVs        = "Failed to save uploaded csvs"
	errorLoadingFolder     = "Failed to load videos from folder: "
	errorInvalidDziRequest = "Failed to parse dzi meta values"
)

// CreateDziInput is a parsed /dzis/create or /dzis/createFromFolder request.
// Exactly one of Videos and SourceFolder is set.
type CreateDziInput struct {
	Campaign string
	Name     string
	RowVal   float64
	ColVal   float64
	Debug    bool

	Mode      int
	Direction int

	Videos       []models.Upload
	SourceFolder string
	CSVs         []models.Upload

	FullStructureLengths []float64
	// FrameLengths holds lengthN, or frameSkippingNumberN in frame-skipping mode.
	FrameLengths []float64
	Offsets      []float64
	Reverse      []bool
}

// DziService holds the DZI use cases.
type DziService struct {
	repo  repositories.DziRepository
	ws    workspace.Workspace
	tools media.Toolset
	// saveVideos is config save_videos. Despite the name, true clears
	// uploaded_videos before each upload and false deletes the videos once
	// frames are extracted; both are legacy behaviour.
	saveVideos bool
	// ExtractedModeUnavailable, when set, refuses ModeExtractedCSV builds
	// with this reason. extractCSV only has a Windows build.
	ExtractedModeUnavailable string
}

func NewDziService(repo repositories.DziRepository, ws workspace.Workspace, tools media.Toolset, saveVideos bool) *DziService {
	return &DziService{repo: repo, ws: ws, tools: tools, saveVideos: saveVideos}
}

// dziBuild is one create request on its way through the pipeline.
type dziBuild struct {
	CreateDziInput
	videos     []string // paths of the videos to sample
	videoNames []string
	csvs       []string
	csvNames   []string
}

// Create builds a DZI from uploaded videos or from a folder of videos, in
// these steps: resolve and validate inputs, save uploads, get timing data,
// extract frames, stitch each video, stitch all videos, then dzsave and
// write the DziInfo.
func (s *DziService) Create(ctx context.Context, in CreateDziInput) (*models.DziInfo, error) {
	if in.Debug {
		in.Campaign, in.Name, in.RowVal, in.ColVal = workspace.DebugName, workspace.DebugName, 0, 0
	}
	if workspace.ValidateName(in.Campaign) != nil || workspace.ValidateName(in.Name) != nil {
		return nil, api.NewError(api.ErrorTypeInternal, errorInvalidDziRequest)
	}
	if in.Mode == ModeExtractedCSV && s.ExtractedModeUnavailable != "" {
		return nil, api.NewError(api.ErrorTypeValidation, "DZI mode 4 (CSV from the video overlay) is not available: "+s.ExtractedModeUnavailable)
	}

	b := &dziBuild{CreateDziInput: in}
	videoCount := len(in.Videos)
	if in.SourceFolder != "" {
		videos, err := s.folderVideos(in.Campaign, in.SourceFolder)
		if err != nil {
			return nil, api.WrapError(api.ErrorTypeValidation, errorLoadingFolder+err.Error(), err)
		}
		b.videos = videos
		for _, v := range videos {
			b.videoNames = append(b.videoNames, filepath.Base(v))
		}
		videoCount = len(videos)
	}
	b.expandSingleValues(videoCount)
	if err := b.validate(videoCount); err != nil {
		return nil, err
	}

	if err := s.saveInputs(ctx, b); err != nil {
		return nil, err
	}

	frames, err := s.extractFrames(ctx, b)
	if err != nil {
		return nil, api.WrapError(api.ErrorTypeInternal, fmt.Sprintf(errorExtractingFrames, err), err)
	}
	if err := s.stitchVideos(ctx, b, frames); err != nil {
		return nil, api.WrapError(api.ErrorTypeInternal, fmt.Sprintf(errorMergingVideos, err), err)
	}
	finalImage, err := s.stitchFinal(ctx, b)
	if err != nil {
		return nil, api.WrapError(api.ErrorTypeInternal, fmt.Sprintf(errorMergingFinal, err), err)
	}
	width, height, err := s.tools.Image.Size(ctx, finalImage)
	if err != nil {
		return nil, api.WrapError(api.ErrorTypeInternal, fmt.Sprintf(errorFinalImageSize, err), err)
	}

	info := &models.DziInfo{
		Direction:            b.Direction,
		DziMetaData:          b.Mode,
		IsReverse:            b.Reverse[0],
		PixelByUnitRatio:     frames.pixelByUnitRatio,
		Height:               float64(height),
		Width:                float64(width),
		RowVal:               b.RowVal,
		ColVal:               b.ColVal,
		CsvNames:             nonNil(b.csvNames),
		FullStructureLengths: nonNil(b.FullStructureLengths),
		FrameLengths:         nonNil(b.FrameLengths),
		OffsetValues:         nonNil(b.Offsets),
		SingleFrameInfo:      frames.singleFrameInfo(),
	}
	if err := s.saveDzi(ctx, b, finalImage, info); err != nil {
		return nil, api.WrapError(api.ErrorTypeInternal, fmt.Sprintf(errorGeneratingDZI, err), err)
	}
	return info, nil
}

// expandSingleValues applies one lengthN or reverseN value to every video,
// as the legacy form allows.
func (b *dziBuild) expandSingleValues(videoCount int) {
	if videoCount <= 1 {
		return
	}
	if len(b.FrameLengths) == 1 {
		b.FrameLengths = repeat(b.FrameLengths[0], videoCount)
	}
	if len(b.Reverse) == 1 {
		b.Reverse = repeat(b.Reverse[0], videoCount)
	}
}

// validate rejects requests the legacy pipeline crashed on part-way through,
// such as a missing reverseN or a CSV short of the video count.
func (b *dziBuild) validate(videoCount int) error {
	invalid := func(format string, args ...any) error {
		return api.NewError(api.ErrorTypeValidation, fmt.Sprintf(format, args...))
	}
	if b.Direction != DirectionDownToUp && b.Direction != DirectionLeftToRight {
		return invalid("Invalid value for direction")
	}
	if videoCount == 0 {
		return invalid("No videos to build the DZI from")
	}
	need := func(field string, have, want int) error {
		if have < want {
			return invalid("Missing %s: got %d, need %d", field, have, want)
		}
		return nil
	}
	checks := []error{need("reverse values", len(b.Reverse), videoCount)}
	switch b.Mode {
	case ModeCSV:
		checks = append(checks, need("CSV files", len(b.CSVs), videoCount), need("frame lengths", len(b.FrameLengths), videoCount))
	case ModeFullStructure:
		checks = append(checks, need("full structure lengths", len(b.FullStructureLengths), videoCount), need("frame lengths", len(b.FrameLengths), videoCount))
	case ModeFrameSkipping:
		checks = append(checks, need("frame skipping numbers", len(b.FrameLengths), videoCount))
	case ModeCSVWithOffsets:
		checks = append(checks, need("CSV files", len(b.CSVs), 1), need("frame lengths", len(b.FrameLengths), 1), need("offsets", len(b.Offsets), videoCount))
	case ModeExtractedCSV:
		checks = append(checks, need("frame lengths", len(b.FrameLengths), videoCount))
	default:
		return invalid("Invalid value for dziMetaData")
	}
	for _, err := range checks {
		if err != nil {
			return err
		}
	}
	return nil
}

// saveInputs stores uploaded videos and CSVs, or runs extractCSV.
func (s *DziService) saveInputs(ctx context.Context, b *dziBuild) error {
	if b.SourceFolder == "" {
		videos, names, err := s.repo.SaveVideos(ctx, b.Campaign, b.Name, b.Videos, s.saveVideos)
		if err != nil {
			return api.WrapError(api.ErrorTypeInternal, errorSavingVideos, err)
		}
		b.videos, b.videoNames = videos, names
	}
	switch b.Mode {
	case ModeCSV, ModeCSVWithOffsets:
		csvs, names, err := s.repo.SaveCSVs(ctx, b.Campaign, b.Name, b.CSVs)
		if err != nil {
			return api.WrapError(api.ErrorTypeInternal, errorSavingCSVs, err)
		}
		b.csvs, b.csvNames = csvs, names
	case ModeExtractedCSV:
		if err := s.extractCSVs(ctx, b); err != nil {
			return api.WrapError(api.ErrorTypeInternal, fmt.Sprintf(errorExtractingCSV, err), err)
		}
	}
	return nil
}

// extractCSVs runs extractCSV over uploaded_videos, which writes <name>.csv
// beside each video, and moves the CSVs to uploaded_csvs. The CSV name is the
// video name up to its first dot. A folder build still points extractCSV at
// uploaded_videos, as the legacy code did.
func (s *DziService) extractCSVs(ctx context.Context, b *dziBuild) error {
	videoDir := s.ws.VideosDir(b.Campaign, b.Name)
	csvDir := s.ws.CSVsDir(b.Campaign, b.Name)
	if err := s.tools.CSV.ExtractFolder(ctx, videoDir); err != nil {
		return err
	}
	if err := os.MkdirAll(csvDir, 0755); err != nil {
		return err
	}
	b.csvs = make([]string, len(b.videoNames))
	b.csvNames = make([]string, len(b.videoNames))
	for i, name := range b.videoNames {
		b.csvNames[i] = strings.Split(name, ".")[0] + ".csv"
		target := filepath.Join(csvDir, b.csvNames[i])
		if err := os.Rename(filepath.Join(videoDir, b.csvNames[i]), target); err != nil {
			return err
		}
		b.csvs[i] = target
	}
	return nil
}

// folderVideos lists the videos in source, sorted by name. A relative source
// is inside the campaign folder. Like the legacy route it creates a missing
// folder, which then fails as empty.
func (s *DziService) folderVideos(campaign, source string) ([]string, error) {
	if !filepath.IsAbs(source) {
		source = filepath.Join(s.ws.CampaignDir(campaign), source)
	}
	if err := os.MkdirAll(source, 0755); err != nil {
		return nil, fmt.Errorf("failed to access source folder: %w", err)
	}
	entries, err := os.ReadDir(source)
	if err != nil {
		return nil, fmt.Errorf("failed to read source folder: %w", err)
	}
	var videos []string
	for _, e := range entries {
		if !e.IsDir() && isVideoFile(e.Name()) {
			videos = append(videos, filepath.Join(source, e.Name()))
		}
	}
	if len(videos) == 0 {
		return nil, fmt.Errorf("no video files found in folder %s", source)
	}
	sort.Strings(videos)
	return videos, nil
}

func isVideoFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".mp4", ".mov", ".avi", ".mkv", ".wmv", ".flv", ".webm", ".mpeg", ".mpg":
		return true
	}
	return false
}

// saveDzi runs dzsave on the final image, writes <dzi>.json and removes the
// output folder.
func (s *DziService) saveDzi(ctx context.Context, b *dziBuild, finalImage string, info *models.DziInfo) error {
	if err := os.MkdirAll(s.ws.DziDir(b.Campaign, b.Name), 0755); err != nil {
		return err
	}
	base := s.ws.DziBasePath(b.Campaign, b.Name)
	if err := os.RemoveAll(base); err != nil {
		return err
	}
	if err := os.RemoveAll(s.ws.DziTilesDir(b.Campaign, b.Name)); err != nil {
		return err
	}
	if err := s.tools.Image.DzSave(ctx, finalImage, base); err != nil {
		return fmt.Errorf("failed to generate DZI: %w", err)
	}
	info.DziImage = workspace.DziImageField(b.Name)
	info.FolderName = b.Name
	if err := s.repo.WriteInfo(ctx, b.Campaign, b.Name, info); err != nil {
		return fmt.Errorf("failed to generate json: %w", err)
	}
	return os.RemoveAll(s.ws.OutputDir(b.Campaign, b.Name))
}

// removeVideos deletes uploaded_videos once frames are out, unless
// save_videos is set.
func (s *DziService) removeVideos(b *dziBuild) {
	if s.saveVideos {
		return
	}
	if err := os.RemoveAll(s.ws.VideosDir(b.Campaign, b.Name)); err != nil {
		slog.Error("delete uploaded videos", "error", err)
	}
}

func repeat[T any](v T, n int) []T {
	out := make([]T, n)
	for i := range out {
		out[i] = v
	}
	return out
}

// nonNil keeps empty lists as [] rather than null in the stored JSON.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
