package services

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"

	"annotations/internal/media"
	"annotations/internal/models"
	"annotations/internal/timing"
)

// videoFrames is what frame extraction produced for one video.
type videoFrames struct {
	count       int // frames written, including a partial last frame
	frameWidth  int // size of one frame
	frameHeight int
	width       int // size of the stitched strip
	height      int
}

// extractedFrames is the frame extraction result for every video.
type extractedFrames struct {
	videos []videoFrames
	// maxStreamLength is the longest strip along the scan direction.
	maxStreamLength  int
	pixelByUnitRatio float64
}

func (f extractedFrames) singleFrameInfo() []models.SingleFrameInfo {
	info := make([]models.SingleFrameInfo, len(f.videos))
	for i, v := range f.videos {
		info[i] = models.SingleFrameInfo{FrameHeight: float64(v.frameHeight), FrameWidth: float64(v.frameWidth)}
	}
	return info
}

// extractFrames samples every video into frames/video_<i>/frame_NNNN.png.
func (s *DziService) extractFrames(ctx context.Context, b *dziBuild) (extractedFrames, error) {
	result := extractedFrames{videos: make([]videoFrames, len(b.videos)), pixelByUnitRatio: 1}
	if err := os.MkdirAll(s.ws.FramesDir(b.Campaign, b.Name), 0755); err != nil {
		return result, err
	}
	for i := range b.videos {
		frames, finalDistance, totalFrames, err := s.extractVideoFrames(ctx, b, i)
		if err != nil {
			return result, err
		}
		result.videos[i] = frames

		streamLength := frames.height
		if b.Direction == DirectionLeftToRight {
			streamLength = frames.width
		}
		if i == 0 {
			// Pixels per unit of distance, from the first video.
			if finalDistance == 0 {
				finalDistance = float64(totalFrames)
			}
			result.pixelByUnitRatio = float64(streamLength) / finalDistance
		}
		if streamLength > result.maxStreamLength {
			result.maxStreamLength = streamLength
		}
	}
	s.removeVideos(b)
	return result, nil
}

// extractVideoFrames writes one video's frames and returns them with the
// last distance in its timing data and its total frame count.
func (s *DziService) extractVideoFrames(ctx context.Context, b *dziBuild, i int) (videoFrames, float64, int, error) {
	var frames videoFrames
	video := b.videos[i]
	dir := s.videoFramesDir(b, i)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return frames, 0, 0, err
	}

	duration, err := s.tools.Video.Duration(ctx, video)
	if err != nil {
		return frames, 0, 0, fmt.Errorf("failed to get video duration: %w", err)
	}
	totalFrames, err := s.tools.Video.FrameCount(ctx, video)
	if err != nil {
		return frames, 0, 0, fmt.Errorf("failed to get total frames: %w", err)
	}
	// Seeking right to the end returns no frame.
	duration -= 0.1

	points, err := b.timingPoints(i, duration, totalFrames)
	if err != nil {
		return frames, 0, 0, err
	}
	if len(points) == 0 {
		// The legacy code crashed here.
		return frames, 0, 0, fmt.Errorf("no timing data for video %d", i)
	}
	timestamps, lastFrameRatio, partialTimestamp := timing.InterpolateTimesForDistances(points, b.frameLength(i), duration)

	// Full frames. A frame ffmpeg cannot produce is skipped; usually that
	// is the last one.
	for j, at := range timestamps {
		if at >= duration {
			at = duration - 0.05
		}
		out := frameFile(dir, j+1)
		if err := s.tools.Video.ExtractFrame(ctx, video, at, out, b.Debug); err != nil {
			slog.Warn("frame not extracted", "video", i, "frame", j+1, "stderr", media.Stderr(err))
			continue
		}
		if _, err := os.Stat(out); err != nil {
			slog.Warn("frame not created", "video", i, "frame", j+1, "error", err)
			continue
		}
		frames.count++
		if j == 0 {
			frames.frameWidth, frames.frameHeight, err = s.tools.Image.Size(ctx, out)
			if err != nil {
				return frames, 0, 0, err
			}
		}
	}

	if lastFrameRatio != 0 {
		added, err := s.addPartialFrame(ctx, b, i, partialTimestamp, lastFrameRatio, frames.count+1)
		if err != nil {
			return frames, 0, 0, err
		}
		if added {
			frames.count++
		}
	}

	frames.width = frames.count * frames.frameWidth
	frames.height = frames.count * frames.frameHeight
	if b.Direction == DirectionLeftToRight {
		frames.height = frames.frameHeight
	} else {
		frames.width = frames.frameWidth
	}
	return frames, points[len(points)-1].Distance, totalFrames, nil
}

// timingPoints returns video i's time-to-distance data for the build mode.
func (b *dziBuild) timingPoints(i int, duration float64, totalFrames int) ([]timing.TimeDistance, error) {
	switch b.Mode {
	case ModeCSV, ModeExtractedCSV, ModeCSVWithOffsets:
		// Mode 3 has one CSV for every video.
		csv := b.csvs[0]
		if b.Mode != ModeCSVWithOffsets {
			csv = b.csvs[i]
		}
		points, err := timing.ParseCSVFile(csv)
		if err != nil {
			return nil, fmt.Errorf("failed to parse CSV for video %d: %w", i, err)
		}
		return points, nil
	case ModeFullStructure:
		return timing.FullStructureLengthPoints(b.FullStructureLengths[i], b.FrameLengths[i], duration), nil
	case ModeFrameSkipping:
		return timing.FrameSkippingPoints(totalFrames, b.FrameLengths[i], duration), nil
	}
	return nil, fmt.Errorf("unknown mode %d", b.Mode)
}

// frameLength is the distance one frame covers for video i. Modes 1 and 3
// use the first video's value for every video, as the legacy code does.
func (b *dziBuild) frameLength(i int) float64 {
	switch b.Mode {
	case ModeCSV, ModeExtractedCSV, ModeFrameSkipping:
		return b.FrameLengths[i]
	}
	return b.FrameLengths[0]
}

// addPartialFrame covers the distance left after the last full frame: it
// takes one more frame, crops the share of it that is still needed, pads it
// with black back to full size and saves it as frame number n. It reports
// false when the share rounds to no pixels.
func (s *DziService) addPartialFrame(ctx context.Context, b *dziBuild, i int, at, ratio float64, n int) (bool, error) {
	dir := s.videoFramesDir(b, i)
	reverse := b.Reverse[i]
	leftToRight := b.Direction == DirectionLeftToRight

	partial := filepath.Join(dir, partialFrameName+".png")
	if err := s.tools.Video.ExtractFrame(ctx, b.videos[i], at, partial, false); err != nil {
		slog.Error("partial frame not extracted", "video", i, "stderr", media.Stderr(err))
		return false, fmt.Errorf("failed to extract final partial frame: %w", err)
	}
	width, height, err := s.tools.Image.Size(ctx, partial)
	if err != nil {
		return false, fmt.Errorf("failed to get image size: %w", err)
	}

	cropLength := int(math.Min(ratio*float64(height), float64(height)))
	if leftToRight {
		cropLength = int(ratio * float64(width))
	}
	if cropLength <= 0 {
		// The legacy code skipped the rest of this video here, leaving it
		// with no size; now only the partial frame is left out.
		slog.Warn("partial frame too small, skipped", "video", i, "ratio", ratio)
		return false, nil
	}

	// Keep the part of the frame that comes first in the scan direction.
	left, top := 0, 0
	cropWidth, cropHeight := width, cropLength
	blankWidth, blankHeight := width, height-cropLength
	if leftToRight {
		cropWidth, cropHeight = cropLength, height
		blankWidth, blankHeight = width-cropLength, height
		if !reverse {
			left = width - cropLength
		}
	} else if reverse {
		top = height - cropLength
	}

	cropped := filepath.Join(dir, partialFrameName+"_cropped.png")
	if err := s.tools.Image.Crop(ctx, partial, cropped, left, top, cropWidth, cropHeight); err != nil {
		return false, fmt.Errorf("failed to crop final frame: %w", err)
	}
	blank := filepath.Join(dir, "temp_blank.png")
	if err := s.blankFrame(ctx, blank, blankWidth, blankHeight); err != nil {
		return false, fmt.Errorf("failed to create blank frame: %w", err)
	}

	first, second, axis := blank, cropped, media.Vertical
	if leftToRight {
		axis = media.Horizontal
	} else if reverse {
		first, second = cropped, blank
	}
	if err := s.tools.Image.Join(ctx, first, second, frameFile(dir, n), axis); err != nil {
		return false, fmt.Errorf("failed to join partial frames: %w", err)
	}
	return true, nil
}

// blankFrame writes a black image. The wrapped message matches the legacy
// createBlankFrame, which callers wrap again.
func (s *DziService) blankFrame(ctx context.Context, path string, width, height int) error {
	if err := s.tools.Image.Black(ctx, path, width, height); err != nil {
		return fmt.Errorf("failed to create blank frame: %w", err)
	}
	return nil
}

func (s *DziService) videoFramesDir(b *dziBuild, i int) string {
	return filepath.Join(s.ws.FramesDir(b.Campaign, b.Name), fmt.Sprintf("video_%d", i))
}

func frameFile(dir string, n int) string {
	return filepath.Join(dir, fmt.Sprintf("frame_%04d.png", n))
}
