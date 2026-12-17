package media

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// Axis is the direction vips join stacks two images.
type Axis string

const (
	Vertical   Axis = "vertical"
	Horizontal Axis = "horizontal"
)

// Image edits images and builds Deep Zoom pyramids.
type Image interface {
	Size(ctx context.Context, path string) (width, height int, err error)
	// Black writes a black image of the given size.
	Black(ctx context.Context, out string, width, height int) error
	Crop(ctx context.Context, in, out string, left, top, width, height int) error
	// Join puts b after a: below it for Vertical, right of it for Horizontal.
	Join(ctx context.Context, a, b, out string, axis Axis) error
	// ArrayJoin lays inputs out in a grid across images wide.
	ArrayJoin(ctx context.Context, inputs []string, out string, across int) error
	// DzSave writes base+".dzi" and base+"_files".
	DzSave(ctx context.Context, in, base string) error
}

// VipsImage implements Image with the vips and vipsheader commands.
type VipsImage struct {
	Vips       string
	VipsHeader string
	Run        Runner
}

func (v VipsImage) Size(ctx context.Context, path string) (int, int, error) {
	widthOut, err := v.Run.Run(ctx, v.VipsHeader, "-f", "width", path)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get image width for %s: %w", path, err)
	}
	heightOut, err := v.Run.Run(ctx, v.VipsHeader, "-f", "height", path)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get image height for %s: %w", path, err)
	}
	width, err := strconv.Atoi(strings.TrimSpace(string(widthOut)))
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse image width: %w", err)
	}
	height, err := strconv.Atoi(strings.TrimSpace(string(heightOut)))
	if err != nil {
		return 0, 0, fmt.Errorf("failed to parse image height: %w", err)
	}
	return width, height, nil
}

func (v VipsImage) Black(ctx context.Context, out string, width, height int) error {
	_, err := v.Run.Run(ctx, v.Vips, "black", out, strconv.Itoa(width), strconv.Itoa(height))
	return err
}

func (v VipsImage) Crop(ctx context.Context, in, out string, left, top, width, height int) error {
	_, err := v.Run.Run(ctx, v.Vips, "crop", in, out,
		strconv.Itoa(left), strconv.Itoa(top), strconv.Itoa(width), strconv.Itoa(height))
	return err
}

func (v VipsImage) Join(ctx context.Context, a, b, out string, axis Axis) error {
	_, err := v.Run.Run(ctx, v.Vips, "join", a, b, out, string(axis))
	return err
}

// ArrayJoin passes the inputs as one space-separated argument, which is how
// vips takes an image array. A path containing a space would be split, as it
// was in the legacy code.
func (v VipsImage) ArrayJoin(ctx context.Context, inputs []string, out string, across int) error {
	_, err := v.Run.Run(ctx, v.Vips, "arrayjoin", strings.Join(inputs, " "), out, "--across", strconv.Itoa(across))
	return err
}

func (v VipsImage) DzSave(ctx context.Context, in, base string) error {
	_, err := v.Run.Run(ctx, v.Vips, "dzsave", in, base)
	return err
}
