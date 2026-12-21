package app

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// The Next button is drawn in the panel's own LEDs: a small "▶" at the right edge, half way down, lit
// while more than one screen is in the rotation. Over it lies a canvas image slot that takes a tap
// (look2) holding a clear picture, so nothing of the device's theme shows: a tap there sends touch with
// navNext. The device grows what takes the finger to its button size around the slot. A swipe left or
// right steps through the screens as well.

const (
	navNext  = "next"       // the slot's id, which a tap on it sends
	navImage = "next_clear" // the clear picture the slot holds
)

// nextArrow is the "▶", 3 LEDs wide and 5 tall, by rows.
var nextArrow = [5]string{
	"#..",
	"##.",
	"###",
	"##.",
	"#..",
}

var nextColor = color.RGBA{200, 200, 200, 255}

// nextAt is where the arrow's top left LED is on a matrix: one LED in from the right edge, centered
// down it. The slot covers the arrow with a dark LED all round (nextCell).
func nextAt(w, h int) image.Point { return image.Pt(w-4, h/2-2) }

// nextCell is the LEDs the slot covers, the arrow and a ring of one round it, clipped to the matrix.
func nextCell(w, h int) image.Rectangle {
	p := nextAt(w, h)
	return image.Rect(p.X-1, p.Y-1, p.X+4, p.Y+6).Intersect(image.Rect(0, 0, w, h))
}

// drawNext puts the arrow on the matrix, with the LEDs round it dark so it reads over what is behind.
func drawNext(m *image.RGBA) {
	w, h := m.Bounds().Dx(), m.Bounds().Dy()
	cell := nextCell(w, h)
	for y := cell.Min.Y; y < cell.Max.Y; y++ {
		for x := cell.Min.X; x < cell.Max.X; x++ {
			m.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
		}
	}
	p := nextAt(w, h)
	for dy, row := range nextArrow {
		for dx, c := range row {
			if c == '#' {
				m.SetRGBA(p.X+dx, p.Y+dy, nextColor)
			}
		}
	}
}

// nextBox is the slot's box, as fractions of a sw x sh screen: the arrow's cell on an mw x mh matrix,
// placed as render.Panel places the matrix (the largest whole LED pitch that fits, centered). On both
// Shows the panel fills the screen: 64x32 LEDs at 15 pixels on 960x480, 64x40 at 20 on 1280x800.
func nextBox(mw, mh, sw, sh int) [4]float64 {
	p := min(sw/max(mw, 1), sh/max(mh, 1))
	ox, oy := (sw-p*mw)/2, (sh-p*mh)/2
	c := nextCell(mw, mh)
	fw, fh := float64(sw), float64(sh)
	return [4]float64{
		float64(ox+c.Min.X*p) / fw, float64(oy+c.Min.Y*p) / fh,
		float64(c.Dx()*p) / fw, float64(c.Dy()*p) / fh,
	}
}

// clearPNG is a 1x1 picture with nothing in it, for the slot to hold.
func clearPNG() []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewNRGBA(image.Rect(0, 0, 1, 1)))
	return b.Bytes()
}
