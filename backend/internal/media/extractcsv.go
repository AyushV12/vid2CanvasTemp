package media

import "context"

// CSVExtractor pulls telemetry CSVs out of videos.
type CSVExtractor interface {
	// ExtractFolder writes <name>.csv beside every video in dir.
	ExtractFolder(ctx context.Context, dir string) error
}

// ExtractCSVTool implements CSVExtractor with the bundled extractCSV tool.
type ExtractCSVTool struct {
	Path string
	Run  Runner
}

func (e ExtractCSVTool) ExtractFolder(ctx context.Context, dir string) error {
	_, err := e.Run.Run(ctx, e.Path, "-af", dir)
	return err
}
