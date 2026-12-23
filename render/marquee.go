package render

import (
	"image"
	"image/color"
	"time"
)

const (
	// TileW is how many LEDs wide the pieces of moving text are, and so how wide the covers at the two
	// ends of its window are.
	TileW = 8
	// bandH is how tall the pieces are: the letters and a row above and below for their glow.
	bandH = 9
	// scrollGap is the fewest empty LEDs before the text comes round again.
	scrollGap = 16

	// HoldBusy is how long a held message may move freely. After it the message is up for hours perhaps,
	// so its text mostly rests and its border flashes once a second.
	HoldBusy = time.Minute
)

// FlashBeat is how long a flashing border stays lit, and then dark, at t into m's showing.
func FlashBeat(m Message, t time.Duration) time.Duration {
	if m.Hold && t >= HoldBusy {
		return time.Second
	}
	return 400 * time.Millisecond
}

// line is the one line of a screen that moves when it is too wide for its room.
type line struct {
	text   string
	x0, x1 int // the room it has while it fits
	w0, w1 int // the window it moves in when it does not, with TileW LEDs to cover on both sides
	y      int
	center bool
	c1, c2 color.RGBA
	effect Effect
}

// lineOf is s's line on a matrix of size. The clock and the information screen have none.
func lineOf(size Size, s Screen) (line, bool) {
	W, H := size.W, size.H
	words := func(text, icon string, large bool, c1, c2 color.RGBA, eff Effect, bar bool) line {
		l := line{text: text, x0: 3, x1: W - 3, w0: TileW + 1, w1: W - TileW - 1, center: true, c1: c1, c2: c2, effect: eff}
		if hasIcon(icon, large) {
			l.x0 = iconX + iconSide(large) + 2
			l.w0 = l.x0
		}
		if bar {
			H -= 4
		}
		l.y = (H - 7) / 2
		return l
	}
	switch v := s.(type) {
	case Music:
		_, _, text := musicLines(v)
		c := white
		if !v.Playing {
			c = gray
		}
		return line{text: text, x1: W, w0: TileW, w1: W - TileW, y: (H-32)/2 + 20, c1: c}, true
	case Message:
		return words(v.Text, v.Icon, v.Large, v.Color, v.Color2, v.Effect, v.HasProgress), true
	case Custom:
		return words(v.Text, v.Icon, v.Large, v.Color, v.Color2, v.Effect, v.HasProgress), true
	}
	return line{}, false
}

func (l line) moves() bool { return font7.width(l.text) > l.x1-l.x0 }

// period is how many LEDs it moves until it is back where it started, a whole number of tiles.
func (l line) period() int {
	return (font7.width(l.text) + scrollGap + TileW - 1) / TileW * TileW
}

// colors is the color of each letter at t, or nil while blinking has it dark.
func (l line) colors(t time.Duration) func(int) color.RGBA {
	c, show := effectColor(l.text, l.c1, l.c2, l.effect, t)
	if !show {
		return nil
	}
	return c
}

// draw puts the line on img, pos LEDs along when it is one that moves.
func (l line) draw(img *image.RGBA, c func(int) color.RGBA, pos int) {
	if c == nil {
		return
	}
	H := img.Bounds().Dy()
	if !l.moves() {
		x := l.x0
		if l.center {
			x += (l.x1 - l.x0 - font7.width(l.text)) / 2
		}
		font7.drawFn(img, l.text, x, l.y, 1, c, image.Rect(l.x0, 0, l.x1, H))
		return
	}
	n := l.period()
	x, window := l.w0-pos%n, image.Rect(l.w0, 0, l.w1, H)
	font7.drawFn(img, l.text, x, l.y, 1, c, window)
	font7.drawFn(img, l.text, x+n, l.y, 1, c, window)
}

// Marquee is text that moves through a window on the matrix. It is drawn as tiles of TileW LEDs side by
// side: with the text pos LEDs along, tile k's left edge is at Window.Min.X - pos + k*TileW, or Period
// further on. Tiles come and go under the covers, the TileW LEDs beside each end of the window.
type Marquee struct {
	Window image.Rectangle // on the matrix, a row above and below the letters included
	Period int             // LEDs until the text is back at its start, a whole number of tiles
	Strip  *image.RGBA     // the text once round, Period LEDs wide and as tall as the window, from 0, 0

	Blinks bool // the text is dark every other second (EffectBlink)
}

// Tiles is how many tiles the text is cut into.
func (m Marquee) Tiles() int { return m.Period / TileW }

// Tile is where tile k is on the strip.
func (m Marquee) Tile(k int) image.Rectangle {
	return image.Rect(k*TileW, 0, (k+1)*TileW, m.Window.Dy())
}

// Covers are the LEDs beside the left and the right end of the window.
func (m Marquee) Covers() (left, right image.Rectangle) {
	left, right = m.Window, m.Window
	left.Min.X, left.Max.X = m.Window.Min.X-TileW, m.Window.Min.X
	right.Min.X, right.Max.X = m.Window.Max.X, m.Window.Max.X+TileW
	return
}

// Period is how many LEDs s's text moves until it is back at its start, or 0 when it all fits.
func Period(size Size, s Screen) int {
	if l, ok := lineOf(size, s); ok && l.moves() {
		return l.period()
	}
	return 0
}

// MarqueeOf is s's moving text on a matrix of size, and whether it has any: false when it all fits.
func MarqueeOf(size Size, s Screen) (Marquee, bool) {
	l, ok := lineOf(size, s)
	if !ok || !l.moves() {
		return Marquee{}, false
	}
	m := Marquee{Window: image.Rect(l.w0, l.y-1, l.w1, l.y-1+bandH), Period: l.period(), Blinks: l.effect == EffectBlink}
	// One LED more at each end, so the first and the last tile get the glow of what is next to them.
	m.Strip = image.NewRGBA(image.Rect(-1, 0, m.Period+1, bandH))
	c := l.colors(0)
	font7.drawFn(m.Strip, l.text, 0, 1, 1, c, m.Strip.Rect)
	font7.drawFn(m.Strip, l.text, m.Period, 1, 1, c, m.Strip.Rect)
	return m, true
}
