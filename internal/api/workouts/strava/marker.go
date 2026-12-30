package strava

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
)

const (
	startRadius = 11.0
	endRadius   = 13.0
	// radius of the start when it is a ring around the end
	startRingRadius = 19.0
	markerBorder    = 3.0
	checkerSize     = 5
)

var (
	// same green that is used on mattglei.ch
	startColor   = color.RGBA{R: 0, G: 217, B: 107, A: 255}
	checkerColor = color.RGBA{R: 24, G: 24, B: 27, A: 255}
	shadowColor  = color.RGBA{A: 90}
)

// drawMarkers draws a green dot at the start of the route and a checkered dot at the end. If they
// would overlap the start is drawn as a ring around the end so that both can be seen.
func drawMarkers(data []byte, c camera, points [][]float64) ([]byte, error) {
	base, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decoding map: %w", err)
	}
	img := image.NewRGBA(base.Bounds())
	draw.Draw(img, img.Bounds(), base, base.Bounds().Min, draw.Src)

	var (
		start = circle{radius: startRadius, blur: 1}
		end   = circle{radius: endRadius, blur: 1}
	)
	start.x, start.y = c.pixel(points[0])
	end.x, end.y = c.pixel(points[len(points)-1])
	if math.Hypot(end.x-start.x, end.y-start.y) < startRadius+endRadius {
		start = circle{x: end.x, y: end.y, radius: startRingRadius, blur: 1}
	}
	drawMarker(img, start, image.NewUniform(startColor))
	drawMarker(img, end, checkerboard{x: end.x, y: end.y})

	var (
		out     bytes.Buffer
		encoder = png.Encoder{CompressionLevel: png.BestCompression}
	)
	err = encoder.Encode(&out, restorePalette(img, base))
	if err != nil {
		return nil, fmt.Errorf("encoding map: %w", err)
	}
	return out.Bytes(), nil
}

func drawMarker(img draw.Image, marker circle, fill image.Image) {
	shadow := circle{x: marker.x, y: marker.y + 2, radius: marker.radius + 1, blur: 8}
	shadow.draw(img, image.NewUniform(shadowColor))
	marker.draw(img, image.White)
	marker.radius -= markerBorder
	marker.draw(img, fill)
}

// restorePalette converts an image back to the palette of the map it was drawn on, with the colors
// of the markers added. Without this the image would be more than twice the size.
func restorePalette(img *image.RGBA, base image.Image) image.Image {
	original, ok := base.(*image.Paletted)
	if !ok {
		return img
	}

	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			pixel := img.RGBAAt(x, y)
			if similar(pixel, original.At(x, y), 0) {
				continue
			}
			if len(original.Palette) < 256 && !similar(pixel, original.Palette.Convert(pixel), 6) {
				original.Palette = append(original.Palette, pixel)
			}
			original.Set(x, y, pixel)
		}
	}
	return original
}

func similar(a color.Color, b color.Color, tolerance int) bool {
	var (
		first  = color.RGBAModel.Convert(a).(color.RGBA)
		second = color.RGBAModel.Convert(b).(color.RGBA)
	)
	return max(
		int(first.R)-int(second.R), int(second.R)-int(first.R),
		int(first.G)-int(second.G), int(second.G)-int(first.G),
		int(first.B)-int(second.B), int(second.B)-int(first.B),
	) <= tolerance
}

// circle is a mask for drawing circles. A higher blur makes the edge softer.
type circle struct {
	x, y, radius, blur float64
}

func (c circle) draw(img draw.Image, fill image.Image) {
	bounds := c.Bounds()
	draw.DrawMask(img, bounds, fill, bounds.Min, c, bounds.Min, draw.Over)
}

func (c circle) ColorModel() color.Model {
	return color.AlphaModel
}

func (c circle) Bounds() image.Rectangle {
	size := c.radius + c.blur
	return image.Rect(
		int(math.Floor(c.x-size)), int(math.Floor(c.y-size)),
		int(math.Ceil(c.x+size)), int(math.Ceil(c.y+size)),
	)
}

func (c circle) At(x int, y int) color.Color {
	distance := math.Hypot(float64(x)+0.5-c.x, float64(y)+0.5-c.y)
	coverage := min(max((c.radius-distance)/c.blur+0.5, 0), 1)
	return color.Alpha{A: uint8(coverage * 255)}
}

// checkerboard is an infinite checkered pattern where x and y are the corner of a square.
type checkerboard struct {
	x, y float64
}

func (c checkerboard) ColorModel() color.Model {
	return color.RGBAModel
}

func (c checkerboard) Bounds() image.Rectangle {
	return image.White.Bounds()
}

func (c checkerboard) At(x int, y int) color.Color {
	var (
		column = math.Floor((float64(x) - math.Round(c.x)) / checkerSize)
		row    = math.Floor((float64(y) - math.Round(c.y)) / checkerSize)
	)
	if int(column+row)%2 == 0 {
		return checkerColor
	}
	return color.White
}
