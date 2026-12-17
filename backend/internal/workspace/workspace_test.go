package workspace

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestValidateName(t *testing.T) {
	for _, ok := range []string{"campaign 1", "m0", "Bridge_Pylon-2026", "a.b"} {
		if err := ValidateName(ok); err != nil {
			t.Errorf("ValidateName(%q) = %v", ok, err)
		}
	}
	for _, bad := range []string{"", "  ", ".", "..", "../x", `..\x`, "a/b", `a\b`, "a\x00"} {
		if err := ValidateName(bad); !errors.Is(err, ErrInvalidName) {
			t.Errorf("ValidateName(%q) = %v, want ErrInvalidName", bad, err)
		}
	}
}

func TestPaths(t *testing.T) {
	w := New("root")
	cases := map[string]string{
		w.DziInfoPath("c", "d"):  filepath.Join("root", "c", "d", "d.json"),
		w.DziImagePath("c", "d"): filepath.Join("root", "c", "d", "d.dzi"),
		w.DziTilesDir("c", "d"):  filepath.Join("root", "c", "d", "d_files"),
		w.DziBasePath("c", "d"):  filepath.Join("root", "c", "d", "d"),
		w.VideosDir("c", "d"):    filepath.Join("root", "c", "d", "uploaded_videos"),
		w.CSVsDir("c", "d"):      filepath.Join("root", "c", "d", "uploaded_csvs"),
		w.ZipDir():               filepath.Join("root", "zipper"),
		w.DziOutputDir():         filepath.Join("root", "dzi_output"),
		DziImageField("m0"):      "/" + filepath.Join("m0", "m0") + ".dzi",
	}
	for got, want := range cases {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
