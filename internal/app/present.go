package app

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"slices"
	"time"

	"github.com/HuskerMinion/techo5-pixel/internal/core"
	"github.com/HuskerMinion/techo5-pixel/render"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// Drawing: the LED panel is one picture, the scene's background. Text that moves lies over it as tiles,
// small pictures sent once each, which a new scene moves one LED at a time (render.Marquee). A slot can't
// go past the screen's edge or be cut, so tiles come and go under a cover at each end of the window, a
// picture of what the panel has there. A tile is put under a cover first, and moves out only when the
// device has it (album): the device draws a gray box for a picture it does not have yet.
//
// The background shows the text at its start. While the text rests there the tiles wait under the cover.

// The covers' slots.
const (
	coverLeft  = "cover_left"
	coverRight = "cover_right"
)

// placed is a picture in the scene, where on the screen.
type placed struct {
	id, img string
	r       image.Rectangle
	press   bool
}

// frameLook is what one frame is made with.
type frameLook struct {
	grid  render.Grid
	shape render.Shape
}

func (l frameLook) rect(leds image.Rectangle) image.Rectangle {
	p := l.grid.Pitch
	return image.Rect(leds.Min.X*p, leds.Min.Y*p, leds.Max.X*p, leds.Max.Y*p).Add(image.Pt(l.grid.X, l.grid.Y))
}

// scroller is the text on its way round.
type scroller struct {
	id    uint64    // the text and how it is drawn
	start time.Time // the showing it belongs to
	m     render.Marquee

	pos    int       // LEDs along
	passes int       // times round
	since  time.Time // at its start since then
	due    time.Time // the next LED no sooner than this
	wait   time.Duration
}

// restFn is how long the text stays at its start before the next time round.
type restFn func(passes int, pass time.Duration) time.Duration

// present shows scr, t into its showing, which began at start, and says how soon it needs the next look.
func (a *App) present(ctx context.Context, scr render.Screen, t time.Duration, start time.Time, rest restFn, now time.Time) (time.Duration, error) {
	mq, moves := render.MarqueeOf(a.matrix, scr)
	msg, isMsg := scr.(render.Message)
	flash := isMsg && msg.Flash
	wait := core.Interval(flash && render.FlashBeat(msg, t) < core.StillEvery)
	if wait >= time.Second {
		// A still screen draws on the second, so the colon blinks with the clock.
		wait = now.Truncate(time.Second).Add(time.Second).Sub(now)
	}

	// The times the background is drawn at. What moves in it costs the device a picture for each way it can
	// look, so icons stand still while the text moves or a border flashes, and on the home face.
	at := t
	dark := mq.Blinks && (t/time.Second)%2 == 1
	switch {
	case moves || flash:
		if moves && flash && !a.roomToFlash() {
			at = 0 // no room for a second background beside the tiles: the border stays lit
		} else if flash {
			beat := render.FlashBeat(msg, t)
			at = (t / beat % 2) * beat
			if beat >= time.Second {
				at += render.HoldBusy
			}
		} else {
			at = 0
		}
		if moves && mq.Blinks {
			at += time.Second // the background without the words, which the tiles bring and take away
		} else if isMsg && msg.Effect == render.EffectBlink && render.FlashBeat(msg, t) < time.Second {
			at += t / time.Second % 2 * time.Second
		}
	case a.onFace():
		c, _ := scr.(render.Custom)
		if c.Effect != render.EffectBlink && msg.Effect != render.EffectBlink {
			at = 0
		}
	}
	m := frameFn(a.matrix, scr, at)
	if m == nil {
		return wait, nil
	}
	drawIndicators(m, a.indicators, now)

	look := frameLook{shape: render.Round}
	if a.set.Square {
		look.shape = render.Square
	}
	key := keyOf(m.Pix)
	look.grid = a.grid(now, key != a.lastMatrix)

	if !moves {
		a.scroll = nil
	} else {
		id := keyOf(mq.Strip.Pix, mq.Window.Min.X, mq.Window.Max.X, mq.Window.Min.Y, look.grid.Pitch, int(look.shape))
		if s := a.scroll; s == nil || s.id != id || !s.start.Equal(start) {
			a.scroll = &scroller{id: id, start: start, m: mq, since: now}
		}
	}

	a.pics.last = a.pics.tick
	bg, err := a.background(ctx, m, look)
	if err != nil {
		return wait, err
	}
	a.lastMatrix = key
	var tiles []placed
	if a.scroll != nil {
		var next time.Duration
		if tiles, next, err = a.tiles(ctx, m, look, dark, rest, now); err != nil {
			return wait, err
		}
		wait = min(wait, next)
	}
	// The arrow is there while a tap on it is sure to arrive. A tap counts only on the newest scene, and
	// while the text moves the next one is here before a finger is up. A swipe has no such rule.
	if a.nextShown && (a.scroll == nil || a.scroll.pos == 0) {
		next, err := a.nextSlot(ctx, look)
		if err != nil {
			return wait, err
		}
		tiles = append(tiles, next)
	}
	if a.primed != look.grid.Pitch {
		if tiles, err = a.prime(ctx, m, look, tiles, now); err != nil {
			return wait, err
		}
	}
	return wait, a.send(ctx, bg, tiles, now)
}

// prime adds the covers and the arrow's place to the first scenes at a pitch, each with a picture of what
// is there anyway. The device draws gray only in a slot that never had a picture of that size, so whatever
// gray there is comes and goes with the display's very first picture, not when a text or the arrow does.
func (a *App) prime(ctx context.Context, m *image.RGBA, look frameLook, slots []placed, now time.Time) ([]placed, error) {
	line, _ := render.MarqueeOf(a.matrix, render.Music{Title: "a line that is too long for any matrix"})
	left, right := line.Covers()
	done := true
	for _, s := range []struct {
		id string
		r  image.Rectangle
	}{{coverLeft, left}, {coverRight, right}, {navNext, nextCell(a.matrix.W, a.matrix.H)}} {
		if i := slices.IndexFunc(slots, func(p placed) bool { return p.id == s.id }); i >= 0 {
			p := a.pics.held[slots[i].img]
			done = done && p != nil && p.isReady(now)
			continue
		}
		p, err := a.piece(ctx, m, s.r, look)
		if err != nil {
			return nil, err
		}
		if p == nil {
			done = false
			continue
		}
		done = done && p.isReady(now)
		slots = append(slots, placed{id: s.id, img: p.name, r: look.rect(s.r)})
	}
	if done {
		a.primed = look.grid.Pitch
	}
	return slots, nil
}

// roomToFlash is whether the device has room for the background with and without its border, beside the
// tiles of a text that moves. The Show 8 has not.
func (a *App) roomToFlash() bool {
	g := render.Fill(a.matrix, a.screen.Dx(), a.screen.Dy())
	tile := costOf(render.TileW*g.Pitch, 9*g.Pitch)
	return 2*costOf(a.screen.Dx(), a.screen.Dy())+14*tile <= addonapi.MaxImageBudget
}

// background is the name of the whole panel's picture, sent if the device does not hold it.
func (a *App) background(ctx context.Context, m *image.RGBA, look frameLook) (string, error) {
	key := keyOf(m.Pix, look.grid.Pitch, look.grid.X, look.grid.Y, int(look.shape))
	if p := a.pics.find(key); p != nil {
		return p.name, nil
	}
	size := a.screen.Size()
	name, err := a.pics.room(ctx, true, costOf(size.X, size.Y), a.shows)
	if err != nil {
		return "", err
	}
	if name == "" || a.bg != "" && a.bgPitch != look.grid.Pitch { // the first at a pitch leaves room to prime
		name = a.bg // in the place of the one shown: the device shows that until it has this
	}
	if a.dst == nil || a.dst.Bounds() != a.screen {
		a.dst = image.NewRGBA(a.screen)
	}
	panelFn(a.dst, m, look.grid, look.shape)
	data, err := a.encode(a.dst, jpegQuals)
	if err != nil {
		return "", fmt.Errorf("encode: %w", err)
	}
	if _, err := a.pics.put(ctx, name, key, true, size, data); err != nil {
		return "", err
	}
	a.bgPitch = look.grid.Pitch
	return name, nil
}

// piece is the picture of the LEDs r of matrix, sent if the device does not hold it; nil with no room.
func (a *App) piece(ctx context.Context, matrix *image.RGBA, r image.Rectangle, look frameLook) (*picture, error) {
	// What decides how it looks: its LEDs and those around it.
	leds := make([]byte, 0, (r.Dx()+2)*(r.Dy()+2)*3)
	for y := r.Min.Y - 1; y <= r.Max.Y; y++ {
		for x := r.Min.X - 1; x <= r.Max.X; x++ {
			var c color.RGBA
			if image.Pt(x, y).In(matrix.Rect) {
				c = matrix.RGBAAt(x, y)
			}
			leds = append(leds, c.R, c.G, c.B)
		}
	}
	key := keyOf(leds, r.Dx(), look.grid.Pitch, int(look.shape))
	if p := a.pics.find(key); p != nil {
		return p, nil
	}
	size := r.Size().Mul(look.grid.Pitch)
	name, err := a.pics.room(ctx, false, costOf(size.X, size.Y), a.shows)
	if err != nil || name == "" {
		return nil, err
	}
	data, err := a.encode(render.Cells(matrix, r, look.grid.Pitch, look.shape), jpegQuals)
	if err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}
	return a.pics.put(ctx, name, key, false, size, data)
}

// tiles moves the text on if it is time, and is where its tiles and covers go, with how long until it
// needs the next look. While it is dark, blinking, they all wait under a cover.
func (a *App) tiles(ctx context.Context, m *image.RGBA, look frameLook, dark bool, rest restFn, now time.Time) ([]placed, time.Duration, error) {
	s := a.scroll
	left, right := s.m.Covers()
	// The covers show the panel beside the window as it is with no text in it.
	bare := image.NewRGBA(m.Rect)
	copy(bare.Pix, m.Pix)
	for y := s.m.Window.Min.Y; y < s.m.Window.Max.Y; y++ {
		for x := s.m.Window.Min.X; x < s.m.Window.Max.X; x++ {
			bare.SetRGBA(x, y, color.RGBA{})
		}
		// Nor with the border, which flashes: what little of its glow falls on the covers would need a
		// second picture of each.
		bare.SetRGBA(0, y, color.RGBA{})
		bare.SetRGBA(m.Rect.Max.X-1, y, color.RGBA{})
	}
	cl, err := a.piece(ctx, bare, left, look)
	if err != nil {
		return nil, 0, err
	}
	cr, err := a.piece(ctx, bare, right, look)
	if err != nil {
		return nil, 0, err
	}
	soon := core.ScrollEvery
	if cl == nil || cr == nil {
		return nil, soon, nil // no room for them: the text stands at its start
	}
	covers := []placed{
		{id: coverLeft, img: cl.name, r: look.rect(left)},
		{id: coverRight, img: cr.name, r: look.rect(right)},
	}
	if s.pos == 0 && !(cl.isReady(now) && cr.isReady(now)) {
		return covers, soon, nil
	}

	// in is the tiles in the window at pos, with where their left edges are.
	type tile struct {
		k, x int
	}
	in := func(pos int) (out []tile) {
		for x, k := s.m.Window.Min.X-pos%render.TileW, pos/render.TileW; x < s.m.Window.Max.X; x, k = x+render.TileW, k+1 {
			out = append(out, tile{k % s.m.Tiles(), x})
		}
		return
	}
	pic := func(k int) (*picture, error) { return a.piece(ctx, s.m.Strip, s.m.Tile(k), look) }

	// Move on by one LED when it is time and every tile of the next place is there.
	pass := time.Duration(s.m.Period) * core.ScrollEvery
	if s.pos == 0 {
		if until := s.since.Add(rest(s.passes, pass)); s.due.Before(until) {
			s.due = until
		}
	}
	if !now.Before(s.due) {
		ok := true
		for _, t := range in(s.pos + 1) {
			p, err := pic(t.k)
			if err != nil {
				return nil, 0, err
			}
			ok = ok && p != nil && p.isReady(now)
		}
		if ok {
			// Late is late: the text never jumps or hurries to make up for it.
			if now.Sub(s.due) > core.ScrollEvery/2 {
				s.due = now
			}
			s.due = s.due.Add(core.ScrollEvery)
			if s.pos++; s.pos == s.m.Period {
				s.pos, s.since = 0, now
				s.passes++
			}
		}
	}

	var out []placed
	add := func(k int, at image.Rectangle) error {
		p, err := pic(k)
		if err == nil && p != nil {
			out = append(out, placed{id: fmt.Sprintf("tile_%d", len(out)), img: p.name, r: look.rect(at)})
		}
		return err
	}
	// At rest they wait under the cover, over the background's own words. A text that blinks has none
	// there, so its tiles come out as soon as they can.
	shown, hidden := in(s.pos), s.pos == 0
	if hidden {
		first := in(1)
		if s.m.Blinks {
			hidden = false
			for _, t := range first {
				p, err := pic(t.k)
				if err != nil {
					return nil, 0, err
				}
				hidden = hidden || p == nil || !p.isReady(now)
			}
		}
		if hidden {
			shown = first
		}
	}
	for _, t := range shown {
		at := left
		if !hidden && !dark {
			at = left.Add(image.Pt(t.x-left.Min.X, 0))
		}
		if err := add(t.k, at); err != nil {
			return nil, 0, err
		}
	}
	// The next two wait under the right cover until it is their turn.
	last := shown[len(shown)-1].k
	for k := last + 1; k <= last+2; k++ {
		if err := add(k%s.m.Tiles(), right); err != nil {
			return nil, 0, err
		}
	}
	next := s.due.Sub(now)
	if next <= 0 {
		next = core.ScrollEvery / 2 // waiting for a tile
	}
	return append(out, covers...), next, nil
}

// shows is whether the picture is in the scene the device shows.
func (a *App) shows(name string) bool {
	return name == a.bg || slices.ContainsFunc(a.sent, func(p placed) bool { return p.img == name })
}

// send sets the scene, unless it is the one the device has.
func (a *App) send(ctx context.Context, bg string, slots []placed, now time.Time) error {
	names := []string{bg}
	for _, p := range slots {
		names = append(names, p.img)
	}
	if bg != a.bg || !slices.Equal(slots, a.sent) {
		if err := a.api.SetScene(ctx, addonapi.OnPage, sceneOf(bg, slots, a.screen.Size())); err != nil {
			return fmt.Errorf("scene.set: %w", err)
		}
		a.bg, a.sent = bg, slots
	}
	a.pics.drawn(names, now)
	return nil
}

// sceneOf is the canvas: the background, and over it the slots in order.
func sceneOf(bg string, slots []placed, screen image.Point) addonapi.Block {
	w, h := float64(screen.X), float64(screen.Y)
	out := make([]addonapi.Slot, len(slots))
	for i, p := range slots {
		// With an id on the block, the device shows the slot's last picture while it makes the next one.
		b := addonapi.ImageNamed(p.img)
		b.ID = p.id
		out[i] = addonapi.CanvasSlot(p.id, float64(p.r.Min.X)/w, float64(p.r.Min.Y)/h, float64(p.r.Dx())/w, float64(p.r.Dy())/h, b)
		out[i].Press = p.press
	}
	return addonapi.Canvas(bg, "", out...)
}
