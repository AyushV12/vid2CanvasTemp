// Package timing turns distance measurements into frame timestamps. It has
// no I/O apart from reading a CSV, so every rule here is unit-tested.
//
// The functions are moved from controllers/dzi.go unchanged in behaviour;
// the legacy code now calls them.
package timing

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"
	"strconv"
)

// TimeDistance is one measurement: how far along the structure the camera
// was at a moment in the video, in seconds and structure units.
type TimeDistance struct {
	Time     float64
	Distance float64
}

// ErrEmptyCSV is returned for a CSV with no rows at all. The legacy code
// panicked on it.
var ErrEmptyCSV = errors.New("csv has no rows")

// InterpolateTimesForDistances returns the video timestamps at which the
// camera passed each multiple of frameLength, starting at 0.
//
// It also returns how the last frame is cut when the video ends before the
// next full frame: a fraction of a frame (0 when not cut) and the time the
// cut happens at. A nil slice means the data is unusable: two points at the
// same time with different distances.
func InterpolateTimesForDistances(points []TimeDistance, frameLength, duration float64) ([]float64, float64, float64) {
	timestamps := []float64{}

	if len(points) == 0 {
		return timestamps, 0, 0
	}

	if len(points) == 1 {
		if points[0].Time > duration {
			return timestamps, 0, duration
		}
		return []float64{points[0].Time}, 0, 0
	}

	// Ideally the first measurement is at time 0. Otherwise the start
	// distance is extrapolated back from the speed between points 1 and 2.
	startDistance := 0.0
	if points[0].Time == 0 {
		startDistance = points[0].Distance
	} else if len(points) >= 3 {
		speed := (points[2].Distance - points[1].Distance) / (points[2].Time - points[1].Time)
		startDistance = points[1].Distance - (speed * points[1].Time)
	}
	// Points 1 and 2 at the same time give an infinite speed. The legacy
	// loop below then never ended (d stayed -Inf) and the request hung.
	if math.IsInf(startDistance, 0) || math.IsNaN(startDistance) {
		slog.Warn("cannot extrapolate start distance, erroneous data")
		return nil, 0, 0
	}

	timestamps = append(timestamps, 0.0)
	last := points[len(points)-1]

	index := 1
	d := startDistance + frameLength
	for ; d < last.Distance; d += frameLength {
		for index <= len(points)-1 && points[index].Distance < d {
			index++
		}
		if index == len(points) {
			break
		}

		interpolatedTime := points[index].Time
		if points[index].Distance > d {
			p1, p2 := points[index-1], points[index]

			if p2.Distance == p1.Distance {
				slog.Debug("duplicate distance in timing data", "index", index-1, "distance", p1.Distance)
				timestamps = append(timestamps, p1.Time)
				continue
			}

			speed := (p2.Distance - p1.Distance) / (p2.Time - p1.Time)
			if speed == 0 {
				slog.Warn("same distance for continuous points, erroneous data")
				return nil, 0, 0
			}
			interpolatedTime = p1.Time + ((d - p1.Distance) / speed)
		}

		if interpolatedTime > duration {
			lastTimestamp := timestamps[len(timestamps)-1]
			return timestamps, (duration - lastTimestamp) / (interpolatedTime - lastTimestamp), duration
		}
		timestamps = append(timestamps, interpolatedTime)
	}

	// The last frame boundary lands exactly on the last measurement.
	if d == last.Distance {
		if last.Time > duration {
			lastTimestamp := timestamps[len(timestamps)-1]
			return timestamps, (duration - lastTimestamp) / (last.Time - lastTimestamp), duration
		}
		return append(timestamps, last.Time), 0, 0
	}

	// The measurements end part way through a frame: extrapolate where the
	// frame would end and return the fraction that was covered.
	speed := (last.Distance - (d - frameLength)) / (last.Time - timestamps[len(timestamps)-1])
	if speed == 0 {
		slog.Warn("same distance for continuous points, erroneous data")
		return nil, 0, 0
	}
	interpolatedTime := last.Time + ((d - last.Distance) / speed)

	startTime := last.Time
	if duration < startTime {
		startTime = duration
	}
	lastTimestamp := timestamps[len(timestamps)-1]
	return timestamps, (startTime - lastTimestamp) / (interpolatedTime - lastTimestamp), startTime
}

// FullStructureLengthPoints spreads a known structure length evenly over the
// video: one point per frameLength, times rounded to 0.01 s (mode 1).
func FullStructureLengthPoints(fullStructureLength, frameLength, duration float64) []TimeDistance {
	res := []TimeDistance{}
	for distance := 0.0; distance <= fullStructureLength; distance += frameLength {
		res = append(res, TimeDistance{
			Time:     math.Round((distance/fullStructureLength)*duration*100) / 100,
			Distance: distance,
		})
	}
	return res
}

// FrameSkippingPoints treats the frame number as the distance: one point
// every frameSkippingNumber frames, times rounded to 0.01 s (mode 2).
func FrameSkippingPoints(totalFrames int, frameSkippingNumber, duration float64) []TimeDistance {
	res := []TimeDistance{}
	for distance := 0.0; distance <= float64(totalFrames); distance += frameSkippingNumber {
		res = append(res, TimeDistance{
			Time:     math.Round((distance/float64(totalFrames))*duration*100) / 100,
			Distance: distance,
		})
	}
	return res
}

// ParseCSVFile reads a time,distance CSV with a header row.
func ParseCSVFile(path string) ([]TimeDistance, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV: %w", err)
	}
	defer f.Close()
	return ParseCSV(f)
}

// ParseCSV reads exactly two columns per row and skips the first row as a
// header. A file with only a header gives no points and no error.
func ParseCSV(r io.Reader) ([]TimeDistance, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = 2
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}
	if len(records) == 0 {
		return nil, ErrEmptyCSV
	}

	var points []TimeDistance
	for _, record := range records[1:] {
		timeVal, err := strconv.ParseFloat(record[0], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid time: %w", err)
		}
		distVal, err := strconv.ParseFloat(record[1], 64)
		if err != nil {
			return nil, fmt.Errorf("invalid distance: %w", err)
		}
		points = append(points, TimeDistance{Time: timeVal, Distance: distVal})
	}
	return points, nil
}
