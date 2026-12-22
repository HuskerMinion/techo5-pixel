package app

import (
	"image"
	"image/color"
	"time"
)

// indicator is a 2x2 LED dot drawn in one of three corners over rotating screens and messages.
// Corners 1 (top left), 2 (top right) and 3 (bottom right) are stored at indexes 0, 1 and 2.
type indicator struct {
	On    bool
	Color color.RGBA
	Blink bool
}

// indicatorAt returns the top-left LED of a 2x2 corner dot on a w x h matrix.
// Collision check on 64x32 and 64x40:
//   - Corner 1 (0,0): x in [0..1], y in [0..1]. Clear of nextCell (x>=59) and clock digits (y>=2 on 64x32, y>=6 on 64x40).
//   - Corner 2 (w-2,0): x in [62..63], y in [0..1]. Clear of nextCell (y>=13 on 64x32, y>=17 on 64x40) and clock digits (y>=2 / y>=6).
//   - Corner 3 (w-2,h-2): x in [62..63], y in [30..31] on 64x32 and [38..39] on 64x40. Clear of nextCell (y<=19 / y<=23).
//     On 64x32, the clock weekday bar was shifted 2 LEDs left (to x=28..61) in render.drawClock so the last one stays off corner 3.
func indicatorAt(corner, w, h int) image.Point {
	switch corner {
	case 1:
		return image.Pt(0, 0)
	case 2:
		return image.Pt(w-2, 0)
	case 3:
		return image.Pt(w-2, h-2)
	}
	return image.Pt(-1, -1)
}

// drawIndicators paints active corner dots over the matrix. Blinking dots toggle once a second so they
// ride on the still draw rate.
func drawIndicators(m *image.RGBA, ind [3]indicator, now time.Time) {
	w, h := m.Bounds().Dx(), m.Bounds().Dy()
	for i, dot := range ind {
		if !dot.On {
			continue
		}
		if dot.Blink && now.Second()%2 == 1 {
			continue
		}
		p := indicatorAt(i+1, w, h)
		if p.X < 0 || p.Y < 0 {
			continue
		}
		for dy := 0; dy < 2; dy++ {
			for dx := 0; dx < 2; dx++ {
				if p.X+dx < w && p.Y+dy < h {
					m.SetRGBA(p.X+dx, p.Y+dy, dot.Color)
				}
			}
		}
	}
}
