package app

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/HuskerMinion/techo5-pixel/internal/core"
	"github.com/HuskerMinion/techo5-pixel/render"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// device draws the add-on's scenes as TECHO5 does: a picture is decoded away from drawing, one at a time,
// 8 at once and then 2 a second, and until it is ready its place is gray.
type device struct {
	f       *fakeAPI
	ready   map[uint64]time.Time
	had     map[string]bool // slots that showed a picture once, by size
	left    float64
	at      time.Time
	until   time.Time
	decodes int
	big     time.Duration // to decode a whole screen
}

// Before anything moves the display is up a while, and what it needs has been drawn: from then on a song
// or a message that comes shows no gray at all.
func TestNoGrayOnceTheDisplayIsUp(t *testing.T) {
	for _, sz := range screenSizes {
		a, f := newApp(t, sz[0], sz[1])
		ctx := context.Background()
		if err := a.Init(ctx, t0); err != nil {
			t.Fatal(err)
		}
		a.canFace = true
		a.faceStatus(ctx, addonapi.FaceStatus{Chosen: true, Shown: true}, t0)
		d := newDevice(f, t0)
		next := t0
		for now := t0; now.Before(t0.Add(3 * time.Minute)); now = now.Add(5 * time.Millisecond) {
			switch now.Sub(t0) {
			case 7 * time.Second:
				cmd(a, CmdScreen, map[string]any{"name": "ev", "text": "The car is charging and will be done at 7", "icon": "car"}, now)
			case 20 * time.Second:
				cmd(a, CmdMessage, map[string]any{"text": "Dinner is ready in the kitchen", "icon": "bell", "flash": true}, now)
			case 28 * time.Second:
				playing(a, now)
			case 80 * time.Second:
				cmd(a, CmdMessage, map[string]any{"text": "The washer is done, please empty it", "effect": "rainbow"}, now)
			}
			if !now.Before(next) || now.Sub(t0)%time.Second == 0 {
				next = now.Add(a.Step(ctx, now))
			}
			if gray := d.draw(now); len(gray) > 0 && now.Sub(t0) > 400*time.Millisecond {
				t.Fatalf("%v: gray at %v: %v", sz, now.Sub(t0), gray)
			}
		}
	}
}

func newDevice(f *fakeAPI, now time.Time) *device {
	return &device{f: f, ready: map[uint64]time.Time{}, had: map[string]bool{}, left: 8, at: now, big: 250 * time.Millisecond}
}

func (d *device) has(name string, now time.Time) bool {
	k := d.f.sums[name]
	if at, ok := d.ready[k]; ok {
		return !now.Before(at)
	}
	d.left = min(8, d.left+now.Sub(d.at).Seconds()*2)
	d.at = now
	if d.left < 1 {
		return false
	}
	d.left--
	d.decodes++
	took := 30 * time.Millisecond
	if len(name) > 7 && name[:7] == "matrix_" {
		took = d.big
	}
	if d.until.Before(now) {
		d.until = now
	}
	d.until = d.until.Add(took)
	d.ready[k] = d.until
	return false
}

// draw draws the scene now, and is the slots seen without their picture: those not under a later one. A
// cover or the arrow may show the slot's last picture meanwhile, as TECHO5 does; a letter must be its own.
func (d *device) draw(now time.Time) (gray []string) {
	d.has(d.f.scene.Image, now)
	slots := d.f.scene.Slots
	ok := make([]bool, len(slots))
	for i, s := range slots {
		ok[i] = d.has(s.Block.Name, now)
		if len(s.ID) > 5 && s.ID[:5] == "tile_" {
			continue
		}
		slot := fmt.Sprint(s.ID, s.Block.ID, s.Box[2:])
		d.had[slot] = d.had[slot] || ok[i]
		ok[i] = d.had[slot]
	}
	for i, s := range slots {
		hidden := ok[i]
		for j := i + 1; j < len(slots) && !hidden; j++ {
			hidden = ok[j] && slots[j].Box == s.Box
		}
		if !hidden {
			gray = append(gray, s.ID)
		}
	}
	return gray
}

// composed is the scene's pixels.
func (f *fakeAPI) composed(t *testing.T) *image.RGBA {
	t.Helper()
	pic := func(name string) image.Image {
		m, err := jpeg.Decode(bytes.NewReader(f.images[name]))
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	dst := image.NewRGBA(image.Rectangle{Max: f.screen})
	draw.Draw(dst, dst.Rect, pic(f.scene.Image), image.Point{}, draw.Src)
	for _, s := range f.scene.Slots {
		r := boxOf(s, f.screen)
		p := pic(s.Block.Name)
		if p.Bounds().Size() != r.Size() {
			t.Fatalf("slot %s is %v, its picture %v: the device would scale it", s.ID, r.Size(), p.Bounds().Size())
		}
		draw.Draw(dst, r, p, p.Bounds().Min, draw.Src)
	}
	return dst
}

func boxOf(s addonapi.Slot, screen image.Point) image.Rectangle {
	w, h := float64(screen.X), float64(screen.Y)
	return image.Rect(int(math.Round(s.Box[0]*w)), int(math.Round(s.Box[1]*h)), int(math.Round((s.Box[0]+s.Box[2])*w)), int(math.Round((s.Box[1]+s.Box[3])*h)))
}

// far is how much two pictures differ, the mean over the worst LED-sized square.
func far(a, b *image.RGBA, p int) float64 {
	worst := 0.0
	for y := 0; y+p <= a.Rect.Dy(); y += p {
		for x := 0; x+p <= a.Rect.Dx(); x += p {
			sum := 0
			for dy := 0; dy < p; dy++ {
				for dx := 0; dx < p; dx++ {
					c, e := a.RGBAAt(x+dx, y+dy), b.RGBAAt(x+dx, y+dy)
					for _, v := range [3]int{int(c.R) - int(e.R), int(c.G) - int(e.G), int(c.B) - int(e.B)} {
						sum += max(v, -v)
					}
				}
			}
			worst = max(worst, float64(sum)/float64(3*p*p))
		}
	}
	return worst
}

var screenSizes = [][2]int{{960, 480}, {1280, 800}}

const title = "A long song title that goes round"

func playing(a *App, now time.Time) {
	cmd(a, CmdMusic, map[string]any{"source": "KXYZ 90.3 FM", "title": title, "artist": "The Example Band", "playing": true}, now)
}

// Text goes one LED at a time, ten a second, with no gray box ever, and nothing but the pieces of text
// that come in is sent. What the device shows is the panel with the text there.
func TestTextMovesOneLEDAtATime(t *testing.T) {
	for _, sz := range screenSizes {
		for _, how := range []string{"music", "message", "flash", "blink", "face", "square", "large", "large flash"} {
			t.Run(fmt.Sprintf("%d/%s", sz[0], how), func(t *testing.T) {
				a, f := newApp(t, sz[0], sz[1])
				ctx := context.Background()
				a.set.Square = how == "square"
				a.set.Music = core.MusicPriority
				if err := a.Init(ctx, t0); err != nil {
					t.Fatal(err)
				}
				if how == "face" {
					a.canFace = true
					a.faceStatus(ctx, addonapi.FaceStatus{Chosen: true, Shown: true}, t0)
				} else {
					shown(a, t0)
				}
				var scr render.Screen
				switch how {
				case "message", "flash", "blink", "large", "large flash":
					args := map[string]any{"text": title, "icon": "washer", "color": "orange", "seconds": 60.0}
					if strings.HasPrefix(how, "large") {
						args["icon"] = "sun,large"
					}
					if strings.HasSuffix(how, "flash") {
						args["flash"] = true
					}
					if how == "blink" {
						args["effect"] = "blink"
					}
					cmd(a, CmdMessage, args, t0)
					if m, ok := a.queue.Current(t0); ok && how == "large" {
						scr = a.messageScreen(m)
					}
				default:
					playing(a, t0)
					scr, _ = a.music(t0)
				}
				d := newDevice(f, t0)
				pos, first, moved := 0, time.Time{}, 0
				var lastMove time.Time
				next, puts := t0, 0
				for now := t0; now.Before(t0.Add(25 * time.Second)); now = now.Add(5 * time.Millisecond) {
					if !now.Before(next) {
						next = now.Add(a.Step(ctx, now))
						if a.scroll == nil {
							t.Fatalf("nothing moves at %v", now.Sub(t0))
						}
						if n := a.scroll.pos; n != pos && n != 0 {
							if n != pos+1 {
								t.Fatalf("from %d to %d", pos, n)
							}
							if first.IsZero() {
								first, puts = now, f.puts
							} else if gap := now.Sub(lastMove); gap < 95*time.Millisecond || gap > 110*time.Millisecond && pos != 0 {
								t.Fatalf("%v between two LEDs at %d", gap, n)
							}
							lastMove = now
							moved++
							if scr != nil && n%17 == 3 {
								look := a.grid(now, false)
								shape := render.Round
								if a.set.Square {
									shape = render.Square
								}
								want := image.NewRGBA(a.screen)
								render.Panel(want, render.Scrolled(a.matrix, scr, 0, n), look, shape)
								if x := far(f.composed(t), want, look.Pitch); x > 25 {
									t.Fatalf("at %d the picture is %.1f off", n, x)
								}
							}
						}
						pos = a.scroll.pos
					}
					if gray := d.draw(now); len(gray) > 0 && now.Sub(t0) > 400*time.Millisecond {
						t.Fatalf("gray at %v, %d LEDs along: %v", now.Sub(t0), pos, gray)
					}
				}
				if first.IsZero() || first.Sub(t0) > 5*time.Second {
					t.Errorf("first moved after %v", first.Sub(t0))
				}
				if moved < 190 {
					t.Errorf("%d LEDs in 25 s", moved)
				}
				if n := f.puts - puts; n > a.scroll.m.Tiles()+4 {
					t.Errorf("%d pictures sent for %d tiles", n, a.scroll.m.Tiles())
				}
				t.Logf("starts after %v; %d scenes, %d pictures, %d bytes, %d decoded", first.Sub(t0), f.scenes, f.puts, f.bytes, d.decodes)
			})
		}
	}
}

// A device slower than hoped, or one with other things to decode, holds the text up; it never skips.
func TestTextWaitsForItsTiles(t *testing.T) {
	a, _ := newApp(t, 960, 480)
	ctx := context.Background()
	a.set.Music = core.MusicPriority
	shown(a, t0)
	playing(a, t0)
	a.pics.left, a.pics.at = -6, t0 // it has six pictures waiting already
	pos := 0
	for now := t0; now.Before(t0.Add(30 * time.Second)); {
		now = now.Add(a.Step(ctx, now))
		if n := a.scroll.pos; n != pos && n != pos+1 {
			t.Fatalf("from %d to %d", pos, n)
		}
		pos = a.scroll.pos
		if pos > 0 && now.Sub(t0) < 4*time.Second {
			t.Fatal("moved before its tiles could be there")
		}
	}
	if pos == 0 {
		t.Fatal("never moved")
	}
}

// Nothing is sent while nothing moves, but for the clock.
func TestNothingIsSentWhileNothingMoves(t *testing.T) {
	a, f := newApp(t, 960, 480)
	ctx := context.Background()
	if err := a.Init(ctx, t0); err != nil {
		t.Fatal(err)
	}
	a.set.Music = core.MusicPriority
	shown(a, t0)
	cmd(a, CmdMusic, map[string]any{"title": "Short", "playing": true}, t0)
	now := stepFor(t, a, t0, t0.Add(6*time.Second))
	puts, scenes := f.puts, f.scenes
	now = stepFor(t, a, now, now.Add(time.Minute))
	if f.puts != puts+0 && f.puts > puts+4 || f.scenes > scenes+240 {
		t.Errorf("%d pictures and %d scenes in a still minute", f.puts-puts, f.scenes-scenes)
	}
	cmd(a, CmdMusic, map[string]any{"playing": false}, now)
	stepFor(t, a, now, now.Add(2*time.Second))
	puts = f.puts
	stepFor(t, a, now.Add(2*time.Second), now.Add(62*time.Second))
	// Two a minute: the colon lit and dark.
	if n := f.puts - puts; n > 4 {
		t.Errorf("the clock sent %d pictures in a minute", n)
	}
}

// Music in the rotation stays until its title has gone round once, then the rotation goes on. With
// priority it rests between passes.
func TestMusicStaysForOnePass(t *testing.T) {
	a, _ := newApp(t, 960, 480)
	ctx := context.Background()
	shown(a, t0)
	playing(a, t0)
	var came, went time.Time
	passes := 0
	for now := t0; went.IsZero() && now.Before(t0.Add(3*time.Minute)); {
		now = now.Add(a.Step(ctx, now))
		switch {
		case a.curScreen == core.Music:
			if came.IsZero() {
				came = now
			}
			passes = a.scroll.passes
		case !came.IsZero():
			went = now
		}
	}
	pass := time.Duration(render.Period(a.matrix, render.Music{Title: title, Artist: "The Example Band", Playing: true})) * core.ScrollEvery
	if passes != 1 || went.Sub(came) < pass || went.Sub(came) > pass+5*time.Second {
		t.Errorf("music was up %v, %d times round; once takes %v", went.Sub(came), passes, pass)
	}

	a.set.Music = core.MusicPriority
	now := stepFor(t, a, went, went.Add(pass+5*time.Second))
	if a.curScreen != core.Music || a.scroll.passes != 1 || a.scroll.pos != 0 || a.nextShown {
		t.Fatalf("priority: %v, %+v", a.curScreen, a.scroll)
	}
	stepFor(t, a, now, now.Add(5*time.Second))
	if a.scroll.pos != 0 {
		t.Error("no rest between passes")
	}
	stepFor(t, a, now, now.Add(20*time.Second))
	if a.scroll.pos == 0 {
		t.Error("never goes round again")
	}
	// A message still wins.
	cmd(a, CmdMessage, map[string]any{"text": "hi"}, now.Add(20*time.Second))
	a.Step(ctx, now.Add(20*time.Second))
	if !a.showingMsg {
		t.Error("the message waits for the music")
	}
}

// The arrow is on the scene only while a tap on it is sure to arrive: a tap is dropped by TECHO5 when a
// newer scene is there, so not while the text moves. Swipes go through at any time.
func TestTheArrowIsThereWhenATapArrives(t *testing.T) {
	a, f := newApp(t, 960, 480)
	ctx := context.Background()
	shown(a, t0)
	playing(a, t0)
	arrow := func() bool {
		for _, s := range f.scene.Slots {
			if s.ID == navNext && s.Press {
				return true
			}
		}
		return false
	}
	still, moving := 0, 0
	for now := t0; now.Before(t0.Add(time.Minute)); {
		scenes := f.scenes
		w := a.Step(ctx, now)
		if a.scroll != nil && a.scroll.pos > 0 {
			moving++
			if arrow() {
				t.Fatal("an arrow while the text moves")
			}
		} else {
			still++
			if !arrow() {
				t.Fatalf("no arrow at rest, at %v", now.Sub(t0))
			}
			if a.scroll == nil && f.scenes > scenes+1 {
				t.Fatal("more than one scene a look")
			}
		}
		now = now.Add(w)
	}
	if still == 0 || moving == 0 {
		t.Fatalf("still %d moving %d", still, moving)
	}
	for a.scroll == nil || a.scroll.pos == 0 {
		a.move(t0.Add(time.Minute), 1)
		stepFor(t, a, t0.Add(time.Minute), t0.Add(time.Minute+5*time.Second))
	}
	was := a.curScreen
	a.Screen(ctx, addonapi.ScreenEvent{Event: addonapi.EventSwipe, Swipe: addonapi.SwipeEvent{Direction: "left"}}, t0.Add(66*time.Second))
	if a.curScreen == was {
		t.Error("a swipe while the text moves did nothing")
	}
}

// Round or square changes the picture on the screen at once.
func TestShapeChangesAtOnce(t *testing.T) {
	a, f := newApp(t, 960, 480)
	ctx := context.Background()
	shown(a, t0)
	a.Step(ctx, t0)
	was := bytes.Clone(f.images[f.scene.Image])
	a.Event(ctx, addonapi.Event{Event: addonapi.EventSettings, Data: []byte(`{"values":{"pixel_shape":"square"}}`)}, t0)
	a.Step(ctx, t0)
	if bytes.Equal(was, f.images[f.scene.Image]) {
		t.Error("the same picture")
	}
}

// BenchmarkMinute is a minute of a song with a long title, for what it costs this machine to make and what
// is sent.
func BenchmarkMinute(b *testing.B) {
	for i := 0; i < b.N; i++ {
		f := &fakeAPI{}
		a, err := New(f, addonapi.Welcome{Device: addonapi.Device{Width: 960, Height: 480, TimeZone: "UTC"}}, "")
		if err != nil {
			b.Fatal(err)
		}
		a.set.Music = core.MusicPriority
		shown(a, t0)
		playing(a, t0)
		for now := t0; now.Before(t0.Add(time.Minute)); {
			now = now.Add(a.Step(context.Background(), now))
		}
		b.ReportMetric(float64(f.bytes), "picture-bytes")
		b.ReportMetric(float64(f.puts), "pictures")
		b.ReportMetric(float64(f.scenes), "scenes")
	}
}
