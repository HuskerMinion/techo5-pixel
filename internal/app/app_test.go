package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"hash/fnv"
	"image"
	"image/color"
	"log"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/HuskerMinion/techo5-pixel/internal/core"
	"github.com/HuskerMinion/techo5-pixel/render"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

type fakeAPI struct {
	puts       int
	opens      int
	closes     int
	openErr    error
	putErr     error
	entities   map[string]any
	replies    []bool
	replyTexts []string
	weather    addonapi.Weather
	radio      addonapi.RadioState

	// What the device holds, checked as it checks it.
	t      *testing.T
	screen image.Point
	images map[string][]byte
	sums   map[string]uint64
	scene  addonapi.Block
	scenes int
	bytes  int // of pictures sent
	face   addonapi.FaceStatus
	asked  int // face.status
}

func (f *fakeAPI) SetScene(_ context.Context, on string, root addonapi.Block) error {
	f.scenes++
	if f.t == nil {
		return nil
	}
	if err := addonapi.ValidCanvas(root, addonapi.LookOptions{Width: f.screen.X, Height: f.screen.Y, Face: true, Full: true}, nil); err != nil {
		f.t.Fatalf("a scene TECHO5 refuses: %v", err)
	}
	for _, n := range sceneImages(root) {
		if f.images[n] == nil {
			f.t.Fatalf("the scene shows %q, which was not put", n)
		}
	}
	f.scene = root
	return nil
}

// sceneImages is the names of a canvas's pictures, in the order they are drawn.
func sceneImages(root addonapi.Block) []string {
	out := []string{root.Image}
	for _, s := range root.Slots {
		out = append(out, s.Block.Name)
	}
	return out
}

func (f *fakeAPI) OpenScreen(context.Context) error  { f.opens++; return f.openErr }
func (f *fakeAPI) CloseScreen(context.Context) error { f.closes++; return nil }
func (f *fakeAPI) FaceStatus(context.Context) (addonapi.FaceStatus, error) {
	f.asked++
	return f.face, nil
}
func (f *fakeAPI) PutImage(_ context.Context, name string, b []byte) (addonapi.ImageBudget, error) {
	f.puts++
	if f.putErr != nil {
		return addonapi.ImageBudget{}, f.putErr
	}
	if err := addonapi.ImageBytes(b); err != nil {
		return addonapi.ImageBudget{}, err
	}
	if f.images == nil {
		f.images, f.sums = map[string][]byte{}, map[string]uint64{}
	}
	h := fnv.New64a()
	_, _ = h.Write(b)
	f.sums[name] = h.Sum64()
	f.images[name] = bytes.Clone(b)
	f.bytes += len(b)
	used := 0
	for _, d := range f.images {
		w, h, _ := addonapi.ImageDimensions(d)
		used += addonapi.ImageCost(w, h, len(d))
	}
	if f.t != nil && (used > addonapi.MaxImageBudget || len(f.images) > addonapi.MaxImageNames || !addonapi.ValidName(name)) {
		f.t.Fatalf("image.put %s refused: %d pictures, %d bytes", name, len(f.images), used)
	}
	return addonapi.ImageBudget{Used: used, Budget: addonapi.MaxImageBudget}, nil
}
func (f *fakeAPI) DropImage(_ context.Context, name string) (addonapi.ImageBudget, error) {
	if f.images[name] == nil {
		return addonapi.ImageBudget{}, errors.New("no such image")
	}
	if f.t != nil {
		for _, n := range sceneImages(f.scene) {
			if n == name {
				f.t.Fatalf("dropped %q while it is shown", name)
			}
		}
	}
	delete(f.images, name)
	return addonapi.ImageBudget{}, nil
}
func (f *fakeAPI) SetEntity(_ context.Context, id string, s any) error {
	if f.entities == nil {
		f.entities = map[string]any{}
	}
	f.entities[id] = s
	return nil
}
func (f *fakeAPI) ReplyCommand(_ context.Context, _ uint64, ok bool, text string) error {
	f.replies = append(f.replies, ok)
	f.replyTexts = append(f.replyTexts, text)
	return nil
}
func (f *fakeAPI) WeatherGet(context.Context) (addonapi.Weather, error) { return f.weather, nil }
func (f *fakeAPI) RadioStatus(context.Context) (addonapi.RadioState, error) {
	return f.radio, nil
}

var t0 = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

// fakeRender records the screens drawn and draws a matrix that changes with the clock's second only.
func fakeRender(t *testing.T) *[]render.Screen {
	var seen []render.Screen
	oldF, oldP, oldI := frameFn, panelFn, hasIconFn
	t.Cleanup(func() { frameFn, panelFn, hasIconFn = oldF, oldP, oldI })
	frameFn = func(size render.Size, s render.Screen, d time.Duration) *image.RGBA {
		seen = append(seen, s)
		m := image.NewRGBA(image.Rect(0, 0, size.W, size.H))
		if c, ok := s.(render.Clock); ok {
			m.Pix[0] = uint8(c.Now.Second())
		}
		return m
	}
	panelFn = func(dst, m *image.RGBA, _ render.Grid, _ render.Shape) { dst.Pix[0] = m.Pix[0] }
	hasIconFn = func(n string, _ bool) bool { return slices.Contains([]string{"sun", "cloud", "bell", "rain"}, n) }
	return &seen
}

func newApp(t *testing.T, w, h int) (*App, *fakeAPI) {
	f := &fakeAPI{t: t, screen: image.Pt(w, h)}
	a, err := New(f, addonapi.Welcome{Device: addonapi.Device{Width: w, Height: h, TimeZone: "UTC"}}, "")
	if err != nil {
		t.Fatal(err)
	}
	return a, f
}

func shown(a *App, now time.Time) {
	a.Screen(context.Background(), addonapi.ScreenEvent{Event: addonapi.EventScreenState, State: addonapi.ScreenStateEvent{On: addonapi.OnPage, Shown: true}}, now)
}

func cmd(a *App, c string, args map[string]any, now time.Time) {
	checkDeclared(c, args)
	a.command(context.Background(), addonapi.CommandEvent{Call: 1, Command: c, Args: args}, now)
}

func TestSizeChoice(t *testing.T) {
	a, _ := newApp(t, 960, 480)
	if a.matrix != render.Show5 {
		t.Fatal(a.matrix)
	}
	a, _ = newApp(t, 1280, 800)
	if a.matrix != render.Show8 {
		t.Fatal(a.matrix)
	}
	if _, err := New(&fakeAPI{}, addonapi.Welcome{}, ""); err == nil {
		t.Fatal("a Dot has no screen")
	}
}

func TestStillClockDrawsOncePerSecondAndNeverUnchanged(t *testing.T) {
	fakeRender(t)
	a, f := newApp(t, 960, 480)
	ctx := context.Background()
	if w := a.Step(ctx, t0); w != 0 || f.puts != 0 {
		t.Fatal("nothing is drawn while the page is out of view")
	}
	shown(a, t0)
	if f.entities[EntityDisplay] != true {
		t.Fatal("the switch follows the page")
	}
	a.Step(ctx, t0.Add(-time.Second))
	stepFor(t, a, t0.Add(-900*time.Millisecond), t0.Add(-10*time.Millisecond))
	f.puts = 0
	wait := a.Step(ctx, t0.Add(100*time.Millisecond))
	if f.puts != 1 || wait != 900*time.Millisecond {
		t.Fatalf("puts %d wait %v: still screens wait for the next second", f.puts, wait)
	}
	a.Step(ctx, t0.Add(500*time.Millisecond)) // same second: same matrix
	if f.puts != 1 {
		t.Fatal("an unchanged frame was sent again")
	}
	a.Step(ctx, t0.Add(1100*time.Millisecond))
	if f.puts != 2 {
		t.Fatal("a new second draws")
	}
}

func TestMessageFlowQueueScrollFlashAndResume(t *testing.T) {
	seen := fakeRender(t)
	a, f := newApp(t, 960, 480)
	ctx := context.Background()
	// A message with the page closed brings it up.
	cmd(a, CmdMessage, map[string]any{"text": "Front door", "icon": "bell", "color": "red", "flash": true, "seconds": 4.0, "repeat": 2.0}, t0)
	if f.opens != 1 || !a.forMessage || a.queue.Len() != 1 {
		t.Fatalf("opens %d forMessage %v len %d", f.opens, a.forMessage, a.queue.Len())
	}
	shown(a, t0)
	if w := a.Step(ctx, t0); w > core.AnimEvery {
		t.Fatalf("a flashing border runs at animation speed, got %v", w)
	}
	if m, ok := (*seen)[len(*seen)-1].(render.Message); !ok || m.Text != "Front door" || m.Icon != "bell" || !m.Flash || m.Color.R != 255 {
		t.Fatalf("drawn: %#v", (*seen)[len(*seen)-1])
	}
	// Two showings of 4 s, then the rotation resumes and the page closes (it was opened for the message).
	a.Step(ctx, t0.Add(5*time.Second))
	if _, ok := (*seen)[len(*seen)-1].(render.Message); !ok || f.closes != 0 {
		t.Fatal("second showing")
	}
	a.Step(ctx, t0.Add(8*time.Second))
	if f.closes != 1 {
		t.Fatal("page opened for a message closes after it")
	}
}

func TestMessageKeepsPageOpenWhenAlreadyUp(t *testing.T) {
	seen := fakeRender(t)
	a, f := newApp(t, 960, 480)
	ctx := context.Background()
	shown(a, t0)
	cmd(a, CmdMessage, map[string]any{"text": "A long message that scrolls across"}, t0)
	if f.opens != 0 {
		t.Fatal("already up")
	}
	if w := a.Step(ctx, t0); w > core.ScrollEvery || a.scroll == nil {
		t.Fatalf("scrolling text animates: %v", w)
	}
	// 34 letters with no time of its own: up until the text has gone round once.
	pass := core.PassTime(render.Period(a.matrix, render.Message{Text: "A long message that scrolls across"}))
	a.Step(ctx, t0.Add(11*time.Second))
	if _, ok := (*seen)[len(*seen)-1].(render.Message); !ok || pass < 20*time.Second {
		t.Fatalf("gone after 11 s, one pass takes %v", pass)
	}
	a.Step(ctx, t0.Add(pass))
	if _, ok := (*seen)[len(*seen)-1].(render.Clock); !ok || f.closes != 0 {
		t.Fatalf("clock resumes, page stays: %#v closes %d", (*seen)[len(*seen)-1], f.closes)
	}
	// A short message does not animate.
	cmd(a, CmdMessage, map[string]any{"text": "hi"}, t0.Add(time.Minute))
	if w := a.Step(ctx, t0.Add(time.Minute)); w != time.Second || a.scroll != nil {
		t.Fatal("short still message at animation speed")
	}
}

func TestQueueCapDismissAndRefusal(t *testing.T) {
	fakeRender(t)
	a, f := newApp(t, 960, 480)
	shown(a, t0)
	for i := 0; i < 10; i++ {
		cmd(a, CmdMessage, map[string]any{"text": "m"}, t0)
	}
	cmd(a, CmdMessage, map[string]any{"text": "eleventh"}, t0)
	if a.queue.Len() != 10 || f.replies[len(f.replies)-1] {
		t.Fatalf("cap: len %d replies %v", a.queue.Len(), f.replies)
	}
	cmd(a, CmdDismiss, nil, t0)
	if a.queue.Len() != 9 {
		t.Fatal("dismiss")
	}
	cmd(a, CmdMessage, map[string]any{}, t0)
	if f.replies[len(f.replies)-1] {
		t.Fatal("a message needs text")
	}
	// The screen cannot be brought up: the message is dropped and HA is told.
	a2, f2 := newApp(t, 960, 480)
	f2.openErr = addonapi.Errorf(addonapi.CodeBusy, "nobody asked")
	cmd(a2, CmdMessage, map[string]any{"text": "x"}, t0)
	if a2.queue.Len() != 0 || f2.replies[0] {
		t.Fatal("message kept though the screen would not open")
	}
}

func TestMusicOnlyWhilePlayingAndFromRadioOrPush(t *testing.T) {
	a, _ := newApp(t, 960, 480)
	fakeRender(t)
	if _, ok := a.music(t0); ok {
		t.Fatal("nothing plays")
	}
	a.radio = addonapi.RadioState{Playing: true, Station: "KXYZ", Title: "Song", Artist: "Band"}
	if m, ok := a.music(t0); !ok || m.Title != "Song" || m.Progress >= 0 {
		t.Fatalf("radio: %+v", m)
	}
	cmd(a, CmdMusic, map[string]any{"source": "Plex", "title": "T", "artist": "A", "progress": 50.0}, t0)
	if m, _ := a.music(t0); m.Source != "Plex" || m.Progress != 0.5 {
		t.Fatalf("push wins: %+v", m)
	}
	if m, _ := a.music(t0.Add(musicStale + time.Second)); m.Source != "KXYZ" {
		t.Fatal("a stale push falls back to the radio")
	}
	cmd(a, CmdMusic, map[string]any{"playing": false}, t0)
	a.radio.Playing = false
	if _, ok := a.music(t0); ok {
		t.Fatal("stopped")
	}
	cmd(a, CmdMusic, map[string]any{"playing": true}, t0)
	if _, ok := a.music(t0); ok {
		t.Fatal("music with nothing to show is an empty screen")
	}
}

func TestInfoRowsWeatherIconAndCap(t *testing.T) {
	fakeRender(t)
	a, _ := newApp(t, 960, 480)
	temp, hum := 71.6, 40.0
	a.weather = addonapi.Weather{Available: true, Units: "F", Current: &addonapi.WeatherCurrent{Condition: "rainy", Temperature: &temp, Humidity: &hum}}
	c := a.clock(t0)
	if c.WeatherIcon != "rain" || c.Temp != "72°" {
		t.Fatalf("%+v", c)
	}
	for i := 1; i <= 6; i++ {
		cmd(a, CmdInfo, map[string]any{"row": float64(i), "text": "21.5°C", "icon": "bell"}, t0)
	}
	rows := a.infoRows()
	if len(rows) != 4 || rows[0].Icon != "rain" {
		t.Fatalf("Show 5 shows 4 rows, weather first: %+v", rows)
	}
	b, _ := newApp(t, 1280, 800)
	b.rows = a.rows
	if len(b.infoRows()) != 5 {
		t.Fatal("Show 8 shows 5 rows")
	}
	cmd(a, CmdInfoClear, nil, t0)
	cmd(a, CmdInfo, map[string]any{"row": 9.0, "text": "x"}, t0)
	if len(a.infoRows()) != 1 {
		t.Fatal("clear and bad row")
	}
}

func TestDisplaySwitchAndPageLeft(t *testing.T) {
	fakeRender(t)
	a, f := newApp(t, 960, 480)
	ctx := context.Background()
	a.entity(ctx, addonapi.EntityCommand{ID: EntityDisplay, State: true}, t0)
	if f.opens != 1 {
		t.Fatal("switch on opens the page")
	}
	shown(a, t0)
	cmd(a, CmdMessage, map[string]any{"text": "x"}, t0)
	a.entity(ctx, addonapi.EntityCommand{ID: EntityDisplay, State: false}, t0)
	if f.closes != 1 || f.entities[EntityDisplay] != false {
		t.Fatal("switch off releases the screen")
	}
	a.Screen(ctx, addonapi.ScreenEvent{Event: addonapi.EventScreenState, State: addonapi.ScreenStateEvent{On: addonapi.OnPage}}, t0)
	if a.visible || a.queue.Len() != 0 || a.Step(ctx, t0) != 0 {
		t.Fatal("left the page: nothing drawn, messages dropped")
	}
	a.entity(ctx, addonapi.EntityCommand{ID: EntityQuickText, State: "Hello"}, t0)
	if f.opens != 2 || a.queue.Len() != 1 || f.entities[EntityQuickText] != "" {
		t.Fatal("quick text is a message")
	}
}

func TestRotationDrawsInfoAfterRotateSeconds(t *testing.T) {
	seen := fakeRender(t)
	a, _ := newApp(t, 960, 480)
	ctx := context.Background()
	cmd(a, CmdInfo, map[string]any{"row": 1.0, "text": "21°C"}, t0)
	shown(a, t0)
	a.Step(ctx, t0)
	if _, ok := (*seen)[len(*seen)-1].(render.Clock); !ok {
		t.Fatal("clock first")
	}
	wait := a.Step(ctx, t0.Add(9500*time.Millisecond))
	if wait > 500*time.Millisecond {
		t.Fatalf("wakes for the rotation: %v", wait)
	}
	a.Step(ctx, t0.Add(10*time.Second))
	if _, ok := (*seen)[len(*seen)-1].(render.Info); !ok {
		t.Fatal("info after 10 s")
	}
}

func TestSettingsEventChangesRotation(t *testing.T) {
	a, _ := newApp(t, 960, 480)
	ev := addonapi.Event{Event: addonapi.EventSettings, Data: []byte(`{"values":{"rotate_seconds":20,"clock_format":"24"}}`)}
	a.Event(context.Background(), ev, t0)
	if a.set.Rotate != 20*time.Second || !a.set.Use24h(false) {
		t.Fatalf("%+v", a.set)
	}
}

// An add-on started before the device's first forecast picks the weather up when it asks again, and a
// fresh forecast is not asked for again.
func TestWeatherIsAskedAgainWhileMissing(t *testing.T) {
	a, f := newApp(t, 1280, 800)
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	f.weather = addonapi.Weather{Available: false}
	a.RefreshWeather(context.Background(), now)
	if a.weather.Available {
		t.Fatal("weather taken while the device had none")
	}
	temp := 41.0
	f.weather = addonapi.Weather{Available: true, Updated: now.Format(time.RFC3339), Current: &addonapi.WeatherCurrent{Condition: "sunny", Temperature: &temp}}
	a.RefreshWeather(context.Background(), now)
	if !a.weather.Available {
		t.Fatal("weather not picked up when asked again")
	}
	f.weather = addonapi.Weather{Available: false}
	a.RefreshWeather(context.Background(), now.Add(time.Hour))
	if !a.weather.Available {
		t.Error("a fresh forecast was replaced by asking again")
	}
	a.RefreshWeather(context.Background(), now.Add(3*time.Hour))
	if a.weather.Available {
		t.Error("a stale forecast was not asked for again")
	}
}

// Dismiss puts away the page a message opened, whether or not the message was drawn yet; a page that
// was already up stays.
func TestDismissClosesThePageAMessageOpened(t *testing.T) {
	fakeRender(t)
	ctx := context.Background()
	for _, drawn := range []bool{true, false} {
		a, f := newApp(t, 960, 480)
		cmd(a, CmdMessage, map[string]any{"text": "x"}, t0)
		if !drawn {
			cmd(a, CmdDismiss, nil, t0)
		}
		shown(a, t0)
		a.Step(ctx, t0)
		if drawn {
			cmd(a, CmdDismiss, nil, t0.Add(time.Second))
			a.Step(ctx, t0.Add(time.Second))
		}
		if f.closes != 1 {
			t.Errorf("drawn %v: %d closes, want 1", drawn, f.closes)
		}
	}
	a, f := newApp(t, 960, 480)
	shown(a, t0)
	cmd(a, CmdMessage, map[string]any{"text": "x"}, t0)
	a.Step(ctx, t0)
	cmd(a, CmdDismiss, nil, t0.Add(time.Second))
	a.Step(ctx, t0.Add(time.Second))
	if f.closes != 0 {
		t.Error("a page already up was closed")
	}
}

// Numbers far past their limits, which Home Assistant can send as numbers or text, are held to the limits
// before they become an int or a Duration.
func TestNumbersPastTheirLimits(t *testing.T) {
	fakeRender(t)
	a, f := newApp(t, 960, 480)
	for _, row := range []any{1e300, -1e300, math.MaxInt64 * 2.0, 4294967297.0, "inf", "-inf", "nan", 0.0, 0.5, 1.5, 6.5, 7.0, nil} {
		f.replies = nil
		cmd(a, CmdInfo, map[string]any{"row": row, "text": "x"}, t0)
		if len(f.replies) != 1 || f.replies[0] {
			t.Errorf("row %v was taken", row)
		}
	}
	if a.rows != [maxInfoRows]infoRow{} {
		t.Error("a refused row was kept")
	}
	for _, row := range []any{1.0, 6.0, "6"} {
		f.replies = nil
		cmd(a, CmdInfo, map[string]any{"row": row, "text": "x"}, t0)
		if len(f.replies) != 1 || !f.replies[0] {
			t.Errorf("row %v was refused", row)
		}
	}
	for _, c := range []struct {
		n      any
		dur    time.Duration
		repeat int
	}{
		{1e300, core.MaxMessage, core.MaxRepeat},
		{"inf", core.MaxMessage, core.MaxRepeat},
		{1e10, core.MaxMessage, core.MaxRepeat},
		{-1e300, core.DefaultMessage, 1},
		{0.0, core.DefaultMessage, 1},
		{1e-12, core.MinMessage, 1},
		{2.0, 2 * time.Second, 2},
	} {
		m, err := a.parseMessage(map[string]any{"text": "x", "seconds": c.n, "repeat": c.n}, false)
		if err != nil {
			t.Fatal(err)
		}
		if m = m.Normalize(core.DefaultMessage); m.Duration != c.dur || m.Repeat != c.repeat {
			t.Errorf("%v: %v x %d, want %v x %d", c.n, m.Duration, m.Repeat, c.dur, c.repeat)
		}
	}
}

// stepFor runs Step as Loop does from now until end.
func stepFor(t *testing.T, a *App, now, end time.Time) time.Time {
	for now.Before(end) {
		w := a.Step(context.Background(), now)
		if w <= 0 {
			t.Fatalf("Step stopped at %v", now)
		}
		now = now.Add(w)
	}
	return now
}

// Pictures that fail are tried less and less often, and leave at most one log line an hour, whether they
// all fail or every other one does. The next one that goes through brings the animation back.
func TestFailedPicturesBackOffAndLogOnce(t *testing.T) {
	fakeRender(t)
	var out bytes.Buffer
	old := log.Writer()
	log.SetOutput(&out)
	t.Cleanup(func() { log.SetOutput(old) })
	lines := func() int { return bytes.Count(out.Bytes(), []byte("\n")) }

	a, f := newApp(t, 960, 480)
	shown(a, t0)
	f.putErr = errors.New("image service unavailable")
	cmd(a, CmdMessage, map[string]any{"text": "Washer done", "flash": true, "seconds": 600.0, "repeat": 20.0}, t0)
	now := stepFor(t, a, t0, t0.Add(59*time.Minute))
	if lines() != 1 {
		t.Errorf("%d log lines in 59 minutes of failures, want 1:\n%s", lines(), out.String())
	}
	// 1+2+4+8+16+32 s, then one a minute, and the end of each showing looks no sooner.
	if f.puts < 50 || f.puts > 75 {
		t.Errorf("%d tries in 59 minutes", f.puts)
	}

	f.putErr = nil
	now = stepFor(t, a, now, now.Add(retryMax+time.Second))
	if w := a.Step(context.Background(), now); w > core.AnimEvery {
		t.Errorf("after a picture went through the next frame waits %v, want at most %v", w, core.AnimEvery)
	}

	// Every other picture fails, for a whole message: still one line an hour.
	out.Reset()
	start := now
	for i := 0; now.Before(start.Add(time.Hour)); i++ {
		f.putErr = nil
		if i%2 == 0 {
			f.putErr = errors.New("busy")
		}
		a.pics.held = map[string]*picture{}                                       // a changed picture each time
		now = stepFor(t, a, now, now.Add(time.Millisecond)).Add(20 * time.Second) // an hour in few pictures
	}
	if n := lines(); n > 2 {
		t.Errorf("%d log lines in an hour of failures on and off", n)
	}

	// Brought up again, the page tries at once.
	f.putErr = errors.New("busy")
	a.pics.held = map[string]*picture{}
	stepFor(t, a, now, now.Add(10*time.Minute))
	a.Screen(context.Background(), addonapi.ScreenEvent{Event: addonapi.EventScreenState, State: addonapi.ScreenStateEvent{On: addonapi.OnPage}}, now)
	f.putErr, f.puts = nil, 0
	shown(a, now)
	a.Step(context.Background(), now)
	if f.puts != 1 {
		t.Error("the page came up again with no picture")
	}
}

// While pictures fail a message still ends on time.
func TestMessageEndsOnTimeWhilePicturesFail(t *testing.T) {
	fakeRender(t)
	log.SetOutput(&bytes.Buffer{})
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	a, f := newApp(t, 960, 480)
	f.putErr = errors.New("busy")
	cmd(a, CmdMessage, map[string]any{"text": "x", "seconds": 5.0}, t0)
	shown(a, t0)
	now := t0
	for f.closes == 0 && now.Before(t0.Add(time.Minute)) {
		now = now.Add(max(a.Step(context.Background(), now), time.Millisecond))
	}
	if d := now.Sub(t0); d < 5*time.Second || d > 5*time.Second+50*time.Millisecond {
		t.Errorf("the page a 5 s message opened closed after %v", d)
	}
}

// A screen larger than the add-on API's picture limit is refused at the start, either way up.
func TestScreenPastThePictureLimit(t *testing.T) {
	for _, s := range [][2]int{{1920, 1080}, {1080, 1920}, {1281, 800}, {1280, 801}} {
		if _, err := New(&fakeAPI{}, addonapi.Welcome{Device: addonapi.Device{Width: s[0], Height: s[1]}}, ""); err == nil {
			t.Errorf("%dx%d was taken", s[0], s[1])
		}
	}
	for _, s := range [][2]int{{960, 480}, {1280, 800}, {800, 1280}} {
		if _, err := New(&fakeAPI{}, addonapi.Welcome{Device: addonapi.Device{Width: s[0], Height: s[1]}}, ""); err != nil {
			t.Errorf("%dx%d: %v", s[0], s[1], err)
		}
	}
}

func TestCustomScreensFlow(t *testing.T) {
	seen := fakeRender(t)
	a, f := newApp(t, 960, 480)
	ctx := context.Background()
	shown(a, t0)
	cmd(a, CmdScreen, map[string]any{
		"name":     "EV",
		"text":     "A VERY LONG CHARGING MESSAGE",
		"icon":     "bell",
		"color":    "green",
		"progress": 50.0,
		"seconds":  6.0,
		"minutes":  2.0,
	}, t0)
	if !f.replies[len(f.replies)-1] {
		t.Fatalf("screen refused: %s", f.replyTexts[len(f.replyTexts)-1])
	}
	a.Step(ctx, t0)
	// Clock lasts 10 s, then custom screen shows for 6 s.
	a.Step(ctx, t0.Add(10*time.Second))
	cs, ok := (*seen)[len(*seen)-1].(render.Custom)
	if !ok || cs.Text != "A VERY LONG CHARGING MESSAGE" || !cs.HasProgress || cs.Progress != 0.5 {
		t.Fatalf("expected custom screen, got %#v", (*seen)[len(*seen)-1])
	}
	savedStart := a.animStart
	// Updating with unchanged text (case-insensitive) keeps animStart and rotation deadline.
	cmd(a, CmdScreen, map[string]any{
		"name":     "  ev ",
		"text":     "A VERY LONG CHARGING MESSAGE",
		"color":    "orange",
		"progress": 75.0,
		"seconds":  6.0,
	}, t0.Add(12*time.Second))
	a.Step(ctx, t0.Add(12*time.Second))
	if !a.animStart.Equal(savedStart) {
		t.Error("unchanged text update reset scroll start")
	}
	if !a.rot.Deadline().Equal(t0.Add(16 * time.Second)) {
		t.Errorf("unchanged text update changed deadline to %v", a.rot.Deadline())
	}
	// Updating with changed text resets scroll start.
	cmd(a, CmdScreen, map[string]any{"name": "ev", "text": "NEW LONG CHARGING STATUS TEXT", "seconds": 6.0}, t0.Add(13*time.Second))
	if !a.animStart.Equal(t0.Add(13 * time.Second)) {
		t.Error("changed text update did not reset scroll start")
	}
	// Removing while showing returns to clock at once.
	cmd(a, CmdScreen, map[string]any{"name": "ev", "text": ""}, t0.Add(14*time.Second))
	a.Step(ctx, t0.Add(14*time.Second))
	if _, ok := (*seen)[len(*seen)-1].(render.Clock); !ok {
		t.Fatalf("expected clock after removal, got %#v", (*seen)[len(*seen)-1])
	}
	// 8 screen cap; 9th refused.
	for i := 1; i <= core.MaxCustomScreens; i++ {
		cmd(a, CmdScreen, map[string]any{"name": string(rune('a' + i)), "text": "ok", "minutes": 1.0}, t0.Add(20*time.Second))
	}
	cmd(a, CmdScreen, map[string]any{"name": "ninth", "text": "nope"}, t0.Add(20*time.Second))
	if f.replies[len(f.replies)-1] {
		t.Error("9th custom screen should be refused")
	}
	// Expiry drops screens after 1 minute.
	a.Step(ctx, t0.Add(20*time.Second+time.Minute))
	if a.screens.Len() != 0 {
		t.Fatalf("expected screens to expire, got %d", a.screens.Len())
	}
	// screen_clear removes all.
	cmd(a, CmdScreen, map[string]any{"name": "one", "text": "x"}, t0)
	cmd(a, CmdScreenClear, nil, t0)
	if a.screens.Len() != 0 {
		t.Fatal("screen_clear did not clear screens")
	}
}

func TestHoldNamedDismissAndScrollRest(t *testing.T) {
	seen := fakeRender(t)
	a, f := newApp(t, 960, 480)
	ctx := context.Background()
	shown(a, t0)
	long := "A LONG HELD MESSAGE THAT SCROLLS ACROSS THE MATRIX"
	cmd(a, CmdPin, map[string]any{"name": "Door", "text": long}, t0)
	// It goes round and round for its first minute. After it, it rests a minute or three passes.
	var began []time.Duration
	for now, was := t0, 0; now.Before(t0.Add(6 * time.Minute)); {
		now = now.Add(a.Step(ctx, now))
		if a.scroll.pos > 0 && was == 0 {
			began = append(began, now.Sub(t0))
		}
		was = a.scroll.pos
	}
	pass := time.Duration(render.Period(a.matrix, render.Message{Text: long})) * core.ScrollEvery
	if len(began) < 4 || began[0] > 3*time.Second || began[1]-began[0] > pass+2*time.Second {
		t.Fatalf("a pass takes %v, passes began at %v", pass, began)
	}
	for i := 1; i < len(began); i++ {
		if end := began[i-1] + pass; end > time.Minute && began[i]-end < max(time.Minute, 3*pass)-time.Second {
			t.Errorf("rested %v before the pass at %v", began[i]-end, began[i])
		}
	}
	// Message queued after held waits in order; dismiss by name drops only target.
	cmd(a, CmdMessage, map[string]any{"name": "next", "text": "waiting"}, t0.Add(400*time.Second))
	cmd(a, CmdDismiss, map[string]any{"name": "door"}, t0.Add(401*time.Second))
	a.Step(ctx, t0.Add(401*time.Second))
	if m, ok := (*seen)[len(*seen)-1].(render.Message); !ok || m.Text != "waiting" {
		t.Fatalf("expected waiting message, got %#v", (*seen)[len(*seen)-1])
	}
	// Closing page drops held messages too.
	cmd(a, CmdPin, map[string]any{"text": "held again"}, t0.Add(402*time.Second))
	a.Screen(ctx, addonapi.ScreenEvent{Event: addonapi.EventScreenState, State: addonapi.ScreenStateEvent{On: addonapi.OnPage, Shown: false}}, t0.Add(403*time.Second))
	if a.queue.Len() != 0 {
		t.Fatal("closing page did not drop held message")
	}
	if f.closes != 0 {
		t.Error("unexpected close call")
	}
}

func TestIndicatorsAndNoCollision(t *testing.T) {
	// Verify zero overlap with nextCell and real render.Frame clock digits/weekday bar on both sizes.
	for _, sz := range []render.Size{render.Show5, render.Show8} {
		clk := render.Frame(sz, render.Clock{
			Now:    time.Date(2026, 12, 27, 23, 58, 0, 0, time.UTC),
			Use24h: true,
		}, 0)
		nc := nextCell(sz.W, sz.H)
		for corner := 1; corner <= 3; corner++ {
			p := indicatorAt(corner, sz.W, sz.H)
			dot := image.Rect(p.X, p.Y, p.X+2, p.Y+2)
			if dot.Overlaps(nc) {
				t.Errorf("%v corner %d overlaps nextCell %v", sz, corner, nc)
			}
			for y := dot.Min.Y; y < dot.Max.Y; y++ {
				for x := dot.Min.X; x < dot.Max.X; x++ {
					if c := clk.RGBAAt(x, y); c.R|c.G|c.B != 0 {
						t.Errorf("%v corner %d pixel (%d,%d) collides with clock %v", sz, corner, x, y, c)
					}
				}
			}
		}
	}
	// Blinking indicators keep still draw rate (1s) and toggle on whole seconds.
	a, f := newApp(t, 960, 480)
	ctx := context.Background()
	shown(a, t0)
	cmd(a, CmdIndicator, map[string]any{"corner": 1.0, "color": "red", "blink": true}, t0)
	cmd(a, CmdIndicator, map[string]any{"corner": 2.0, "color": "green"}, t0)
	cmd(a, CmdIndicator, map[string]any{"corner": 3.0, "color": "cyan"}, t0)
	if w := a.Step(ctx, t0); w != time.Second {
		t.Fatalf("blinking indicator wait = %v, want 1s", w)
	}
	// Even second: corner 1 lit. Odd second: corner 1 off.
	m0 := image.NewRGBA(image.Rect(0, 0, 64, 32))
	drawIndicators(m0, a.indicators, t0)
	m1 := image.NewRGBA(image.Rect(0, 0, 64, 32))
	drawIndicators(m1, a.indicators, t0.Add(time.Second))
	if m0.RGBAAt(0, 0).R == 0 || m1.RGBAAt(0, 0).R != 0 {
		t.Fatalf("corner 1 blink failed: even=%v odd=%v", m0.RGBAAt(0, 0), m1.RGBAAt(0, 0))
	}
	if m1.RGBAAt(62, 0).G == 0 || m1.RGBAAt(62, 30).B == 0 {
		t.Fatal("steady corners 2 and 3 should stay on")
	}
	// Turning off with "off" or empty color.
	cmd(a, CmdIndicator, map[string]any{"corner": 1.0, "color": "off"}, t0)
	cmd(a, CmdIndicator, map[string]any{"corner": 2.0, "color": ""}, t0)
	if a.indicators[0].On || a.indicators[1].On || !a.indicators[2].On {
		t.Fatalf("indicators after off: %+v", a.indicators)
	}
	if f.puts == 0 {
		t.Error("expected frame to be sent")
	}
}

func TestEffectsProgressAndBadInputs(t *testing.T) {
	seen := fakeRender(t)
	a, f := newApp(t, 960, 480)
	ctx := context.Background()
	shown(a, t0)
	// Valid effects and progress.
	cmd(a, CmdPin, map[string]any{"name": "p", "text": "HI", "color": "red, blue", "progress": 40.0}, t0)
	a.Step(ctx, t0)
	if m, ok := (*seen)[len(*seen)-1].(render.Message); !ok || m.Effect != render.EffectGradient || m.Color2 != core.ParseColor("blue", color.RGBA{}) || !m.HasProgress || m.Progress != 0.4 {
		t.Fatalf("message effect/progress: %#v", (*seen)[len(*seen)-1])
	}
	cmd(a, CmdDismiss, map[string]any{"name": "p"}, t0)
	// Blink keeps still rate (1s).
	cmd(a, CmdMessage, map[string]any{"name": "b", "text": "HI", "effect": "blink"}, t0.Add(20*time.Second))
	if w := a.Step(ctx, t0.Add(20*time.Second)); w != time.Second {
		t.Fatalf("blink wait = %v, want 1s", w)
	}
	// Unknown effect refused with list of names.
	f.replies, f.replyTexts = nil, nil
	cmd(a, CmdMessage, map[string]any{"text": "HI", "effect": "sparkle"}, t0)
	if f.replies[0] || !strings.Contains(f.replyTexts[0], "rainbow") || !strings.Contains(f.replyTexts[0], "gradient") || !strings.Contains(f.replyTexts[0], "blink") {
		t.Fatalf("bad effect reply: %v %q", f.replies[0], f.replyTexts[0])
	}
	// Bad indicator corners and colors refused.
	for _, corner := range []any{0.0, 1.5, 4.0, -1.0, math.Inf(1), math.Inf(-1), math.NaN(), "nan", nil} {
		f.replies = nil
		cmd(a, CmdIndicator, map[string]any{"corner": corner, "color": "red"}, t0)
		if f.replies[0] {
			t.Errorf("corner %v should be refused", corner)
		}
	}
	f.replies = nil
	cmd(a, CmdIndicator, map[string]any{"corner": 1.0, "color": "chartreuse"}, t0)
	if f.replies[0] {
		t.Error("unknown indicator color should be refused")
	}
	// Bad screen args.
	f.replies = nil
	cmd(a, CmdScreen, map[string]any{"text": "no name"}, t0)
	if f.replies[0] {
		t.Error("screen without name should be refused")
	}
	f.replies = nil
	cmd(a, CmdScreen, map[string]any{"name": "bad", "text": "x", "effect": "nope"}, t0)
	if f.replies[0] {
		t.Error("screen with unknown effect should be refused")
	}
	// Huge/NaN/Inf numbers on screen are clamped safely or ignored without panic.
	f.replies = nil
	cmd(a, CmdScreen, map[string]any{
		"name":     strings.Repeat("x", 100),
		"text":     strings.Repeat("y", 400),
		"seconds":  math.Inf(1),
		"minutes":  1e300,
		"progress": math.NaN(),
	}, t0)
	if !f.replies[0] {
		t.Fatalf("valid screen with clamped values refused: %s", f.replyTexts[0])
	}
	got, ok := a.screens.Get(strings.Repeat("x", core.MaxNameLen))
	if !ok || len(got.Text) != core.MaxTextLen || got.Duration != core.MaxRotate || got.TTL != core.MaxScreenMinutes || got.HasProgress {
		t.Fatalf("screen clamping failed: %+v ok=%v", got, ok)
	}
}

func TestAHeldFlashingMessageSlowsDown(t *testing.T) {
	fakeRender(t)
	a, _ := newApp(t, 960, 480)
	shown(a, t0)
	cmd(a, CmdPin, map[string]any{"text": "LEAK", "flash": true}, t0)
	for _, c := range []struct {
		at, want time.Duration
	}{{0, core.AnimEvery}, {59 * time.Second, core.AnimEvery}, {60 * time.Second, time.Second}, {3 * time.Hour, time.Second}} {
		if w := a.Step(context.Background(), t0.Add(c.at)); w != c.want {
			t.Errorf("after %v it waits %v, want %v", c.at, w, c.want)
		}
	}
	m := render.Message{Text: "LEAK", Color: color.RGBA{255, 0, 0, 255}, Hold: true, Flash: true}
	for i, on := range []bool{true, false, true} {
		c := render.Frame(render.Show5, m, render.HoldBusy+time.Duration(i)*time.Second).RGBAAt(0, 0)
		if (c.R != 0) != on {
			t.Errorf("second %d: the border is lit %v, want %v", i, c.R != 0, on)
		}
	}
}

// declared is addon.json's commands: TECHO5 refuses the add-on if they break its rules, and a call with
// an argument that is not among them.
func declared() []addonapi.Command {
	b, err := os.ReadFile("../../addon.json")
	if err != nil {
		panic(err)
	}
	var m struct {
		Commands []addonapi.Command `json:"commands"`
	}
	if err := json.Unmarshal(b, &m); err != nil {
		panic(err)
	}
	return m.Commands
}

func checkDeclared(name string, args map[string]any) {
	for _, c := range declared() {
		if c.Name != name {
			continue
		}
		for k := range args {
			if _, ok := c.Args[k]; !ok {
				panic("addon.json does not declare " + name + "'s " + k)
			}
		}
		return
	}
}

func TestTheCommandsAreOnesTECHO5Takes(t *testing.T) {
	if err := addonapi.ValidCommands(declared()); err != nil {
		t.Error(err)
	}
	have := map[string]bool{}
	for _, c := range declared() {
		have[c.Name] = true
		if c.Name == CmdDismiss && !c.NeedsNothing() {
			t.Error("dismiss must need no argument, or its button in Home Assistant goes")
		}
	}
	for _, n := range []string{CmdMessage, CmdPin, CmdScreen, CmdScreenClear, CmdIndicator, CmdInfo, CmdInfoClear, CmdMusic, CmdDismiss} {
		if !have[n] {
			t.Errorf("addon.json has no command %s", n)
		}
	}
}

// The clock's date is in the language hello says, and stays so when a locale event comes, which has none.
func TestClockLanguage(t *testing.T) {
	a, err := New(&fakeAPI{}, addonapi.Welcome{Device: addonapi.Device{Width: 960, Height: 480, TimeZone: "UTC", Language: "de"}}, "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(addonapi.Locale{TimeZone: "UTC", Clock24: true})
	if err != nil {
		t.Fatal(err)
	}
	a.Event(context.Background(), addonapi.Event{Event: addonapi.EventLocale, Data: b}, t0)
	if c := a.clock(t0); c.Lang != "de" || !c.Use24h {
		t.Errorf("clock is %+v", c)
	}
}
