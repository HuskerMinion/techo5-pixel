package render

import (
	"image"
	"image/color"
	"strings"
)

// glyph is one character: w columns, one bit mask per row (the leftmost column is the highest used bit).
type glyph struct {
	w    int
	rows []uint8
}

// font is a hand-drawn bitmap font. Unknown runes draw as a box. Lowercase letters share the
// uppercase shapes, as on most LED panels.
type font struct {
	h   int
	g   map[rune]glyph
	box glyph
}

// parseFont builds a font from glyphs written as rows of 0/1 separated by "/".
func parseFont(h int, defs map[rune]string) *font {
	f := &font{h: h, g: make(map[rune]glyph, len(defs))}
	for r, d := range defs {
		f.g[r] = parseGlyph(d)
	}
	rows := make([]string, h)
	for i := range rows {
		rows[i] = "11111"
		if i > 0 && i < h-1 {
			rows[i] = "10001"
		}
	}
	f.box = parseGlyph(strings.Join(rows, "/"))
	return f
}

func parseGlyph(d string) glyph {
	rows := strings.Split(d, "/")
	g := glyph{w: len(rows[0]), rows: make([]uint8, len(rows))}
	for i, row := range rows {
		for _, c := range row {
			g.rows[i] <<= 1
			if c == '1' {
				g.rows[i] |= 1
			}
		}
	}
	return g
}

func (f *font) glyph(r rune) glyph {
	if r >= 'a' && r <= 'z' {
		r -= 'a' - 'A'
	}
	if g, ok := f.g[r]; ok {
		return g
	}
	return f.box
}

// width is the LED width of s: glyphs plus one LED between them, nothing after the last.
func (f *font) width(s string) int {
	w, n := 0, 0
	for _, r := range s {
		w += f.glyph(r).w + 1
		n++
	}
	if n == 0 {
		return 0
	}
	return w - 1
}

// fit is the longest prefix of s that is at most max LEDs wide, so text is cut between glyphs.
func (f *font) fit(s string, max int) string {
	w := 0
	for i, r := range s {
		w += f.glyph(r).w
		if i > 0 {
			w++
		}
		if w > max {
			return s[:i]
		}
	}
	return s
}

// draw paints s with its top left at x,y, each LED scale x scale, only inside clip.
func (f *font) draw(img *image.RGBA, s string, x, y, scale int, c color.RGBA, clip image.Rectangle) {
	f.drawFn(img, s, x, y, scale, func(int) color.RGBA { return c }, clip)
}

// drawFn is draw with a color per glyph, chosen by the glyph's position in s.
func (f *font) drawFn(img *image.RGBA, s string, x, y, scale int, col func(i int) color.RGBA, clip image.Rectangle) {
	for i, r := range s {
		c := col(i)
		g := f.glyph(r)
		if x+g.w*scale > clip.Min.X && x < clip.Max.X {
			for ry, bits := range g.rows {
				for rx := 0; rx < g.w; rx++ {
					if bits&(1<<uint(g.w-1-rx)) == 0 {
						continue
					}
					for a := 0; a < scale; a++ {
						for b := 0; b < scale; b++ {
							px, py := x+rx*scale+a, y+ry*scale+b
							if image.Pt(px, py).In(clip) {
								img.SetRGBA(px, py, c)
							}
						}
					}
				}
			}
		}
		x += (g.w + 1) * scale
	}
}

var (
	font7 = parseFont(7, glyphs7)
	font5 = parseFont(5, glyphs5)
)

func textWidth(text string) int { return font7.width(text) }
