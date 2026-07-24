package tray

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const iconSize = 44

var (
	colorCopper = color.RGBA{0xd6, 0x8a, 0x45, 0xff}
	colorTeal   = color.RGBA{0x52, 0xc2, 0xb2, 0xff}
	colorWarn   = color.RGBA{0xe2, 0x60, 0x4a, 0xff}
	colorDim    = color.RGBA{0x7d, 0x82, 0x8b, 0xff}
	colorText   = color.RGBA{0xff, 0xff, 0xff, 0xff}
)

// renderStatusIcon draws the current wattage, as a rounded number, onto a
// small filled circle colored by charge state, and returns it PNG-encoded.
// GNOME's tray extensions don't render a text label next to the icon, so
// this is the only reliable way to show the number in the panel itself.
func renderStatusIcon(watts float64, status string) []byte {
	bg := colorDim
	switch status {
	case "Charging":
		bg = colorCopper
	case "Discharging":
		bg = colorTeal
	}

	img := image.NewRGBA(image.Rect(0, 0, iconSize, iconSize))
	drawFilledCircle(img, iconSize/2, iconSize/2, iconSize/2, bg)

	label := fmt.Sprintf("%d", int(math.Round(watts)))
	if len(label) > 3 {
		label = "999"
	}
	drawCenteredLabel(img, label, colorText)

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func drawFilledCircle(img *image.RGBA, cx, cy, r int, c color.Color) {
	rr := r * r
	for y := -r; y <= r; y++ {
		for x := -r; x <= r; x++ {
			if x*x+y*y <= rr {
				img.Set(cx+x, cy+y, c)
			}
		}
	}
}

func drawCenteredLabel(img *image.RGBA, label string, c color.Color) {
	face := basicfont.Face7x13
	width := font.MeasureString(face, label).Round()
	height := 13

	x := (iconSize - width) / 2
	y := (iconSize+height)/2 - face.Descent

	d := &font.Drawer{
		Dst:  img,
		Src:  &image.Uniform{C: c},
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(label)
}
