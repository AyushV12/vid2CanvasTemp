package services

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"annotations/internal/api"
	"annotations/internal/media"
	"annotations/internal/models"
	"annotations/internal/repositories/filesystem"
	"annotations/internal/workspace"
)

// fakeRunner stands in for ffmpeg, vips and extractCSV: 5 second videos of
// 50 frames, 160x120 images. ffmpeg writes its output file.
type fakeRunner struct {
	commands []string
	csvSpeed map[string]float64 // extractCSV speed per video name
}

func (f *fakeRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	f.commands = append(f.commands, name+" "+strings.Join(args, " "))
	switch name {
	case "ffprobe":
		if strings.Contains(strings.Join(args, " "), "format=duration") {
			return []byte("5.0\n"), nil
		}
		return []byte(`{"streams":[{"nb_frames":"50"}]}`), nil
	case "ffmpeg":
		return nil, os.WriteFile(args[len(args)-1], nil, 0644)
	case "vipsheader":
		if args[1] == "width" {
			return []byte("160"), nil
		}
		return []byte("120"), nil
	}
	if strings.HasSuffix(name, "extractCSV") {
		for video, speed := range f.csvSpeed {
			os.WriteFile(filepath.Join(args[1], strings.Split(video, ".")[0]+".csv"), []byte(csvData(speed)), 0644)
		}
	}
	return nil, nil
}

// csvData is 5 seconds of timing data at speed units per second.
func csvData(speed float64) string {
	var b strings.Builder
	b.WriteString("time,distance\n")
	for i := 0; i <= 50; i++ {
		fmt.Fprintf(&b, "%.1f,%g\n", float64(i)/10, speed*float64(i)/10)
	}
	return b.String()
}

func upload(index int, name, content string) models.Upload {
	return models.Upload{Index: index, Filename: name, Open: func() (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(content)), nil
	}}
}

func newDziService(t *testing.T, saveVideos bool) (*DziService, *fakeRunner, string) {
	t.Helper()
	root := t.TempDir()
	run := &fakeRunner{}
	ws := workspace.New(root)
	tools := media.New(media.Tools{Dir: "tools"}, run)
	return NewDziService(filesystem.NewDziRepository(ws), ws, tools, saveVideos), run, root
}

func csvInput(name string, frameLength float64, csvs ...string) CreateDziInput {
	in := CreateDziInput{Campaign: "c", Name: name, Mode: ModeCSV, Reverse: []bool{false}}
	for i, csv := range csvs {
		in.Videos = append(in.Videos, upload(i, fmt.Sprintf("v%d.mp4", i), "video"))
		in.CSVs = append(in.CSVs, upload(i, fmt.Sprintf("v%d.csv", i), csv))
		in.FrameLengths = append(in.FrameLengths, frameLength)
	}
	return in
}

func TestCreateRejectsIncompleteRequestsBeforeWriting(t *testing.T) {
	service, run, root := newDziService(t, false)
	two := csvInput("d", 7, csvData(10), csvData(10))
	cases := map[string]func(in *CreateDziInput){
		"no reverse": func(in *CreateDziInput) { in.Reverse = nil },
		"short reverse": func(in *CreateDziInput) {
			in.Reverse = []bool{true, false}
			in.Videos = append(in.Videos, upload(2, "v2.mp4", ""))
		},
		"missing csv":          func(in *CreateDziInput) { in.CSVs = in.CSVs[:1] },
		"missing frame length": func(in *CreateDziInput) { in.FrameLengths = nil },
		"no videos":            func(in *CreateDziInput) { in.Videos = nil },
		"bad direction":        func(in *CreateDziInput) { in.Direction = 2 },
		"structure lengths":    func(in *CreateDziInput) { in.Mode = ModeFullStructure; in.FullStructureLengths = []float64{40} },
		"offsets":              func(in *CreateDziInput) { in.Mode = ModeCSVWithOffsets; in.Offsets = []float64{5} },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			in := two
			in.Videos = append([]models.Upload(nil), two.Videos...)
			change(&in)
			_, err := service.Create(context.Background(), in)
			if api.StatusCode(err) != http.StatusBadRequest {
				t.Fatalf("err = %v (status %d), want 400", err, api.StatusCode(err))
			}
		})
	}
	if entries, _ := os.ReadDir(root); len(entries) != 0 || len(run.commands) != 0 {
		t.Fatalf("rejected requests wrote %v and ran %v", entries, run.commands)
	}

	if _, err := service.Create(context.Background(), CreateDziInput{Campaign: "..", Name: "d"}); api.PublicMessage(err) != "Failed to parse dzi meta values" {
		t.Fatalf("unsafe name: %v", err)
	}
}

// A frame length that divides the distance exactly leaves a rounding-sized
// partial frame (ratio about 1e-15). The legacy code then dropped the whole
// video and the build failed in vips; now only the partial frame is skipped.
func TestCreateSkipsPartialFrameThatRoundsToNothing(t *testing.T) {
	service, run, root := newDziService(t, false)
	info, err := service.Create(context.Background(), csvInput("d", 4.9, csvData(10), csvData(10)))
	if err != nil {
		t.Fatal(err)
	}
	if len(info.SingleFrameInfo) != 2 || info.SingleFrameInfo[1].FrameHeight != 120 {
		t.Fatalf("single_frame_info = %+v", info.SingleFrameInfo)
	}
	// 11 frames of 120px over 50 units.
	if info.PixelByUnitRatio != 1320.0/50 {
		t.Fatalf("pixel_by_unit_ratio = %v", info.PixelByUnitRatio)
	}
	joined := strings.Join(run.commands, "\n")
	if strings.Contains(joined, "crop") {
		t.Fatalf("partial frame was cropped:\n%s", joined)
	}
	if !strings.Contains(joined, "frame_0011.png") || strings.Contains(joined, "frame_0012.png") {
		t.Fatalf("expected 11 frames:\n%s", joined)
	}
	if _, err := os.Stat(filepath.Join(root, "c", "d", "d.json")); err != nil {
		t.Fatal(err)
	}
}

func TestCreateHeaderOnlyCSV(t *testing.T) {
	service, _, _ := newDziService(t, false)
	_, err := service.Create(context.Background(), csvInput("d", 5, "time,distance\n"))
	if got := api.PublicMessage(err); got != "Error extracting frames: no timing data for video 0" {
		t.Fatalf("err = %q", got)
	}
}

func TestCreateExtractedCSVsFollowVideoOrder(t *testing.T) {
	service, run, _ := newDziService(t, false)
	run.csvSpeed = map[string]float64{"b.mp4": 10, "a.mp4": 20}
	in := CreateDziInput{
		Campaign: "c", Name: "d", Mode: ModeExtractedCSV,
		Videos:       []models.Upload{upload(1, "a.mp4", ""), upload(0, "b.mp4", "")},
		FrameLengths: []float64{5},
		Reverse:      []bool{false},
	}
	info, err := service.Create(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(info.CsvNames, ",") != "b.csv,a.csv" {
		t.Fatalf("csv_names = %v", info.CsvNames)
	}
	// The first video (b.mp4, 50 units) sets the ratio: 10 full frames and
	// a padded partial one, 120px each. a.mp4 first would cover 100 units.
	if info.PixelByUnitRatio != 1320.0/50 {
		t.Fatalf("pixel_by_unit_ratio = %v", info.PixelByUnitRatio)
	}
}

func TestCreateExtractedModeUnavailable(t *testing.T) {
	service, run, root := newDziService(t, false)
	service.ExtractedModeUnavailable = "extractCSV has no linux build"
	in := CreateDziInput{
		Campaign: "c", Name: "d", Mode: ModeExtractedCSV,
		Videos:       []models.Upload{upload(0, "a.mp4", "")},
		FrameLengths: []float64{5},
		Reverse:      []bool{false},
	}
	_, err := service.Create(context.Background(), in)
	want := "DZI mode 4 (CSV from the video overlay) is not available: extractCSV has no linux build"
	if api.StatusCode(err) != http.StatusBadRequest || api.PublicMessage(err) != want {
		t.Fatalf("err = %v (status %d)", err, api.StatusCode(err))
	}
	if entries, _ := os.ReadDir(root); len(entries) != 0 || len(run.commands) != 0 {
		t.Fatalf("refused request wrote %v and ran %v", entries, run.commands)
	}
	// Other modes still build.
	if _, err := service.Create(context.Background(), csvInput("d", 7, csvData(10))); err != nil {
		t.Fatal(err)
	}
}

func TestCreateSaveVideos(t *testing.T) {
	for _, save := range []bool{false, true} {
		service, _, root := newDziService(t, save)
		if _, err := service.Create(context.Background(), csvInput("d", 7, csvData(10))); err != nil {
			t.Fatal(err)
		}
		_, err := os.Stat(filepath.Join(root, "c", "d", "uploaded_videos", "v0.mp4"))
		if kept := err == nil; kept != save {
			t.Errorf("save_videos=%v: video kept=%v", save, kept)
		}
		for _, gone := range []string{"frames", "output"} {
			if _, err := os.Stat(filepath.Join(root, "c", "d", gone)); err == nil {
				t.Errorf("%s left behind", gone)
			}
		}
	}
}

func TestCreateDebugUsesDebugFolder(t *testing.T) {
	service, _, root := newDziService(t, false)
	in := csvInput("ignored", 7, csvData(10))
	in.Debug, in.RowVal = true, 5
	info, err := service.Create(context.Background(), in)
	if err != nil {
		t.Fatal(err)
	}
	if info.FolderName != "debug" || info.RowVal != 0 {
		t.Fatalf("info = %+v", info)
	}
	if _, err := os.Stat(filepath.Join(root, "debug", "debug", "debug.json")); err != nil {
		t.Fatal(err)
	}
}
