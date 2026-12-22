package render

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	white  = color.RGBA{255, 255, 255, 255}
	ice    = color.RGBA{0xbf, 0xe6, 0xff, 255}
	amber  = color.RGBA{0xff, 0xb0, 0x00, 255}
	gray   = color.RGBA{0x8a, 0x96, 0xa8, 255}
	dark   = color.RGBA{0x3a, 0x3f, 0x48, 255}
	track  = color.RGBA{0x2a, 0x2f, 0x38, 255}
	purple = color.RGBA{0xc0, 0x50, 0xff, 255}
)

const (
	scrollRate = 15 // LEDs per second: 3 a frame at 5 frames a second
	scrollGap  = 16 // empty LEDs before the text repeats
)

func frame(size Size, s Screen, t time.Duration) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size.W, size.H))
	switch v := s.(type) {
	case Clock:
		drawClock(img, v, t)
	case Info:
		drawInfo(img, v, t)
	case Music:
		drawMusic(img, v, t)
	case Message:
		drawMessage(img, v, t)
	case Custom:
		drawCustom(img, v, t)
	}
	return img
}

// textScrollPass is how long one full pass of text width w takes inside boxW, or 0 if it fits.
func textScrollPass(w, boxW int) time.Duration {
	if w <= boxW {
		return 0
	}
	period := w + scrollGap
	return (time.Duration(period)*time.Second + scrollRate - 1) / scrollRate
}

// scrollPass answers from the same boxes the drawing uses. The clock and info screen never scroll.
func scrollPass(size Size, s Screen) time.Duration {
	switch v := s.(type) {
	case Music:
		_, _, line := musicLines(v)
		return textScrollPass(font7.width(line), size.W)
	case Message:
		x0, x1 := messageBox(size.W, v.Icon)
		return textScrollPass(font7.width(v.Text), x1-x0)
	case Custom:
		x0, x1 := messageBox(size.W, v.Icon)
		return textScrollPass(font7.width(v.Text), x1-x0)
	}
	return 0
}

// scrolls is true only when s has text wider than its box.
func scrolls(size Size, s Screen) bool {
	return scrollPass(size, s) > 0
}

// messageBox is the columns a message's or custom screen's text has, on a matrix w wide.
func messageBox(w int, icon string) (x0, x1 int) {
	if icon != "" {
		return 13, w - 3
	}
	return 3, w - 3
}

func hline(img *image.RGBA, x0, x1, y int, c color.RGBA) {
	for x := x0; x <= x1; x++ {
		img.SetRGBA(x, y, c)
	}
}

func orWhite(c color.RGBA) color.RGBA {
	if c.A == 0 {
		return white
	}
	c.A = 255
	return c
}

// drawProgress paints a horizontal bar across x = 2..W-3 at row y in color c.
func drawProgress(img *image.RGBA, p float64, y int, c color.RGBA) {
	if p < 0 {
		p = 0
	} else if p > 1 {
		p = 1
	}
	x0, x1 := 2, img.Bounds().Dx()-3
	if x1 < x0 {
		return
	}
	hline(img, x0, x1, y, track)
	n := int(p*float64(x1-x0+1) + 0.5)
	if n > 0 {
		hline(img, x0, x0+n-1, y, c)
	}
}

// scrollText draws s inside [x0,x1) at row y. Text that fits is centered when center is set, else left
// aligned; wider text scrolls left from t, with a gap before it comes around again.
func scrollText(img *image.RGBA, f *font, s string, x0, x1, y int, c color.RGBA, t time.Duration, center bool) {
	scrollTextFn(img, f, s, x0, x1, y, func(int) color.RGBA { return c }, t, center)
}

func scrollTextFn(img *image.RGBA, f *font, s string, x0, x1, y int, c func(int) color.RGBA, t time.Duration, center bool) {
	clip := image.Rect(x0, 0, x1, img.Bounds().Dy())
	w := f.width(s)
	if w <= x1-x0 {
		x := x0
		if center {
			x += (x1 - x0 - w) / 2
		}
		f.drawFn(img, s, x, y, 1, c, clip)
		return
	}
	if t < 0 {
		t = 0
	}
	period := w + scrollGap
	off := int(t.Seconds()*scrollRate) % period
	f.drawFn(img, s, x0-off, y, 1, c, clip)
	f.drawFn(img, s, x0-off+period, y, 1, c, clip)
}

func drawClock(img *image.RGBA, c Clock, t time.Duration) {
	W, H := img.Bounds().Dx(), img.Bounds().Dy()
	oy := (H - 32) / 2
	h := c.Now.Hour()
	hs := ""
	if c.Use24h {
		hs = fmt.Sprintf("%02d", h)
	} else {
		if h %= 12; h == 0 {
			h = 12
		}
		hs = fmt.Sprint(h)
	}
	colon := ":"
	if c.Now.Second()%2 == 1 {
		colon = "\x01"
	}
	ts := fmt.Sprintf("%s%s%02d", hs, colon, c.Now.Minute())
	x := (W - font7.width(ts)*2) / 2
	top := image.Rect(0, 0, W, oy+9)
	bot := image.Rect(0, oy+9, W, H)
	font7.draw(img, ts, x, oy+2, 2, white, top)
	font7.draw(img, ts, x, oy+2, 2, ice, bot)

	date := strings.ToUpper(c.Now.Format("Mon Jan 2"))
	font5.draw(img, date, (W-font5.width(date))/2, oy+19, 1, amber, img.Bounds())
	if c.WeatherIcon != "" {
		drawIcon(img, c.WeatherIcon, 1, oy+24, 1, t)
	}
	if c.Temp != "" {
		font5.draw(img, c.Temp, 11, oy+26, 1, white, image.Rect(0, 0, 28, H))
	}
	// Sunday first, as TECHO5's own calendar has it. The last dash ends at x=61, clear of the bottom-right
	// indicator on 64x32.
	today := int(c.Now.Weekday())
	for i := 0; i < 7; i++ {
		col := dark
		if i == today {
			col = white
		}
		hline(img, 28+i*5, 31+i*5, oy+30, col)
	}
}

// drawInfo puts the first row large at the top (using 16x16 weather art when available), a divider,
// then the other rows as small icon + text cells, three to a band.
func drawInfo(img *image.RGBA, in Info, t time.Duration) {
	W, H := img.Bounds().Dx(), img.Bounds().Dy()
	if len(in.Rows) == 0 {
		return
	}
	r := in.Rows[0]
	x := 2
	if r.Icon != "" {
		if !drawWeather16(img, r.Icon, 2, 2, t) {
			drawIcon(img, r.Icon, 2, 2, 2, t)
		}
		x = 22
	}
	big := font7.fit(r.Text, (W-x-1)/2)
	font7.draw(img, big, x, 2, 2, orWhite(r.Color), img.Bounds())

	line, bandY, bands := 23, []int{24}, 1
	if H >= 40 {
		line, bandY, bands = 20, []int{22, 31}, 2
	}
	rest := in.Rows[1:]
	if len(rest) == 0 {
		return
	}
	hline(img, 0, W-1, line, color.RGBA{0x1c, 0x22, 0x30, 255})
	for i, row := range rest {
		if i >= 3*bands {
			break
		}
		cx, cy := 1+(i%3)*22, bandY[i/3]
		tx := cx
		if row.Icon != "" {
			drawIcon(img, row.Icon, cx, cy, 1, t)
			tx = cx + 9
		}
		clip := image.Rect(0, 0, cx+22, H)
		font5.draw(img, font5.fit(row.Text, cx+22-tx-1), tx, cy+2, 1, orWhite(row.Color), clip)
	}
}

// musicLines splits the source: its first word is the heading, the rest (like "90.3 FM") the small
// line, or the artist when there is no rest.
func musicLines(m Music) (head, sub, line string) {
	head, sub = m.Source, ""
	if i := strings.IndexByte(m.Source, ' '); i > 0 {
		head, sub = m.Source[:i], m.Source[i+1:]
	}
	if sub == "" {
		sub = m.Artist
	}
	line = m.Title
	if m.Artist != "" && m.Title != "" {
		line = m.Artist + " - " + m.Title
	} else if line == "" {
		line = m.Artist
	}
	return
}

func drawMusic(img *image.RGBA, m Music, t time.Duration) {
	W, H := img.Bounds().Dx(), img.Bounds().Dy()
	oy := (H - 32) / 2
	head, sub, line := musicLines(m)
	drawIcon(img, "music-note", 2, oy+2, 2, t)
	font7.draw(img, font7.fit(head, W-23), 22, oy+3, 1, purple, img.Bounds())
	font5.draw(img, font5.fit(sub, W-23), 22, oy+12, 1, gray, img.Bounds())
	c := white
	if !m.Playing {
		c = gray
	}
	scrollText(img, font7, line, 0, W, oy+20, c, t, false)
	if m.Progress >= 0 {
		drawProgress(img, m.Progress, oy+29, purple)
	}
}

var rainbow = []color.RGBA{{0xff, 0x30, 0x40, 255}, {0xff, 0x7a, 0, 255}, {0xff, 0xc4, 0, 255},
	{0x33, 0xdd, 0x66, 255}, {0x2f, 0x8c, 0xff, 255}, {0xc0, 0x50, 0xff, 255}}

// effectColor returns the per-rune color function and whether text is visible at time t.
func effectColor(s string, c1, c2 color.RGBA, eff Effect, t time.Duration) (func(int) color.RGBA, bool) {
	c1, c2 = orWhite(c1), orWhite(c2)
	switch eff {
	case EffectRainbow:
		return func(i int) color.RGBA { return rainbow[i%len(rainbow)] }, true
	case EffectGradient:
		n := utf8.RuneCountInString(s)
		if n <= 1 {
			return func(int) color.RGBA { return c1 }, true
		}
		return func(i int) color.RGBA {
			return color.RGBA{
				R: uint8(int(c1.R) + (int(c2.R)-int(c1.R))*i/(n-1)),
				G: uint8(int(c1.G) + (int(c2.G)-int(c1.G))*i/(n-1)),
				B: uint8(int(c1.B) + (int(c2.B)-int(c1.B))*i/(n-1)),
				A: 255,
			}
		}, true
	case EffectBlink:
		sec := int(t / time.Second)
		if sec < 0 {
			sec = 0
		}
		if sec%2 == 1 {
			return nil, false
		}
		return func(int) color.RGBA { return c1 }, true
	default:
		return func(int) color.RGBA { return c1 }, true
	}
}

func drawMessage(img *image.RGBA, m Message, t time.Duration) {
	W, H := img.Bounds().Dx(), img.Bounds().Dy()
	c := orWhite(m.Color)
	ch := H
	if m.HasProgress {
		ch = H - 4
	}
	if m.Icon != "" {
		drawIcon(img, m.Icon, 3, (ch-8)/2, 1, t)
	}
	x0, x1 := messageBox(W, m.Icon)
	st := t
	if m.Hold {
		st, _, _ = HoldScroll(t, textScrollPass(font7.width(m.Text), x1-x0))
	}
	if col, show := effectColor(m.Text, m.Color, m.Color2, m.Effect, t); show {
		scrollTextFn(img, font7, m.Text, x0, x1, (ch-7)/2, col, st, true)
	}
	if m.HasProgress {
		// Drawn at H-3 across x=2..W-3 so it leaves a dark gap inside the flash border.
		drawProgress(img, m.Progress, H-3, c)
	}
	beat := 400 * time.Millisecond // two frames on, two off
	if m.Hold && t >= HoldBusy {
		beat = time.Second
	}
	if m.Flash && (t/beat)%2 == 0 {
		hline(img, 0, W-1, 0, c)
		hline(img, 0, W-1, H-1, c)
		for y := 0; y < H; y++ {
			img.SetRGBA(0, y, c)
			img.SetRGBA(W-1, y, c)
		}
	}
}

func drawCustom(img *image.RGBA, v Custom, t time.Duration) {
	W, H := img.Bounds().Dx(), img.Bounds().Dy()
	ch := H
	if v.HasProgress {
		ch = H - 4
	}
	if v.Icon != "" {
		drawIcon(img, v.Icon, 3, (ch-8)/2, 1, t)
	}
	x0, x1 := messageBox(W, v.Icon)
	if col, show := effectColor(v.Text, v.Color, v.Color2, v.Effect, t); show {
		scrollTextFn(img, font7, v.Text, x0, x1, (ch-7)/2, col, t, true)
	}
	if v.HasProgress {
		drawProgress(img, v.Progress, H-3, orWhite(v.Color))
	}
}
