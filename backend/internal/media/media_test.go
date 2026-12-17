package media

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// fakeRunner records every command and answers from a script.
type fakeRunner struct {
	calls   [][]string
	replies []reply
}

type reply struct {
	out string
	err error
}

func (f *fakeRunner) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	f.calls = append(f.calls, append([]string{name}, args...))
	if len(f.replies) == 0 {
		return nil, nil
	}
	r := f.replies[0]
	f.replies = f.replies[1:]
	return []byte(r.out), r.err
}

func (f *fakeRunner) want(t *testing.T, want ...[]string) {
	t.Helper()
	if !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("commands:\n got %q\nwant %q", f.calls, want)
	}
}

func TestToolsPath(t *testing.T) {
	dir := filepath.Join("C:", "app")
	path := Tools{Dir: dir}
	if got := path.Path(FFmpeg); got != "ffmpeg" {
		t.Errorf("PATH ffmpeg = %q", got)
	}
	if got, want := path.Path(ExtractCSV), filepath.Join(dir, "CSVdist", "dist", "extractCSV", "extractCSV"); got != want {
		t.Errorf("extractCSV = %q, want %q", got, want)
	}
	bundled := Tools{Dir: dir, UseBundled: true}
	cases := map[string]string{
		FFmpeg:     filepath.Join(dir, "ffmpeg", "ffmpeg.exe"),
		FFprobe:    filepath.Join(dir, "ffmpeg", "ffprobe.exe"),
		Vips:       filepath.Join(dir, "libvips", "vips.exe"),
		VipsHeader: filepath.Join(dir, "libvips", "vipsheader.exe"),
		"other":    "other",
	}
	for name, want := range cases {
		if got := bundled.Path(name); got != want {
			t.Errorf("bundled %s = %q, want %q", name, got, want)
		}
	}
}

func TestVideoArgs(t *testing.T) {
	ctx := context.Background()
	run := &fakeRunner{replies: []reply{{out: "12.345\n"}}}
	v := FFmpegVideo{FFmpeg: "ffmpeg", FFprobe: "ffprobe", Run: run}

	d, err := v.Duration(ctx, "in.mp4")
	if err != nil || d != 12.345 {
		t.Fatalf("Duration = %v, %v", d, err)
	}
	if err := v.ExtractFrame(ctx, "in.mp4", 1.23456, "f.png", false); err != nil {
		t.Fatal(err)
	}
	if err := v.ExtractFrame(ctx, "in.mp4", 2, "g.png", true); err != nil {
		t.Fatal(err)
	}
	run.want(t,
		[]string{"ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "default=noprint_wrappers=1:nokey=1", "in.mp4"},
		[]string{"ffmpeg", "-ss", "1.235", "-i", "in.mp4", "-frames:v", "1", "f.png"},
		[]string{"ffmpeg", "-ss", "2.000", "-i", "in.mp4", "-frames:v", "1", "-vf", "pad=iw+20:ih+20:10:10:black", "g.png"},
	)
}

func TestFrameCount(t *testing.T) {
	ctx := context.Background()
	probe := []string{"ffprobe", "-v", "quiet", "-select_streams", "v:0", "-show_entries", "stream=nb_frames", "-of", "json", "in.mp4"}
	count := []string{"ffprobe", "-v", "quiet", "-count_frames", "-select_streams", "v:0", "-show_entries", "stream=nb_read_frames", "-of", "json", "in.mp4"}

	run := &fakeRunner{replies: []reply{{out: `{"streams":[{"nb_frames":"250"}]}`}}}
	n, err := FFmpegVideo{FFprobe: "ffprobe", Run: run}.FrameCount(ctx, "in.mp4")
	if err != nil || n != 250 {
		t.Fatalf("FrameCount = %d, %v", n, err)
	}
	run.want(t, probe)

	for _, first := range []string{`{"streams":[{}]}`, `{"streams":[{"nb_frames":"0"}]}`, `{"streams":[]}`} {
		run = &fakeRunner{replies: []reply{{out: first}, {out: `{"streams":[{"nb_read_frames":"99"}]}`}}}
		n, err = FFmpegVideo{FFprobe: "ffprobe", Run: run}.FrameCount(ctx, "in.mp4")
		if err != nil || n != 99 {
			t.Fatalf("fallback after %s = %d, %v", first, n, err)
		}
		run.want(t, probe, count)
	}

	run = &fakeRunner{replies: []reply{{out: `{}`}, {out: `{"streams":[]}`}}}
	if _, err = (FFmpegVideo{FFprobe: "ffprobe", Run: run}).FrameCount(ctx, "in.mp4"); err == nil || err.Error() != "frame count not found in ffprobe output" {
		t.Fatalf("err = %v", err)
	}
}

func TestImageArgs(t *testing.T) {
	ctx := context.Background()
	run := &fakeRunner{replies: []reply{{out: "1920\n"}, {out: "1080\n"}}}
	img := VipsImage{Vips: "vips", VipsHeader: "vipsheader", Run: run}

	w, h, err := img.Size(ctx, "a.png")
	if err != nil || w != 1920 || h != 1080 {
		t.Fatalf("Size = %d, %d, %v", w, h, err)
	}
	steps := []error{
		img.Black(ctx, "b.png", 640, 20),
		img.Crop(ctx, "a.png", "c.png", 0, 1060, 1920, 20),
		img.Join(ctx, "b.png", "c.png", "d.png", Vertical),
		img.Join(ctx, "c.png", "b.png", "e.png", Horizontal),
		img.ArrayJoin(ctx, []string{"f/1.png", "f/2.png", "f/3.png"}, "out.png", 3),
		img.DzSave(ctx, "out.png", "dzi/name"),
	}
	for i, err := range steps {
		if err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
	}
	run.want(t,
		[]string{"vipsheader", "-f", "width", "a.png"},
		[]string{"vipsheader", "-f", "height", "a.png"},
		[]string{"vips", "black", "b.png", "640", "20"},
		[]string{"vips", "crop", "a.png", "c.png", "0", "1060", "1920", "20"},
		[]string{"vips", "join", "b.png", "c.png", "d.png", "vertical"},
		[]string{"vips", "join", "c.png", "b.png", "e.png", "horizontal"},
		[]string{"vips", "arrayjoin", "f/1.png f/2.png f/3.png", "out.png", "--across", "3"},
		[]string{"vips", "dzsave", "out.png", "dzi/name"},
	)
}

func TestExtractCSVArgs(t *testing.T) {
	run := &fakeRunner{}
	if err := (ExtractCSVTool{Path: "x/extractCSV", Run: run}).ExtractFolder(context.Background(), "videos"); err != nil {
		t.Fatal(err)
	}
	run.want(t, []string{"x/extractCSV", "-af", "videos"})
}

func TestErrorsKeepLegacyMessages(t *testing.T) {
	ctx := context.Background()
	failed := &ExecError{Command: "vipsheader", Stderr: "unable to open", Err: errors.New("exit status 1")}
	run := &fakeRunner{replies: []reply{{err: failed}}}
	_, _, err := VipsImage{VipsHeader: "vipsheader", Run: run}.Size(ctx, "a.png")
	if err == nil || err.Error() != "failed to get image width for a.png: exit status 1" {
		t.Fatalf("err = %v", err)
	}
	if Stderr(err) != "unable to open" {
		t.Fatalf("Stderr = %q", Stderr(err))
	}

	run = &fakeRunner{replies: []reply{{out: "N/A\n"}}}
	if _, err := (FFmpegVideo{FFprobe: "ffprobe", Run: run}).Duration(ctx, "in.mp4"); err == nil || !strings.HasPrefix(err.Error(), "invalid duration output:") {
		t.Fatalf("err = %v", err)
	}
}

func TestCheck(t *testing.T) {
	run := &fakeRunner{replies: []reply{
		{out: "ffmpeg version 6"},
		{err: &ExecError{Stderr: "boom", Err: errors.New("exit status 1")}},
	}}
	results := New(Tools{Dir: "d"}, run).Check(context.Background())
	if got := results[FFmpeg]; got != "✅ Available:\nffmpeg version 6" {
		t.Errorf("ffmpeg = %q", got)
	}
	if got := results[FFprobe]; got != "❌ Failed: exit status 1\nboom" {
		t.Errorf("ffprobe = %q", got)
	}
	if len(results) != 5 {
		t.Errorf("results = %v", results)
	}
	if got := run.calls[2]; !reflect.DeepEqual(got, []string{"vips", "--version"}) {
		t.Errorf("vips check = %q", got)
	}
	if got := run.calls[4]; !reflect.DeepEqual(got, []string{filepath.Join("d", "CSVdist", "dist", "extractCSV", "extractCSV"), "--version"}) {
		t.Errorf("extractCSV check = %q", got)
	}

	run = &fakeRunner{}
	New(Tools{Dir: "d", UseBundled: true}, run).Check(context.Background())
	if got := run.calls[2]; !reflect.DeepEqual(got, []string{filepath.Join("d", "libvips", "vips.exe"), "--version"}) {
		t.Errorf("bundled vips check = %q", got)
	}
}

func TestExecRunner(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	ctx := context.Background()
	out, err := ExecRunner{}.Run(ctx, sh, "-c", "echo out; echo err >&2")
	if err != nil || string(out) != "out\n" {
		t.Fatalf("Run = %q, %v", out, err)
	}
	_, err = ExecRunner{}.Run(ctx, sh, "-c", "echo bad >&2; exit 3")
	if err == nil || err.Error() != "exit status 3" || Stderr(err) != "bad" {
		t.Fatalf("err = %v, stderr %q", err, Stderr(err))
	}
}

// TestFFmpegSmoke runs the real ffmpeg when it is installed.
func TestFFmpegSmoke(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not on PATH")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe not on PATH")
	}
	dir := t.TempDir()
	video := filepath.Join(dir, "in.mp4")
	if out, err := exec.Command("ffmpeg", "-v", "error", "-f", "lavfi", "-i", "testsrc=size=64x48:rate=10:duration=2", "-pix_fmt", "yuv420p", video).CombinedOutput(); err != nil {
		t.Skipf("cannot make test video: %v %s", err, out)
	}
	ctx := context.Background()
	v := New(Tools{Dir: dir}, ExecRunner{}).Video
	d, err := v.Duration(ctx, video)
	if err != nil || d < 1.9 || d > 2.1 {
		t.Fatalf("Duration = %v, %v", d, err)
	}
	n, err := v.FrameCount(ctx, video)
	if err != nil || n != 20 {
		t.Fatalf("FrameCount = %d, %v", n, err)
	}
	frame := filepath.Join(dir, "f.png")
	if err := v.ExtractFrame(ctx, video, 1, frame, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(frame); err != nil {
		t.Fatal(err)
	}
}
