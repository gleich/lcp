package strava

import (
	"fmt"
	"math"
	"net/url"
	"slices"

	"github.com/twpayne/go-polyline"
)

const (
	// mapbox rejects URLs over 8,192 characters. The route is in the URL twice (border and line), so
	// this is just under half of that to leave room for the rest of the request.
	maxPolylineLength = 3750
	turnRadiusRatio   = 0.03
	maxTurnSteps      = 6
)

// roundPolyline replaces each turn in the route with a small curve. Mapbox's path overlay has no
// line join option, so the rounding has to be part of the route itself. If the rounded polyline
// would be too long for mapbox the original is returned, with points dropped until it fits.
func roundPolyline(encoded string) (string, error) {
	points, _, err := polyline.DecodeCoords([]byte(encoded))
	if err != nil {
		return "", fmt.Errorf("decoding polyline: %w", err)
	}
	points = slices.CompactFunc(points, slices.Equal[[]float64])
	if len(points) < 3 {
		return encoded, nil
	}

	radius := routeSize(points) * turnRadiusRatio
	for steps := maxTurnSteps; steps > 1; steps-- {
		rounded := string(polyline.EncodeCoords(roundTurns(points, radius, steps)))
		if len(url.QueryEscape(rounded)) <= maxPolylineLength {
			return rounded, nil
		}
	}

	for len(url.QueryEscape(encoded)) > maxPolylineLength {
		var thinned [][]float64
		for i := 0; i < len(points); i += 2 {
			thinned = append(thinned, points[i])
		}
		points = thinned
		encoded = string(polyline.EncodeCoords(points))
	}
	return encoded, nil
}

func roundTurns(points [][]float64, radius float64, steps int) [][]float64 {
	rounded := [][]float64{points[0]}
	for i := 1; i < len(points)-1; i++ {
		var (
			turn  = points[i]
			start = moveToward(turn, points[i-1], radius)
			end   = moveToward(turn, points[i+1], radius)
		)
		for step := range steps + 1 {
			t := float64(step) / float64(steps)
			rounded = append(rounded, lerp(lerp(start, turn, t), lerp(turn, end, t), t))
		}
	}
	rounded = append(rounded, points[len(points)-1])
	return slices.CompactFunc(rounded, slices.Equal[[]float64])
}

// moveToward moves from one point toward another, stopping at the halfway point so that the curves
// of neighboring turns never overlap.
func moveToward(from []float64, to []float64, distance float64) []float64 {
	length := math.Hypot(to[0]-from[0], to[1]-from[1])
	return lerp(from, to, min(distance/length, 0.5))
}

func lerp(a []float64, b []float64, t float64) []float64 {
	return []float64{a[0]*(1-t) + b[0]*t, a[1]*(1-t) + b[1]*t}
}

func routeSize(points [][]float64) float64 {
	low, high := slices.Clone(points[0]), slices.Clone(points[0])
	for _, point := range points {
		for axis := range point {
			low[axis] = min(low[axis], point[axis])
			high[axis] = max(high[axis], point[axis])
		}
	}
	return max(high[0]-low[0], high[1]-low[1])
}
