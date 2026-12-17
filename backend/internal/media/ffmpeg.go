package media

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Video reads and samples video files.
type Video interface {
	Duration(ctx context.Context, video string) (float64, error)
	FrameCount(ctx context.Context, video string) (int, error)
	// ExtractFrame writes the frame at the given second to out. pad adds the
	// 10px black border debug builds use.
	ExtractFrame(ctx context.Context, video string, at float64, out string, pad bool) error
}

// FFmpegVideo implements Video with ffmpeg and ffprobe.
type FFmpegVideo struct {
	FFmpeg  string
	FFprobe string
	Run     Runner
}

func (f FFmpegVideo) Duration(ctx context.Context, video string) (float64, error) {
	out, err := f.Run.Run(ctx, f.FFprobe, "-v", "error", "-show_entries",
		"format=duration", "-of", "default=noprint_wrappers=1:nokey=1", video)
	if err != nil {
		return 0, fmt.Errorf("failed to get video duration: %w", err)
	}
	duration, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid duration output: %w", err)
	}
	return duration, nil
}

// FrameCount reads nb_frames from the container, and counts frames when the
// container does not record it (common for recorded streams).
func (f FFmpegVideo) FrameCount(ctx context.Context, video string) (int, error) {
	out, err := f.Run.Run(ctx, f.FFprobe,
		"-v", "quiet",
		"-select_streams", "v:0",
		"-show_entries", "stream=nb_frames",
		"-of", "json",
		video,
	)
	if err != nil {
		return 0, fmt.Errorf("ffprobe error: %v", err)
	}
	var probe struct {
		Streams []struct {
			NBFrames string `json:"nb_frames"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(out, &probe); err != nil {
		return 0, fmt.Errorf("failed to parse ffprobe JSON: %v", err)
	}
	if len(probe.Streams) > 0 && probe.Streams[0].NBFrames != "" {
		var frames int
		fmt.Sscanf(probe.Streams[0].NBFrames, "%d", &frames)
		if frames > 0 {
			return frames, nil
		}
	}

	out, err = f.Run.Run(ctx, f.FFprobe,
		"-v", "quiet",
		"-count_frames",
		"-select_streams", "v:0",
		"-show_entries", "stream=nb_read_frames",
		"-of", "json",
		video,
	)
	if err != nil {
		return 0, fmt.Errorf("ffprobe fallback error: %v", err)
	}
	var counted struct {
		Streams []struct {
			NBReadFrames string `json:"nb_read_frames"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(out, &counted); err != nil {
		return 0, fmt.Errorf("failed to parse fallback ffprobe JSON: %v", err)
	}
	if len(counted.Streams) == 0 || counted.Streams[0].NBReadFrames == "" {
		return 0, fmt.Errorf("frame count not found in ffprobe output")
	}
	var frames int
	fmt.Sscanf(counted.Streams[0].NBReadFrames, "%d", &frames)
	return frames, nil
}

func (f FFmpegVideo) ExtractFrame(ctx context.Context, video string, at float64, out string, pad bool) error {
	args := []string{"-ss", fmt.Sprintf("%.3f", at), "-i", video, "-frames:v", "1"}
	if pad {
		args = append(args, "-vf", "pad=iw+20:ih+20:10:10:black")
	}
	args = append(args, out)
	_, err := f.Run.Run(ctx, f.FFmpeg, args...)
	return err
}
