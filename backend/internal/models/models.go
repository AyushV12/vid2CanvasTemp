// Package models holds the domain types. JSON tags match the legacy server
// byte for byte: DziInfo is stored on disk as <dzi>.json and returned to the
// frontend unchanged.
package models

import (
	"io"
	"math"
)

type SingleFrameInfo struct {
	FrameHeight float64 `json:"frame_height"`
	FrameWidth  float64 `json:"frame_width"`
}

type DziInfo struct {
	DziImage             string            `json:"dzi_image"`
	FolderName           string            `json:"folder_name"`
	DziMetaData          int               `json:"dzi_meta_data"`
	Direction            int               `json:"direction"`
	IsReverse            bool              `json:"is_reverse"`
	PixelByUnitRatio     float64           `json:"pixel_by_unit_ratio"`
	Height               float64           `json:"height"`
	Width                float64           `json:"width"`
	RowVal               float64           `json:"row_val"`
	ColVal               float64           `json:"col_val"`
	CsvNames             []string          `json:"csv_names"`
	FullStructureLengths []float64         `json:"full_structure_lengths"`
	FrameLengths         []float64         `json:"frame_lengths"`
	OffsetValues         []float64         `json:"offset_values"`
	SingleFrameInfo      []SingleFrameInfo `json:"single_frame_info"`
}

// Dzi is one DZI as listed inside a campaign.
type Dzi struct {
	Name    string  `json:"name"`
	DziInfo DziInfo `json:"dzi_info"`
}

// Campaign is a folder of DZIs. DZIs stays nil (JSON null) for an empty
// campaign, as the legacy listing returns.
type Campaign struct {
	Name string `json:"name"`
	DZIs []*Dzi `json:"dzis"`
}

// Upload is one uploaded file, independent of how it arrived. Index is the
// number in its form field name (video0, csv1, …).
type Upload struct {
	Index    int
	Filename string
	Open     func() (io.ReadCloser, error)
}

// Round1 rounds to one decimal place, as row and column values are stored.
func Round1(f float64) float64 {
	return math.Round(f*10) / 10
}
