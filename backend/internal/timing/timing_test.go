package timing

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type td = TimeDistance

// Expected values were produced by the legacy implementation in
// controllers/dzi.go before it was moved here.
func TestInterpolateTimesForDistances(t *testing.T) {
	cases := []struct {
		name      string
		points    []td
		frameLen  float64
		duration  float64
		want      []float64
		fraction  float64
		cutAtTime float64
	}{
		{"empty", nil, 1, 10, []float64{}, 0, 0},
		{"single point inside video", []td{{2, 5}}, 1, 10, []float64{2}, 0, 0},
		{"single point after video end", []td{{12, 5}}, 1, 10, []float64{}, 0, 10},
		{"even speed, ends on a frame boundary", []td{{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 4}}, 1, 10, []float64{0, 1, 2, 3, 4}, 0, 0},
		{"even speed, half-unit frames", []td{{0, 0}, {2, 1}, {4, 2}}, 0.5, 10, []float64{0, 1, 2, 3, 4}, 0, 0},
		{"uneven speed interpolates between points", []td{{0, 0}, {1, 0.5}, {2, 2}, {4, 3}}, 1, 10, []float64{0, 1.3333333333333333, 2, 4}, 0, 0},
		{"measurements end mid-frame", []td{{0, 0}, {1, 1}, {2, 2.5}}, 1, 10, []float64{0, 1, 1.6666666666666665}, 0.5, 2},
		{"video ends before the last frame", []td{{0, 0}, {2, 1}, {4, 2}, {6, 3}}, 1, 3, []float64{0, 2}, 0.5, 3},
		{"exact last boundary after video end", []td{{0, 0}, {1, 1}, {5, 2}}, 1, 3, []float64{0, 1}, 0.5, 3},
		{"first point not at time 0 extrapolates the start", []td{{1, 2}, {2, 3}, {3, 4}, {4, 5}}, 1, 10, []float64{0, 1, 2, 3, 4}, 0, 0},
		{"a repeated distance is passed over", []td{{0, 0}, {1, 1}, {2, 1}, {3, 3}}, 0.5, 10, []float64{0, 0.5, 1, 2.25, 2.5, 2.75, 3}, 0, 0},
		{"start distance offset", []td{{0, 10}, {1, 11}, {2, 12}}, 1, 10, []float64{0, 1, 2}, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, fraction, cutAt := InterpolateTimesForDistances(c.points, c.frameLen, c.duration)
			if !equal(got, c.want) || fraction != c.fraction || cutAt != c.cutAtTime {
				t.Fatalf("got %v %v %v, want %v %v %v", got, fraction, cutAt, c.want, c.fraction, c.cutAtTime)
			}
		})
	}
}

// Intentional change: the legacy loop never ended when points 1 and 2 share
// a time (infinite speed), hanging the request. Now it reports bad data.
func TestInterpolateRejectsInfiniteStartSpeed(t *testing.T) {
	got, _, _ := InterpolateTimesForDistances([]td{{1, 0}, {2, 1}, {2, 3}, {4, 5}}, 1, 10)
	if got != nil {
		t.Fatalf("got %v, want nil", got)
	}
}

func TestFullStructureLengthPoints(t *testing.T) {
	want := []td{{0, 0}, {2.1, 3}, {4.2, 6}, {6.3, 9}}
	if got := FullStructureLengthPoints(10, 3, 7); !equalPoints(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFrameSkippingPoints(t *testing.T) {
	want := []td{{0, 0}, {1.2, 30}, {2.4, 60}, {3.6, 90}}
	if got := FrameSkippingPoints(100, 30, 4); !equalPoints(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestParseCSV(t *testing.T) {
	got, err := ParseCSV(strings.NewReader("time,distance\n0,0\n1.5,2.25\n"))
	if err != nil || !equalPoints(got, []td{{0, 0}, {1.5, 2.25}}) {
		t.Fatalf("got %v, %v", got, err)
	}

	got, err = ParseCSV(strings.NewReader("time,distance\n"))
	if err != nil || got != nil {
		t.Fatalf("header only: got %v, %v", got, err)
	}

	// Intentional change: the legacy parser panicked on an empty file.
	if _, err := ParseCSV(strings.NewReader("")); !errors.Is(err, ErrEmptyCSV) {
		t.Fatalf("empty: got %v, want ErrEmptyCSV", err)
	}

	for name, input := range map[string]string{
		"three columns": "t,d\n0,0,0\n",
		"bad time":      "t,d\nx,0\n",
		"bad distance":  "t,d\n0,y\n",
	} {
		if _, err := ParseCSV(strings.NewReader(input)); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestParseCSVFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.csv")
	os.WriteFile(path, []byte("t,d\n2,4\n"), 0644)
	got, err := ParseCSVFile(path)
	if err != nil || !equalPoints(got, []td{{2, 4}}) {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := ParseCSVFile(filepath.Join(t.TempDir(), "missing.csv")); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}

func equal(a, b []float64) bool {
	if len(a) != len(b) || (a == nil) != (b == nil) {
		return false
	}
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1e-12 {
			return false
		}
	}
	return true
}

func equalPoints(a, b []td) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if math.Abs(a[i].Time-b[i].Time) > 1e-12 || a[i].Distance != b[i].Distance {
			return false
		}
	}
	return true
}
