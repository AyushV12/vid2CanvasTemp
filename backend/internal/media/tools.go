// Package media wraps the external tools the DZI pipeline runs: ffmpeg and
// ffprobe for video, vips and vipsheader for images, and extractCSV for
// telemetry. Each adapter builds exactly the argument lists the legacy
// controllers used, so output files stay byte-for-byte the same.
package media

import (
	"os"
	"path/filepath"
)

// Tool names.
const (
	FFmpeg     = "ffmpeg"
	FFprobe    = "ffprobe"
	Vips       = "vips"
	VipsHeader = "vipsheader"
	ExtractCSV = "extractCSV"
)

// bundled is where the Windows installer puts each tool, relative to Dir.
var bundled = map[string][]string{
	FFmpeg:     {"ffmpeg", "ffmpeg.exe"},
	FFprobe:    {"ffmpeg", "ffprobe.exe"},
	Vips:       {"libvips", "vips.exe"},
	VipsHeader: {"libvips", "vipsheader.exe"},
	ExtractCSV: {"CSVdist", "dist", "extractCSV", "extractCSV"},
}

// Tools resolves a tool name to the command to run.
type Tools struct {
	// Dir holds the bundled ffmpeg/, libvips/ and CSVdist/ folders.
	Dir string
	// UseBundled runs ffmpeg, ffprobe, vips and vipsheader from Dir instead
	// of PATH. The legacy server had this off (INSTALLER_MODE = false).
	UseBundled bool
}

// Path returns the command for name. extractCSV is never on PATH, so it
// always comes from Dir.
func (t Tools) Path(name string) string {
	if name == ExtractCSV || t.UseBundled {
		return t.BundledPath(name)
	}
	return name
}

// BundledPath returns where the installer puts name, or name itself for a
// tool it does not bundle.
func (t Tools) BundledPath(name string) string {
	parts, ok := bundled[name]
	if !ok {
		return name
	}
	return filepath.Join(append([]string{t.Dir}, parts...)...)
}

// ExeDir returns the running executable's folder, which is where the legacy
// server looked for bundled tools.
func ExeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}
