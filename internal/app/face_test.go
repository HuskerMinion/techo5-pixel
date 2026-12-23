package app

import (
	"context"
	"encoding/json"
	"image"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/HuskerMinion/techo5-pixel/internal/core"
	"github.com/HuskerMinion/techo5-pixel/render"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

func faceApp(t *testing.T, w, h int) (*App, *fakeAPI) {
	f := &fakeAPI{t: t, screen: image.Pt(w, h)}
	a, err := New(f, addonapi.Welcome{Capabilities: []string{addonapi.CapScreen, addonapi.CapScreenFace},
		Device: addonapi.Device{Width: w, Height: h, TimeZone: "UTC"}}, "")
	if err != nil {
		t.Fatal(err)
	}
	return a, f
}

func faceEvent(a *App, s addonapi.FaceStatus, now time.Time) {
	b, _ := json.Marshal(s)
	a.Event(context.Background(), addonapi.Event{Event: addonapi.EventFaceState, Data: b}, now)
}

var (
	faceShown = addonapi.FaceStatus{Chosen: true, Shown: true, Reason: addonapi.FaceReasonShown}
	faceNight = addonapi.FaceStatus{Chosen: true, Reason: addonapi.FaceReasonNight}
	faceTurn  = addonapi.FaceStatus{Chosen: true, Reason: addonapi.FaceReasonPreempted}
)

// The display draws while it is the home face, with its page never opened, and stops when it is not in view.
func TestTheFaceDrawsWhileItIsInView(t *testing.T) {
	a, f := faceApp(t, 960, 480)
	ctx := context.Background()
	if err := a.Init(ctx, t0); err != nil {
		t.Fatal(err)
	}
	if f.asked != 1 || f.scene.Image == "" {
		t.Fatalf("face.status asked %d times, scene %+v: TECHO5 shows a face only once it has a scene", f.asked, f.scene)
	}
	if a.Step(ctx, t0) != 0 {
		t.Fatal("draws while nobody sees it")
	}
	faceEvent(a, faceShown, t0)
	if a.Step(ctx, t0) == 0 || !a.onFace() {
		t.Fatal("the face is up and nothing is drawn")
	}
	if f.entities[EntityDisplay] != false {
		t.Error("the Display switch is the page's")
	}
	for _, s := range []addonapi.FaceStatus{faceNight, faceTurn, {Chosen: true, Reason: addonapi.FaceReasonOff}, {Reason: addonapi.FaceReasonUnchosen}} {
		faceEvent(a, s, t0)
		puts, scenes := f.puts, f.scenes
		if a.Step(ctx, t0.Add(time.Minute)) != 0 || f.puts != puts || f.scenes != scenes {
			t.Errorf("%s: still drawing", s.Reason)
		}
		faceEvent(a, faceShown, t0.Add(time.Minute))
		if a.Step(ctx, t0.Add(time.Minute)) == 0 {
			t.Errorf("does not come back after %s", s.Reason)
		}
	}
}

// Chosen before the add-on started, it draws from the start.
func TestTheFaceIsAskedForAtTheStart(t *testing.T) {
	a, f := faceApp(t, 960, 480)
	f.face = faceShown
	if err := a.Init(context.Background(), t0); err != nil {
		t.Fatal(err)
	}
	if !a.onFace() {
		t.Error("not taken")
	}
}

// Without the permission (TECHO5 before home faces never gives it) nothing is asked and nothing changes.
func TestNoFaceWithoutThePermission(t *testing.T) {
	a, f := newApp(t, 960, 480)
	f.face = faceShown
	if err := a.Init(context.Background(), t0); err != nil {
		t.Fatal(err)
	}
	faceEvent(a, faceShown, t0)
	if f.asked != 0 || a.visible {
		t.Errorf("asked %d, visible %v", f.asked, a.visible)
	}
}

// A message on the face shows there. It does not open the page, or close anything after it, and the
// clock comes back by itself.
func TestAMessageOnTheFace(t *testing.T) {
	a, f := faceApp(t, 960, 480)
	ctx := context.Background()
	faceEvent(a, faceShown, t0)
	a.Step(ctx, t0)
	cmd(a, CmdMessage, map[string]any{"text": "hi", "seconds": 5.0}, t0)
	a.Step(ctx, t0)
	if !a.showingMsg || f.opens != 0 {
		t.Fatalf("showing %v, %d opens", a.showingMsg, f.opens)
	}
	if a.Step(ctx, t0.Add(6*time.Second)) == 0 || a.showingMsg || f.closes != 0 || a.curScreen != core.Clock {
		t.Error("the clock did not come back")
	}
	// Out of view, a message opens the page as ever. When it is done the page closes, and the face is there.
	faceEvent(a, faceNight, t0.Add(10*time.Second))
	cmd(a, CmdMessage, map[string]any{"text": "hi", "seconds": 5.0}, t0.Add(20*time.Second))
	if f.opens != 1 {
		t.Fatal("the page was not opened")
	}
	shown(a, t0.Add(20*time.Second))
	a.Step(ctx, t0.Add(20*time.Second))
	if a.Step(ctx, t0.Add(26*time.Second)) != 0 || f.closes != 1 {
		t.Fatal("the page was not closed")
	}
	a.Screen(ctx, addonapi.ScreenEvent{Event: addonapi.EventScreenState, State: addonapi.ScreenStateEvent{On: addonapi.OnPage}}, t0.Add(26*time.Second))
	faceEvent(a, faceShown, t0.Add(26*time.Second))
	if a.Step(ctx, t0.Add(26*time.Second)) == 0 {
		t.Error("the face does not come back")
	}
}

// A voice turn hides the face for seconds: what was up is still there. After a night only pins are.
func TestMessagesAfterTheFaceWasAway(t *testing.T) {
	a, _ := faceApp(t, 960, 480)
	ctx := context.Background()
	faceEvent(a, faceShown, t0)
	cmd(a, CmdMessage, map[string]any{"text": "one", "seconds": 600.0}, t0)
	cmd(a, CmdPin, map[string]any{"text": "pinned"}, t0)
	a.Step(ctx, t0)
	faceEvent(a, faceTurn, t0.Add(5*time.Second))
	faceEvent(a, faceShown, t0.Add(15*time.Second))
	a.Step(ctx, t0.Add(15*time.Second))
	if a.queue.Len() != 2 {
		t.Errorf("%d messages after a voice turn, want 2", a.queue.Len())
	}
	faceEvent(a, faceNight, t0.Add(20*time.Second))
	faceEvent(a, faceShown, t0.Add(8*time.Hour))
	a.Step(ctx, t0.Add(8*time.Hour))
	if m, ok := a.queue.Current(t0.Add(8 * time.Hour)); !ok || !m.Hold || a.queue.Len() != 1 {
		t.Errorf("after the night: %d messages, %+v", a.queue.Len(), m)
	}
}

// The face moves a pixel a minute at most, stays on the screen whatever its size, and stands in every
// place of an LED's room, across and down, as long as in any other.
func TestTheFaceMoves(t *testing.T) {
	for _, sz := range [][2]int{{960, 480}, {1280, 800}, {800, 480}, {1024, 600}, {800, 1280}} {
		mw, mh := core.MatrixFor(sz[0], sz[1])
		size, screen := render.Size{W: mw, H: mh}, image.Rect(0, 0, sz[0], sz[1])
		g := faceGrid(size, sz[0], sz[1], 0)
		if full := render.Fill(size, sz[0], sz[1]).Pitch; g.Pitch < full-1 {
			t.Errorf("%v: pitch %d beside the page's %d", sz, g.Pitch, full)
		}
		round := int64(2 * (g.Pitch + 1) * (g.Pitch + 1)) // more than there and back
		at := map[image.Point]int{}
		start := t0.Unix() / 60
		was := faceGrid(size, sz[0], sz[1], start-1)
		for m := start; m < start+round; m++ {
			g := faceGrid(size, sz[0], sz[1], m)
			if r := image.Rect(g.X, g.Y, g.X+g.Pitch*mw, g.Y+g.Pitch*mh); !r.In(screen) {
				t.Fatalf("%v: %v at minute %d is off the screen", sz, r, m)
			}
			dx, dy := g.X-was.X, g.Y-was.Y
			if dx*dx+dy*dy > 1 {
				t.Fatalf("%v: jumped %d,%d", sz, dx, dy)
			}
			was = g
			at[image.Pt(g.X, g.Y)]++
		}
		if want := (g.Pitch + 1) * (g.Pitch + 1); len(at) != want {
			t.Errorf("%v: stood in %d places, want %d", sz, len(at), want)
		}
	}
}

// The whole panel moves: the background with its unlit LEDs, and the tiles, the covers and the arrow with
// it, on every screen. While the text moves it stays, and a move costs no picture of its own while a new
// one is due every minute.
func TestEverythingMovesTogether(t *testing.T) {
	for _, sz := range screenSizes {
		a, f := faceApp(t, sz[0], sz[1])
		ctx := context.Background()
		if err := a.Init(ctx, t0); err != nil {
			t.Fatal(err)
		}
		faceEvent(a, faceShown, t0)
		playing(a, t0)
		var places []image.Point
		var kinds []string
		for now := t0; now.Before(t0.Add(10 * time.Minute)); {
			if a.pushed.At.Before(now.Add(-5 * time.Minute)) {
				playing(a, now)
			}
			now = now.Add(a.Step(ctx, now))
			g := a.grid(now, false)
			if p := image.Pt(g.X, g.Y); len(places) == 0 || places[len(places)-1] != p {
				if a.scroll != nil && a.scroll.pos > 0 {
					t.Fatal("moved while the text was moving")
				}
				places = append(places, p)
			}
			for _, s := range f.scene.Slots {
				r := boxOf(s, f.screen).Sub(image.Pt(g.X, g.Y))
				if r.Min.X%g.Pitch != 0 || r.Min.Y%g.Pitch != 0 || r.Dx()%g.Pitch != 0 || r.Dy()%g.Pitch != 0 {
					t.Fatalf("%s at %v is not on the LEDs at %v", s.ID, r, g)
				}
				if !slices.Contains(kinds, s.ID) {
					kinds = append(kinds, s.ID)
				}
			}
		}
		if len(places) < 6 || !slices.Contains(kinds, "tile_0") || !slices.Contains(kinds, coverLeft) || !slices.Contains(kinds, navNext) {
			t.Errorf("%v: %d places in 10 minutes, with %v", sz, len(places), kinds)
		}
		// The background really is drawn there: its margin is black up to the first LED.
		if x := far(f.composed(t), panelNow(a, t0.Add(10*time.Minute)), a.grid(t0.Add(10*time.Minute), false).Pitch); a.scroll == nil && x > 80 {
			t.Errorf("%v: the picture is %.1f off its place", sz, x)
		}
	}
}

// panelNow is the clock drawn where the LEDs are.
func panelNow(a *App, now time.Time) *image.RGBA {
	dst := image.NewRGBA(a.screen)
	render.Panel(dst, render.Frame(a.matrix, a.clock(now), 0), a.grid(now, false), render.Round)
	return dst
}

// An hour of the clock as the face: two pictures a minute, the colon lit and dark, moving and all.
func TestAnHourOfTheFace(t *testing.T) {
	a, f := faceApp(t, 960, 480)
	ctx := context.Background()
	temp := 41.0
	f.weather = addonapi.Weather{Available: true, Updated: t0.Format(time.RFC3339), Current: &addonapi.WeatherCurrent{Condition: "rainy", Temperature: &temp}}
	if err := a.Init(ctx, t0); err != nil {
		t.Fatal(err)
	}
	a.set.ShowInfo = false
	faceEvent(a, faceShown, t0)
	stepFor(t, a, t0, t0.Add(time.Hour))
	if f.puts > 130 {
		t.Errorf("%d pictures in an hour", f.puts)
	}
	t.Logf("%d pictures, %d scenes, %d bytes", f.puts, f.scenes, f.bytes)
}

// addon.json asks for what the face needs and nothing the device refuses beside it.
func TestThePermissions(t *testing.T) {
	b, err := os.ReadFile("../../addon.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct {
		Capabilities []string          `json:"capabilities"`
		Settings     addonapi.Settings `json:"settings"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	want := []string{"entities", "commands", "settings", "screen", "screen.full", "screen.face", "weather.read", "radio.control"}
	if !slices.Equal(m.Capabilities, want) {
		t.Errorf("capabilities %v", m.Capabilities)
	}
	options := map[string][]string{}
	for _, f := range m.Settings.Fields {
		options[f.Key] = f.Options
	}
	if !slices.Equal(options[core.KeyMusic], []string{core.MusicOff, core.MusicRotation, core.MusicPriority}) ||
		!slices.Equal(options[core.KeyShape], []string{core.ShapeRound, core.ShapeSquare}) ||
		!slices.Equal(options[core.KeyIconSize], []string{core.IconSmall, core.IconLarge}) {
		t.Errorf("options %v", options)
	}
}
