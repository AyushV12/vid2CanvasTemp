package services

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"annotations/internal/media"
)

// stitchVideos joins each video's frames into frames/vid_NNNN.png. Strips
// shorter than the longest are padded with black at the end so every strip
// has the same length; in mode 3 each strip is also shifted by its offset
// with black at the start.
func (s *DziService) stitchVideos(ctx context.Context, b *dziBuild, frames extractedFrames) error {
	n := len(frames.videos)
	maxStreamLength := frames.maxStreamLength
	before := make([]int, n)

	if b.Mode == ModeCSVWithOffsets {
		frameLength := b.FrameLengths[0]
		for i, v := range frames.videos {
			// The offset in pixels: distance offset over distance per frame,
			// times the frame size along the scan direction.
			if b.Direction == DirectionDownToUp {
				before[i] = int((float64(v.frameHeight) / frameLength) * b.Offsets[i])
				maxStreamLength = max(maxStreamLength, before[i]+v.height)
			} else {
				before[i] = int((float64(v.frameWidth) / frameLength) * b.Offsets[i])
				maxStreamLength = max(maxStreamLength, before[i]+v.width)
			}
		}
	}

	for i, v := range frames.videos {
		length := v.height
		if b.Direction == DirectionLeftToRight {
			length = v.width
		}
		after := maxStreamLength - (length + before[i])
		if err := s.stitchVideo(ctx, b, i, v, before[i], after); err != nil {
			return err
		}
	}
	return nil
}

// stitchVideo joins one video's frames into a strip, adds black after the
// last frame (padding to the longest strip) and black before the first frame
// (the mode 3 offset).
//
// The strip runs top to bottom or left to right. It starts with the video's
// last frame for a forward down-to-up scan (the camera moves up the image)
// and for a reversed left-to-right scan.
func (s *DziService) stitchVideo(ctx context.Context, b *dziBuild, i int, v videoFrames, before, after int) error {
	framesDir := s.ws.FramesDir(b.Campaign, b.Name)
	dir := s.videoFramesDir(b, i)
	reverse := b.Reverse[i]
	leftToRight := b.Direction == DirectionLeftToRight
	axis := media.Vertical
	if leftToRight {
		axis = media.Horizontal
	}
	// blankSize is a black block of the given length along the scan direction.
	blankSize := func(length int) (int, int) {
		if leftToRight {
			return length, v.height
		}
		return v.width, length
	}
	// latestFirst: the strip starts with the video's last frame.
	latestFirst := leftToRight == reverse

	paths := make([]string, 0, v.count)
	for j := 0; j < v.count; j++ {
		frame := j + 1
		if latestFirst {
			frame = v.count - j
		}
		paths = append(paths, filepath.ToSlash(frameFile(dir, frame)))
	}

	blankAfter := ""
	if after != 0 {
		path := frameFile(dir, v.count+1)
		width, height := blankSize(after)
		if err := s.blankFrame(ctx, path, width, height); err != nil {
			return fmt.Errorf("failed to create blank frame : %w", err)
		}
		blankAfter = filepath.ToSlash(path)
	}

	finalPath := filepath.Join(framesDir, fmt.Sprintf("vid_%04d.png", i))
	stripPath := finalPath
	if before != 0 {
		stripPath = filepath.Join(dir, "after_frame_buff.png")
	}
	across := 1
	if leftToRight {
		across = len(paths)
	}

	if blankAfter == "" {
		if err := s.tools.Image.ArrayJoin(ctx, paths, stripPath, across); err != nil {
			return fmt.Errorf("failed to join final videos : %w", err)
		}
	} else {
		framesPath := filepath.Join(dir, "same_frame_buff.png")
		if err := s.tools.Image.ArrayJoin(ctx, paths, framesPath, across); err != nil {
			return fmt.Errorf("failed to join same frame final videos : %w", err)
		}
		// The padding goes after the video's last frame.
		first, second := framesPath, blankAfter
		if latestFirst {
			first, second = blankAfter, framesPath
		}
		if err := s.tools.Image.Join(ctx, first, second, stripPath, axis); err != nil {
			return fmt.Errorf("failed to join final videos : %w", err)
		}
	}

	if before != 0 {
		path := filepath.Join(dir, fmt.Sprintf("final_blank_frame_%04d.png", v.count+1))
		width, height := blankSize(before)
		if err := s.blankFrame(ctx, path, width, height); err != nil {
			return fmt.Errorf("failed to create blank frame : %w", err)
		}
		blankBefore := filepath.ToSlash(path)
		// The offset goes before the video's first frame.
		first, second := blankBefore, stripPath
		if latestFirst {
			first, second = stripPath, blankBefore
		}
		if err := s.tools.Image.Join(ctx, first, second, finalPath, axis); err != nil {
			return fmt.Errorf("failed to prepend blank frames on final videos : %w", err)
		}
	}
	return nil
}

// stitchFinal joins the per-video strips into output/final.png, side by side
// for a down-to-up scan and stacked for left-to-right, then removes the
// frames folder.
func (s *DziService) stitchFinal(ctx context.Context, b *dziBuild) (string, error) {
	framesDir := s.ws.FramesDir(b.Campaign, b.Name)
	strips := make([]string, len(b.videos))
	for i := range strips {
		strips[i] = filepath.ToSlash(filepath.Join(framesDir, fmt.Sprintf("vid_%04d.png", i)))
	}
	outputDir := s.ws.OutputDir(b.Campaign, b.Name)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", err
	}
	finalImage := filepath.ToSlash(filepath.Join(outputDir, "final.png"))
	across := 1
	if b.Direction == DirectionDownToUp {
		across = len(strips)
	}
	if err := s.tools.Image.ArrayJoin(ctx, strips, finalImage, across); err != nil {
		return "", fmt.Errorf("failed to join final videos : %w", err)
	}
	if err := os.RemoveAll(framesDir); err != nil {
		slog.Error("delete frames folder", "error", err)
	}
	return finalImage, nil
}
