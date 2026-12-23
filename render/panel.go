package render

import (
	"image"
	"math"
	"sync"
)

var (
	ledOff  = [3]int32{0x14, 0x17, 0x1c} // an LED that is off
	sprites sync.Map                     // spriteKey -> *sprite
)

type spriteKey struct {
	pitch int
	shape Shape
}

// sprite is one LED cell at a given pitch: mask is the lit shape (core plus glow, 0..256) and off the
// RGBA pixels of an unlit LED.
type sprite struct {
	pitch int
	mask  []int32
	off   []byte
	spill [4][]int32 // glow a lit LED casts into its left, right, upper, lower neighbor cell
}

// edge is how far x, y (from the LED's center) is outside the lit part of an LED at pitch p, negative
// inside it. The lit part is 0.8 of the pitch across, whatever the shape.
func (sh Shape) edge(x, y, p float64) float64 {
	r := 0.40 * p
	if sh == Square {
		dx, dy := math.Abs(x)-r, math.Abs(y)-r
		return math.Hypot(max(dx, 0), max(dy, 0)) + min(max(dx, dy), 0)
	}
	return math.Hypot(x, y) - r
}

// glow is the bloom brightness (0..1) at distance d outside the lit part, at pitch p.
func glow(d, p float64) float64 {
	k := 1 - d/p
	if k <= 0 {
		return 0
	}
	return 0.40 * k * k * k
}

func spriteFor(p int, shape Shape) *sprite {
	key := spriteKey{p, shape}
	if s, ok := sprites.Load(key); ok {
		return s.(*sprite)
	}
	s := &sprite{pitch: p, mask: make([]int32, p*p), off: make([]byte, p*p*4)}
	pf, half := float64(p), float64(p)/2
	for y := 0; y < p; y++ {
		for x := 0; x < p; x++ {
			d := shape.edge(float64(x)+0.5-half, float64(y)+0.5-half, pf)
			cov := math.Min(1, math.Max(0, 0.5-d))
			g := glow(d, pf)
			i := y*p + x
			s.mask[i] = int32((cov + (1-cov)*g) * 256)
			for c := 0; c < 3; c++ {
				s.off[i*4+c] = byte(float64(ledOff[c]) * cov)
			}
			s.off[i*4+3] = 255
		}
	}
	offs := [4][2]float64{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} // LED center relative to the neighbor cell center, in pitches
	for k, o := range offs {
		s.spill[k] = make([]int32, p*p)
		for y := 0; y < p; y++ {
			for x := 0; x < p; x++ {
				d := shape.edge(float64(x)+0.5-half-o[0]*pf, float64(y)+0.5-half-o[1]*pf, pf)
				s.spill[k][y*p+x] = int32(glow(d, pf) * 256)
			}
		}
	}
	actual, _ := sprites.LoadOrStore(key, s)
	return actual.(*sprite)
}

func fillBlack(dst *image.RGBA, r image.Rectangle) {
	r = r.Intersect(dst.Rect)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		row := dst.Pix[dst.PixOffset(r.Min.X, y) : dst.PixOffset(r.Max.X-1, y)+4]
		for i := 0; i < len(row); i += 4 {
			row[i], row[i+1], row[i+2], row[i+3] = 0, 0, 0, 255
		}
	}
}

// cells is r of matrix with one LED more on every side, drawn and cut back to r: the glow the LEDs around
// it cast into it is there, so parts put side by side look like one panel.
func cells(matrix *image.RGBA, r image.Rectangle, p int, shape Shape) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, r.Dx()+2, r.Dy()+2))
	for y := 0; y < m.Rect.Dy(); y++ {
		for x := 0; x < m.Rect.Dx(); x++ {
			if at := image.Pt(r.Min.X-1+x, r.Min.Y-1+y); at.In(matrix.Rect) {
				m.SetRGBA(x, y, matrix.RGBAAt(at.X, at.Y))
			}
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, m.Rect.Dx()*p, m.Rect.Dy()*p))
	panel(dst, m, Grid{Pitch: p}, shape)
	return dst.SubImage(dst.Rect.Inset(p)).(*image.RGBA)
}

func panel(dst, matrix *image.RGBA, g Grid, shape Shape) {
	mw, mh := matrix.Rect.Dx(), matrix.Rect.Dy()
	p := g.Pitch
	ox, oy := dst.Rect.Min.X+g.X, dst.Rect.Min.Y+g.Y
	if mw == 0 || mh == 0 || p < 1 || !image.Rect(ox, oy, ox+mw*p, oy+mh*p).In(dst.Rect) {
		fillBlack(dst, dst.Rect)
		return
	}
	// Only the margins need clearing: every LED cell is written in full below.
	fillBlack(dst, image.Rect(dst.Rect.Min.X, dst.Rect.Min.Y, dst.Rect.Max.X, oy))
	fillBlack(dst, image.Rect(dst.Rect.Min.X, oy+mh*p, dst.Rect.Max.X, dst.Rect.Max.Y))
	fillBlack(dst, image.Rect(dst.Rect.Min.X, oy, ox, oy+mh*p))
	fillBlack(dst, image.Rect(ox+mw*p, oy, dst.Rect.Max.X, oy+mh*p))

	sp := spriteFor(p, shape)
	for y := 0; y < mh; y++ {
		mrow := matrix.Pix[matrix.PixOffset(matrix.Rect.Min.X, matrix.Rect.Min.Y+y):]
		for x := 0; x < mw; x++ {
			cr, cg, cb := int32(mrow[x*4]), int32(mrow[x*4+1]), int32(mrow[x*4+2])
			lit := cr|cg|cb != 0
			for r := 0; r < p; r++ {
				d := dst.Pix[dst.PixOffset(ox+x*p, oy+y*p+r):]
				d = d[:p*4]
				u := sp.off[r*p*4 : (r+1)*p*4]
				if !lit {
					copy(d, u)
					continue
				}
				m := sp.mask[r*p : (r+1)*p]
				for i, mv := range m {
					j := i * 4
					inv := 256 - mv
					d[j] = byte((cr*mv + int32(u[j])*inv) >> 8)
					d[j+1] = byte((cg*mv + int32(u[j+1])*inv) >> 8)
					d[j+2] = byte((cb*mv + int32(u[j+2])*inv) >> 8)
					d[j+3] = 255
				}
			}
		}
	}
	// Spill: bloom from each lit LED into its unlit neighbors, added on top.
	for y := 0; y < mh; y++ {
		for x := 0; x < mw; x++ {
			if !litAt(matrix, x, y) {
				continue
			}
			o := matrix.PixOffset(matrix.Rect.Min.X+x, matrix.Rect.Min.Y+y)
			cr, cg, cb := int32(matrix.Pix[o]), int32(matrix.Pix[o+1]), int32(matrix.Pix[o+2])
			for k, n := range [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
				nx, ny := x+n[0], y+n[1]
				if nx < 0 || ny < 0 || nx >= mw || ny >= mh || litAt(matrix, nx, ny) {
					continue
				}
				sm := sp.spill[k]
				for r := 0; r < p; r++ {
					d := dst.Pix[dst.PixOffset(ox+nx*p, oy+ny*p+r):]
					d = d[:p*4]
					for i, mv := range sm[r*p : (r+1)*p] {
						if mv == 0 {
							continue
						}
						j := i * 4
						d[j] = addSat(d[j], cr*mv>>8)
						d[j+1] = addSat(d[j+1], cg*mv>>8)
						d[j+2] = addSat(d[j+2], cb*mv>>8)
					}
				}
			}
		}
	}
}

func litAt(m *image.RGBA, x, y int) bool {
	o := m.PixOffset(m.Rect.Min.X+x, m.Rect.Min.Y+y)
	return m.Pix[o]|m.Pix[o+1]|m.Pix[o+2] != 0
}

func addSat(a byte, b int32) byte {
	if v := int32(a) + b; v < 255 {
		return byte(v)
	}
	return 255
}
