package app

import (
	"context"
	"errors"
	"image"
	"image/color"
)

// The Next button is drawn in the panel's own LEDs: a small "▶" at the right edge, half way down, there
// while more than one screen is in the rotation. It is a small picture over the panel that takes a tap
// (look2): a tap there sends touch with navNext. The device grows what takes the finger to its button size
// around it. A swipe left or right steps through the screens as well.

const navNext = "next" // the slot's id, which a tap on it sends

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
// down it. Its picture covers the arrow with a dark LED all round (nextCell).
func nextAt(w, h int) image.Point { return image.Pt(w-4, h/2-2) }

// nextCell is the LEDs its picture covers, the arrow and a ring of one round it, clipped to the matrix.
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

// nextSlot is the arrow's picture where the LEDs are now.
func (a *App) nextSlot(ctx context.Context, look frameLook) (placed, error) {
	m := image.NewRGBA(image.Rect(0, 0, a.matrix.W, a.matrix.H))
	drawNext(m)
	cell := nextCell(a.matrix.W, a.matrix.H)
	p, err := a.piece(ctx, m, cell, look)
	if err != nil {
		return placed{}, err
	}
	if p == nil {
		return placed{}, errors.New("no room for the Next button's picture")
	}
	return placed{id: navNext, img: p.name, r: look.rect(cell), press: true}, nil
}
