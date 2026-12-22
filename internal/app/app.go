// Package app is the pixel display add-on: it follows the device and Home Assistant, decides what shows,
// and sends the pictures to the add-on's full-screen page.
package app

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"log"
	"math"
	"strings"
	"time"

	"github.com/HuskerMinion/techo5-pixel/internal/core"
	"github.com/HuskerMinion/techo5-pixel/render"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// Names the add-on declares in addon.json.
const (
	EntityDisplay   = "display"    // switch: the display is up
	EntityQuickText = "quick_text" // text: whatever is written shows as a message
	CmdMessage      = "message"
	CmdPin          = "pin" // a message that stays until dismissed
	CmdInfo         = "info"
	CmdInfoClear    = "info_clear"
	CmdMusic        = "music"
	CmdDismiss      = "dismiss"
	CmdScreen       = "screen"
	CmdScreenClear  = "screen_clear"
	CmdIndicator    = "indicator"

	imageName   = "matrix"
	maxInfoRows = 6
	musicStale  = 15 * time.Minute // pushed music with no update for this long is no longer playing
	opTimeout   = 5 * time.Second

	// A picture that cannot be made or sent is tried again after retryMin, then twice as long each time up
	// to retryMax, and logged at most once in drawLogEvery: the log is on the device's flash.
	retryMin     = time.Second
	retryMax     = time.Minute
	drawLogEvery = time.Hour
)

// The drawing, as variables so tests use a fake.
var (
	frameFn      = render.Frame
	panelFn      = render.Panel
	iconsFn      = render.Icons
	scrollsFn    = render.Scrolls
	scrollPassFn = render.ScrollPass
	nowFn        = time.Now
	jpegQuals    = []int{80, 65, 50, 35}
	// moveQuals are for a picture the next frame replaces at once: a smaller one is quicker to make,
	// send and decode, and its loss does not show on moving LEDs.
	moveQuals = []int{55, 35}
)

// API is what the add-on uses of the daemon.
type API interface {
	SetScene(ctx context.Context, on string, root addonapi.Block) error
	OpenScreen(ctx context.Context) error
	CloseScreen(ctx context.Context) error
	PutImage(ctx context.Context, name string, b []byte) (addonapi.ImageBudget, error)
	SetEntity(ctx context.Context, id string, state any) error
	ReplyCommand(ctx context.Context, call uint64, ok bool, text string) error
	WeatherGet(ctx context.Context) (addonapi.Weather, error)
	RadioStatus(ctx context.Context) (addonapi.RadioState, error)
}

type infoRow struct {
	Icon, Text string
	Color      color.RGBA
}

type pushedMusic struct {
	Source, Title, Artist string
	Progress              float64
	Playing               bool
	At                    time.Time
}

// App is the display's state.
type App struct {
	api API

	set        core.Settings
	loc        *time.Location
	device24h  bool
	matrix     render.Size
	screen     image.Rectangle
	weather    addonapi.Weather
	weatherWhy string // why there was no weather the last time it was asked, "" with weather
	radio      addonapi.RadioState
	pushed     pushedMusic
	rows       [maxInfoRows]infoRow
	screens    core.ScreenStore
	indicators [3]indicator
	rot        core.Rotator
	avail      []core.Slot // the screens in the rotation at the last Step
	curScreen  core.Screen
	curValid   bool
	nextShown  bool // the Next arrow is lit: more than one screen, and no message up
	queue      core.Queue
	visible    bool // the page is in view
	forMessage bool // the page was opened for a message and closes when they are done
	showingMsg bool
	animStart  time.Time
	dst        *image.RGBA
	last       []uint8
	lastSize   render.Size
	buf        bytes.Buffer
	retryWait  time.Duration // how long the last failed picture waits, 0 while they go through
	retryAt    time.Time     // no picture is drawn before this
	drawLogAt  time.Time     // when a failed picture was last logged
}

// New makes the app from what the daemon said in hello.
func New(api API, w addonapi.Welcome) (*App, error) {
	if w.Device.Width <= 0 || w.Device.Height <= 0 {
		return nil, fmt.Errorf("this device has no screen: the pixel display is for the Echo Shows")
	}
	if long, short := max(w.Device.Width, w.Device.Height), min(w.Device.Width, w.Device.Height); long > addonapi.MaxImageLong || short > addonapi.MaxImageShort {
		return nil, fmt.Errorf("this screen is %d by %d: the pixel display is for the Echo Shows, up to %d by %d",
			w.Device.Width, w.Device.Height, addonapi.MaxImageLong, addonapi.MaxImageShort)
	}
	mw, mh := core.MatrixFor(w.Device.Width, w.Device.Height)
	a := &App{
		api:    api,
		set:    core.ParseSettings(w.Settings),
		matrix: render.Size{W: mw, H: mh},
		screen: image.Rect(0, 0, w.Device.Width, w.Device.Height),
	}
	a.applyLocale(w.Device.TimeZone, w.Device.Clock24, w.Device)
	return a, nil
}

func (a *App) applyLocale(tz string, clock24 bool, d addonapi.Device) {
	a.device24h = clock24
	a.loc = time.Local
	if tz != "" {
		d.TimeZone = tz
		if loc, err := d.Location(); err == nil {
			a.loc = loc
		}
	}
}

// Init sets the page (a canvas with the picture as its background) and reads what the device knows.
func (a *App) Init(ctx context.Context) error {
	if _, err := a.api.PutImage(ctx, navImage, clearPNG()); err != nil {
		return err
	}
	b := nextBox(a.matrix.W, a.matrix.H, a.screen.Dx(), a.screen.Dy())
	next := addonapi.CanvasSlot(navNext, b[0], b[1], b[2], b[3], addonapi.ImageNamed(navImage))
	next.Press = true
	if err := a.api.SetScene(ctx, addonapi.OnPage, addonapi.Canvas(imageName, "", next)); err != nil {
		return err
	}
	a.setDisplayEntity(ctx, false)
	a.takeWeather(a.api.WeatherGet(ctx))
	if r, err := a.api.RadioStatus(ctx); err == nil {
		a.radio = r
	}
	return nil
}

// weatherStale is how old the device's weather may be before it is asked for again.
const weatherStale = 2 * time.Hour

// RefreshWeather asks the device for the weather again while there is none, or what there is has gone
// stale: the weather event comes only when the forecast changes, so an add-on started before the
// device's first forecast (right after a restart) would otherwise go without until the next change.
func (a *App) RefreshWeather(ctx context.Context, now time.Time) {
	if a.weather.Available && a.weather.Current != nil {
		if t, err := time.Parse(time.RFC3339, a.weather.Updated); err == nil && now.Sub(t) < weatherStale {
			return
		}
	}
	a.takeWeather(a.api.WeatherGet(ctx))
}

// takeWeather keeps the device's answer, and logs only when what it says changes (no weather, an error,
// back again), so a device without weather does not grow the log every two minutes.
func (a *App) takeWeather(w addonapi.Weather, err error) {
	why := ""
	switch {
	case err != nil:
		why = "weather.get: " + err.Error()
	case !w.Available || w.Current == nil:
		why = "the device has no weather yet"
	}
	if why != a.weatherWhy {
		if why != "" {
			log.Print(why)
		} else if a.weatherWhy != "" {
			log.Print("weather: the device has it now")
		}
		a.weatherWhy = why
	}
	if err == nil {
		a.weather = w
	}
}

func (a *App) setDisplayEntity(ctx context.Context, on bool) {
	if err := a.api.SetEntity(ctx, EntityDisplay, on); err != nil {
		log.Printf("entity.set %s: %v", EntityDisplay, err)
	}
}

func (a *App) has(name string) bool {
	for _, n := range iconsFn() {
		if n == name {
			return true
		}
	}
	return false
}

// Event handles an event from the daemon that is not a screen event. It reports true on shutdown.
func (a *App) Event(ctx context.Context, ev addonapi.Event, now time.Time) (stop bool) {
	switch ev.Event {
	case addonapi.EventShutdown:
		return true
	case addonapi.EventCommand:
		var c addonapi.CommandEvent
		if ev.Decode(&c) == nil {
			a.command(ctx, c, now)
		}
	case addonapi.EventEntityCommand:
		var c addonapi.EntityCommand
		if ev.Decode(&c) == nil {
			a.entity(ctx, c, now)
		}
	case addonapi.EventSettings:
		var v addonapi.Values
		if ev.Decode(&v) == nil {
			a.set = core.ParseSettings(v.Values)
		}
	case addonapi.EventLocale:
		var l addonapi.Locale
		if ev.Decode(&l) == nil {
			a.applyLocale(l.TimeZone, l.Clock24, addonapi.Device{})
		}
	case addonapi.EventWeather:
		var w addonapi.Weather
		if ev.Decode(&w) == nil {
			a.takeWeather(w, nil)
		}
	case addonapi.EventRadioState:
		var r addonapi.RadioState
		if ev.Decode(&r) == nil {
			a.radio = r
		}
	}
	return false
}

// Screen handles a screen event.
func (a *App) Screen(ctx context.Context, ev addonapi.ScreenEvent, now time.Time) {
	switch ev.Event {
	case addonapi.EventScreenState:
		if ev.State.On != addonapi.OnPage {
			return
		}
		if ev.State.Shown == a.visible {
			return
		}
		a.visible = ev.State.Shown
		a.setDisplayEntity(ctx, a.visible)
		if a.visible {
			a.animStart, a.last = now, nil
			a.retryWait, a.retryAt = 0, time.Time{}
			a.curValid = false
			a.rot.Restart(now)
		} else {
			// The owner left the page or a ring covered it: nothing is drawn, and messages wait no more.
			a.forMessage, a.showingMsg = false, false
			a.queue.Clear()
		}
	case addonapi.EventBack:
		if err := a.api.CloseScreen(ctx); err != nil {
			log.Printf("screen.close: %v", err)
		}
	case addonapi.EventTouch:
		if ev.Touch.ID == navNext {
			a.move(now, 1)
		}
	case addonapi.EventSwipe:
		switch ev.Swipe.Direction {
		case "left":
			a.move(now, 1)
		case "right":
			a.move(now, -1)
		}
	}
}

// move goes to the next screen (dir 1) or the one before (-1). A message up is put away instead, as
// Dismiss does, and the rotation comes back where it was.
func (a *App) move(now time.Time, dir int) {
	if a.showingMsg {
		a.queue.Dismiss()
		return
	}
	cur := a.rot.Step(now, a.avail, dir)
	a.curScreen, a.curValid = cur, true
	a.animStart, a.last = now, nil
}

func (a *App) entity(ctx context.Context, c addonapi.EntityCommand, now time.Time) {
	switch c.ID {
	case EntityDisplay:
		on := core.ParseBool(c.State, false)
		if on {
			a.forMessage = false
			if err := a.api.OpenScreen(ctx); err != nil {
				log.Printf("screen.open: %v", err)
				a.setDisplayEntity(ctx, a.visible)
			}
		} else {
			a.forMessage = false
			if err := a.api.CloseScreen(ctx); err != nil {
				log.Printf("screen.close: %v", err)
			}
			a.setDisplayEntity(ctx, false)
		}
	case EntityQuickText:
		raw, _ := c.State.(string)
		if text := core.CapText(raw, core.MaxTextLen); text != "" {
			if err := a.push(ctx, core.Message{Text: text, Color: core.ParseColor("white", color.RGBA{})}, now); err != nil {
				log.Printf("message: %v", err)
			}
		}
		_ = a.api.SetEntity(ctx, EntityQuickText, "")
	}
}

func (a *App) command(ctx context.Context, c addonapi.CommandEvent, now time.Time) {
	var err error
	text := "ok"
	switch c.Command {
	case CmdMessage, CmdPin:
		var m core.Message
		m, err = a.parseMessage(c.Args, c.Command == CmdPin)
		if err == nil {
			err = a.push(ctx, m, now)
		}
	case CmdInfo:
		err = a.setRow(c.Args)
	case CmdInfoClear:
		a.rows = [maxInfoRows]infoRow{}
	case CmdMusic:
		a.setMusic(c.Args, now)
	case CmdDismiss:
		a.queue.DismissName(strCap(c.Args, "name", core.MaxNameLen)) // Step sees it gone, and closes a page that was opened for it
	case CmdScreen:
		err = a.setScreen(c.Args, now)
	case CmdScreenClear:
		a.screens.Clear()
	case CmdIndicator:
		err = a.setIndicator(c.Args)
	default:
		err = fmt.Errorf("no command %q", c.Command)
	}
	if err != nil {
		text = err.Error()
	}
	if c.Call != 0 {
		if rerr := a.api.ReplyCommand(ctx, c.Call, err == nil, text); rerr != nil {
			log.Printf("command.reply: %v", rerr)
		}
	}
}

func str(args map[string]any, k string) string {
	s, _ := args[k].(string)
	return strings.TrimSpace(s)
}

func strCap(args map[string]any, k string, maxRunes int) string {
	s, _ := args[k].(string)
	return core.CapText(s, maxRunes)
}

// look is the color and effect of a message or a screen. Two colors with a comma between them are a
// gradient: TECHO5 lets a command declare 8 arguments, so the second color has none of its own.
func look(args map[string]any) (c1, c2 color.RGBA, effect string, err error) {
	effect, err = core.ParseEffect(strCap(args, "effect", core.MaxEffectLen))
	if err != nil {
		return
	}
	white := core.ParseColor("white", color.RGBA{})
	first, second, two := strings.Cut(strCap(args, "color", core.MaxColorsLen), ",")
	c1, c2 = core.ParseColor(first, white), core.ParseColor(second, white)
	if two && effect == core.EffectNone {
		effect = core.EffectGradient
	}
	return
}

func (a *App) parseMessage(args map[string]any, hold bool) (core.Message, error) {
	text := strCap(args, "text", core.MaxTextLen)
	if text == "" {
		return core.Message{}, fmt.Errorf("a message needs text")
	}
	c1, c2, eff, err := look(args)
	if err != nil {
		return core.Message{}, err
	}
	m := core.Message{
		Name:   core.NormalizeName(strCap(args, "name", core.MaxNameLen)),
		Text:   text,
		Icon:   core.IconIfKnown(strCap(args, "icon", core.MaxIconLen), a.has),
		Color:  c1,
		Color2: c2,
		Effect: eff,
		Flash:  core.ParseBool(args["flash"], false),
		Hold:   hold,
	}
	if p, ok := core.ParseProgress(args["progress"]); ok {
		m.Progress, m.HasProgress = p, true
	}
	if !m.Hold {
		if n, ok := core.ParseNumber(args["seconds"]); ok && n > 0 {
			m.Duration = core.Seconds(n, core.MinMessage, core.MaxMessage)
		}
		if n, ok := core.ParseNumber(args["repeat"]); ok {
			m.Repeat = int(min(max(n, 1), core.MaxRepeat))
		}
	}
	return m, nil
}

func (a *App) setScreen(args map[string]any, now time.Time) error {
	name := core.NormalizeName(strCap(args, "name", core.MaxNameLen))
	if name == "" {
		return fmt.Errorf("a screen needs a name")
	}
	text := strCap(args, "text", core.MaxTextLen)
	if text == "" {
		a.screens.Remove(name)
		return nil
	}
	c1, c2, eff, err := look(args)
	if err != nil {
		return err
	}
	c := core.Custom{
		Name:   name,
		Text:   text,
		Icon:   core.IconIfKnown(strCap(args, "icon", core.MaxIconLen), a.has),
		Color:  c1,
		Color2: c2,
		Effect: eff,
	}
	if p, ok := core.ParseProgress(args["progress"]); ok {
		c.Progress, c.HasProgress = p, true
	}
	if n, ok := core.ParseNumber(args["seconds"]); ok && n > 0 {
		c.Duration = core.Seconds(n, core.MinRotate, core.MaxRotate)
	}
	if n, ok := core.ParseNumber(args["minutes"]); ok && n > 0 {
		c.TTL = core.Minutes(n, core.MinScreenMinutes, core.MaxScreenMinutes)
	}
	changed, err := a.screens.Set(c, now)
	if err != nil {
		return err
	}
	// Reset scroll only when text changed so in-place updates keep both rotation time and scroll position.
	if changed && a.visible && !a.showingMsg && a.curValid && a.curScreen == core.CustomScreen(name) {
		a.animStart = now
	}
	return nil
}

func (a *App) setIndicator(args map[string]any) error {
	n, ok := core.ParseNumber(args["corner"])
	if !ok || math.IsInf(n, 0) || n < 1 || n > 3 || n != math.Trunc(n) {
		return fmt.Errorf("corner is a whole number, 1 to 3")
	}
	cs := strCap(args, "color", core.MaxColorLen)
	if cs == "" || strings.EqualFold(cs, "off") {
		a.indicators[int(n)-1] = indicator{}
		return nil
	}
	c := core.ParseColor(cs, color.RGBA{})
	if c.A == 0 {
		return fmt.Errorf("unknown color %q: use red, green, blue, yellow, orange, white, purple, pink, cyan, #rrggbb or off", cs)
	}
	a.indicators[int(n)-1] = indicator{
		On:    true,
		Color: c,
		Blink: core.ParseBool(args["blink"], false),
	}
	return nil
}

// push queues a message and brings the page up if it is not.
func (a *App) push(ctx context.Context, m core.Message, now time.Time) error {
	m = m.Normalize(a.set.MessageDur)
	if err := a.queue.Push(m); err != nil {
		return err
	}
	if !a.visible {
		if err := a.api.OpenScreen(ctx); err != nil {
			a.queue.Dismiss()
			return fmt.Errorf("the screen could not be brought up: %w", err)
		}
		a.forMessage = true
	}
	return nil
}

func (a *App) setRow(args map[string]any) error {
	n, ok := core.ParseNumber(args["row"])
	if !ok || n < 1 || n > maxInfoRows || n != math.Trunc(n) {
		return fmt.Errorf("row is a whole number, 1 to %d", maxInfoRows)
	}
	a.rows[int(n)-1] = infoRow{
		Icon:  core.IconIfKnown(strCap(args, "icon", core.MaxIconLen), a.has),
		Text:  strCap(args, "text", core.MaxInfoText),
		Color: core.ParseColor(strCap(args, "color", core.MaxColorLen), core.ParseColor("white", color.RGBA{})),
	}
	return nil
}

func (a *App) setMusic(args map[string]any, now time.Time) {
	p := pushedMusic{
		Source: strCap(args, "source", core.MaxSourceLen), Title: strCap(args, "title", core.MaxTrackLen), Artist: strCap(args, "artist", core.MaxTrackLen),
		Progress: -1, Playing: core.ParseBool(args["playing"], true), At: now,
	}
	if p.Source == "" && p.Title == "" && p.Artist == "" {
		p.Playing = false // nothing to show: no empty music screen
	}
	if prog, ok := core.ParseProgress(args["progress"]); ok {
		p.Progress = prog
	}
	a.pushed = p
}

// music is what plays now: Home Assistant's push, while it is fresh, else this device's own radio.
func (a *App) music(now time.Time) (render.Music, bool) {
	if p := a.pushed; p.Playing && now.Sub(p.At) < musicStale {
		return render.Music{Source: p.Source, Title: p.Title, Artist: p.Artist, Progress: p.Progress, Playing: true}, true
	}
	if a.radio.Playing {
		return render.Music{Source: a.radio.Station, Title: a.radio.Title, Artist: a.radio.Artist, Progress: -1, Playing: true}, true
	}
	return render.Music{}, false
}

// infoRows is the information screen: the weather now and today's high and low, the rows Home
// Assistant sent, and the next hours' forecast in whatever room is left. With no Home Assistant set up
// the device's own weather alone fills it.
func (a *App) infoRows() []render.InfoRow {
	n := a.matrix.H / 8
	now, hours := a.weatherRows()
	out := now
	for _, r := range a.rows {
		if r.Text != "" {
			out = append(out, render.InfoRow{Icon: r.Icon, Text: r.Text, Color: r.Color})
		}
	}
	for _, h := range hours {
		if len(out) >= n {
			break
		}
		out = append(out, h)
	}
	if len(out) > n {
		out = out[:n]
	}
	return out
}

func (a *App) clock(now time.Time) render.Clock {
	c := render.Clock{Now: now, Use24h: a.set.Use24h(a.device24h)}
	if a.set.ShowWeather && a.weather.Available && a.weather.Current != nil {
		c.WeatherIcon = core.WeatherIcon(a.weather.Current.Condition, a.has)
		if t := a.weather.Current.Temperature; t != nil {
			c.Temp = fmt.Sprintf("%.0f°", *t)
		}
	}
	return c
}

// Step draws what is due at now, if the page is in view and the picture changed, and says how long to
// wait before the next step. A zero wait means nothing needs drawing until the next event.
func (a *App) Step(ctx context.Context, now time.Time) time.Duration {
	if !a.visible {
		return 0
	}
	now = now.In(a.loc)
	var (
		scr      render.Screen
		flash    bool
		scroll   bool
		t        time.Duration
		deadline time.Time
	)
	if m, ok := a.queue.Current(now); ok {
		a.showingMsg = true
		a.nextShown = false
		scr = render.Message{
			Text:        m.Text,
			Icon:        m.Icon,
			Color:       m.Color,
			Color2:      m.Color2,
			Effect:      render.Effect(m.Effect),
			Progress:    m.Progress,
			HasProgress: m.HasProgress,
			Flash:       m.Flash,
			Hold:        m.Hold,
		}
		t = now.Sub(a.queue.Started())
		deadline, _ = a.queue.Deadline()
		flash = m.Flash
		if m.Hold && m.Flash {
			if flash = t < render.HoldBusy; flash {
				deadline = now.Add(render.HoldBusy - t)
			}
		}
		scroll = scrollsFn(a.matrix, scr)
		if m.Hold && scroll {
			var until time.Duration
			_, scroll, until = render.HoldScroll(t, scrollPassFn(a.matrix, scr))
			if until > 0 {
				at := now.Add(until)
				if deadline.IsZero() || at.Before(deadline) {
					deadline = at
				}
			}
		}
	} else {
		if a.showingMsg || a.forMessage {
			a.showingMsg = false
			a.animStart = now
			a.curValid = false
			a.rot.Restart(now)
			if a.forMessage {
				a.forMessage = false
				if err := a.api.CloseScreen(ctx); err != nil {
					log.Printf("screen.close: %v", err)
				}
				return 0
			}
		}
		rows := a.infoRows()
		mus, playing := a.music(now)
		customs := a.screens.Active(now)
		avail := core.Available(a.set, len(rows), playing, customs)
		a.avail = avail
		cur := a.rot.Update(now, avail)
		if !a.curValid {
			a.curScreen, a.curValid = cur, true
		} else if cur != a.curScreen {
			a.curScreen, a.animStart = cur, now
		}
		a.nextShown = len(avail) > 1
		t = now.Sub(a.animStart)
		if len(avail) > 1 {
			deadline = a.rot.Deadline()
		}
		if exp, ok := a.screens.NextExpiry(); ok && (deadline.IsZero() || exp.Before(deadline)) {
			deadline = exp
		}
		switch cur.Kind {
		case core.KindInfo:
			scr = render.Info{Rows: rows}
		case core.KindMusic:
			scr = mus
		case core.KindCustom:
			if cs, ok := a.screens.Get(cur.Name); ok {
				scr = render.Custom{
					Text:        cs.Text,
					Icon:        cs.Icon,
					Color:       cs.Color,
					Color2:      cs.Color2,
					Effect:      render.Effect(cs.Effect),
					Progress:    cs.Progress,
					HasProgress: cs.HasProgress,
				}
			} else {
				scr = a.clock(now)
			}
		default:
			scr = a.clock(now)
		}
		scroll = scrollsFn(a.matrix, scr)
	}
	if !now.Before(a.retryAt) {
		a.draw(ctx, scr, t, scroll || flash, now)
	}
	wait := core.Interval(scroll, flash)
	if wait >= time.Second {
		// A still screen draws on the second, so the colon blinks with the clock.
		wait = now.Truncate(time.Second).Add(time.Second).Sub(now)
	}
	if left := a.retryAt.Sub(now); left > 0 {
		wait = left // nothing is drawn until then
	}
	if !deadline.IsZero() {
		wait = min(wait, deadline.Sub(now))
	}
	return max(wait, 10*time.Millisecond)
}

func (a *App) draw(ctx context.Context, scr render.Screen, t time.Duration, moving bool, now time.Time) {
	m := frameFn(a.matrix, scr, t)
	if m == nil {
		return
	}
	if a.nextShown {
		drawNext(m)
	}
	drawIndicators(m, a.indicators, now)
	if a.lastSize == a.matrix && bytes.Equal(a.last, m.Pix) {
		return // unchanged: nothing is drawn or sent
	}
	if a.dst == nil || a.dst.Bounds() != a.screen {
		a.dst = image.NewRGBA(a.screen)
	}
	panelFn(a.dst, m)
	quals := jpegQuals
	if moving {
		quals = moveQuals
	}
	data, err := a.encode(a.dst, quals)
	if err != nil {
		a.drawFailed(now, "encode", err)
		return
	}
	pctx, cancel := context.WithTimeout(ctx, opTimeout)
	defer cancel()
	if _, err := a.api.PutImage(pctx, imageName, data); err != nil {
		a.drawFailed(now, "image.put", err)
		return
	}
	a.last = append(a.last[:0], m.Pix...)
	a.lastSize = a.matrix
	a.retryWait = 0
}

// drawFailed puts the next try off, and logs the failure unless one was logged lately.
func (a *App) drawFailed(now time.Time, op string, err error) {
	a.retryWait = min(max(2*a.retryWait, retryMin), retryMax)
	a.retryAt = now.Add(a.retryWait)
	if a.drawLogAt.IsZero() || now.Sub(a.drawLogAt) >= drawLogEvery {
		a.drawLogAt = now
		log.Printf("%s: %v (trying again, less often while it fails)", op, err)
	}
}

// encode is the screen-sized picture as a JPEG that fits one image.put: the best quality of quals that does.
func (a *App) encode(img *image.RGBA, quals []int) ([]byte, error) {
	var data []byte
	for _, q := range quals {
		a.buf.Reset()
		if err := jpeg.Encode(&a.buf, img, &jpeg.Options{Quality: q}); err != nil {
			return nil, err
		}
		data = a.buf.Bytes()
		if len(data) <= addonapi.MaxImage {
			break
		}
	}
	return data, nil
}
