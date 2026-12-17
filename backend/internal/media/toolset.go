package media

import (
	"context"
	"fmt"
)

// Toolset bundles the adapters the DZI pipeline needs.
type Toolset struct {
	Video Video
	Image Image
	CSV   CSVExtractor
	tools Tools
	run   Runner
}

// New builds the exec-backed adapters for tools.
func New(tools Tools, run Runner) Toolset {
	return Toolset{
		Video: FFmpegVideo{FFmpeg: tools.Path(FFmpeg), FFprobe: tools.Path(FFprobe), Run: run},
		Image: VipsImage{Vips: tools.Path(Vips), VipsHeader: tools.Path(VipsHeader), Run: run},
		CSV:   ExtractCSVTool{Path: tools.Path(ExtractCSV), Run: run},
		tools: tools,
		run:   run,
	}
}

// Check runs each tool's version command and reports the result in the
// legacy /check-tools format. It checks the copies the server runs: the
// bundled ones with UseBundled, otherwise PATH (extractCSV is always
// bundled). The legacy handler always checked the bundled copies.
func (t Toolset) Check(ctx context.Context) map[string]string {
	results := make(map[string]string)
	for _, name := range []string{FFmpeg, FFprobe, Vips, VipsHeader, ExtractCSV} {
		arg := "--version"
		if name == FFmpeg || name == FFprobe {
			arg = "-version"
		}
		out, err := t.run.Run(ctx, t.tools.Path(name), arg)
		output := string(out) + Stderr(err)
		if err != nil {
			results[name] = fmt.Sprintf("❌ Failed: %v\n%s", err, output)
		} else {
			results[name] = fmt.Sprintf("✅ Available:\n%s", output)
		}
	}
	return results
}

// CheckExtractCSV runs extractCSV on one video and reports the result in the
// legacy /check-extractCSV format.
func (t Toolset) CheckExtractCSV(ctx context.Context, video string) string {
	out, err := t.run.Run(ctx, t.tools.BundledPath(ExtractCSV), "-av", video)
	output := string(out) + Stderr(err)
	if err != nil {
		return fmt.Sprintf("❌ Failed: %v\n%s", err, output)
	}
	return fmt.Sprintf("✅ Available:\n%s", output)
}
