package strava

import "math"

const (
	mapWidth  = 462
	mapHeight = 252
	// maps are requested at twice the size so that they are sharp on high density displays
	mapScale = 2

	mapPadding = 14
	// the site covers the bottom of the map with the location of the workout
	mapBottomPadding = 34

	mapboxTileSize = 512
	maxZoom        = 17
)

// camera is the center and zoom of a map. Mapbox can fit a map to the route by itself, but then
// there is no way of knowing where the start and end of the route are in the image.
type camera struct {
	x, y, zoom float64
}

func fitCamera(points [][]float64) camera {
	var (
		minX, minY = math.Inf(1), math.Inf(1)
		maxX, maxY = math.Inf(-1), math.Inf(-1)
	)
	for _, point := range points {
		x, y := project(point)
		minX, maxX = min(minX, x), max(maxX, x)
		minY, maxY = min(minY, y), max(maxY, y)
	}

	size := min(
		(mapWidth-mapPadding*2)/(maxX-minX),
		(mapHeight-mapPadding-mapBottomPadding)/(maxY-minY),
	)
	c := camera{
		x: (minX + maxX) / 2,
		y: (minY + maxY) / 2,
		// mapbox rounds the zoom to two decimal places
		zoom: min(math.Floor(math.Log2(size/mapboxTileSize)*100)/100, maxZoom),
	}
	c.y += (mapBottomPadding - mapPadding) / 2 / c.worldSize()
	return c
}

// worldSize is the width of the entire world in pixels at the camera's zoom.
func (c camera) worldSize() float64 {
	return mapboxTileSize * math.Exp2(c.zoom)
}

func (c camera) center() (lon float64, lat float64) {
	return (c.x - 0.5) * 360, math.Atan(math.Sinh(math.Pi*(1-2*c.y))) * 180 / math.Pi
}

// pixel is where a point in the route is in the map image.
func (c camera) pixel(point []float64) (float64, float64) {
	x, y := project(point)
	return ((x-c.x)*c.worldSize() + mapWidth/2) * mapScale,
		((y-c.y)*c.worldSize() + mapHeight/2) * mapScale
}

// project converts a latitude and longitude to web mercator, where the world goes from 0 to 1.
func project(point []float64) (float64, float64) {
	return point[1]/360 + 0.5, 0.5 - math.Asinh(math.Tan(point[0]*math.Pi/180))/(2*math.Pi)
}
