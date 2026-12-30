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
	"slices"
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
	CmdIcon         = "icon"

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
	frameFn   = render.Frame
	panelFn   = render.Panel
	hasIconFn = render.HasIcon
	nowFn     = time.Now
	jpegQuals = []int{80, 65, 50, 35}
)

// API is what the add-on uses of the daemon.
type API interface {
	SetScene(ctx context.Context, on string, root addonapi.Block) error
	OpenScreen(ctx context.Context) error
	CloseScreen(ctx context.Context) error
	PutImage(ctx context.Context, name string, b []byte) (addonapi.ImageBudget, error)
	DropImage(ctx context.Context, name string) (addonapi.ImageBudget, error)
	FaceStatus(ctx context.Context) (addonapi.FaceStatus, error)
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
	lang       string // the device's language, from hello: no event tells a change of it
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
	page       bool // the page is in view
	face       bool // the display is the home face, and in view
	visible    bool // either
	canFace    bool // this device has home faces, and the owner let the display be one
	hiddenAt   time.Time
	forMessage bool // the page was opened for a message and closes when they are done
	showingMsg bool
	animStart  time.Time
	dst        *image.RGBA
	buf        bytes.Buffer
	pics       album
	icons      *core.OwnIcons
	bg         string    // the scene the device has: its background
	sent       []placed  // and what lies over it
	scroll     *scroller // the text that moves, nil with none
	lastMatrix uint64    // the last background's LEDs
	bgPitch    int       // the pitch the last background was sent at
	primed     int       // the pitch the covers and the arrow have been drawn at (prime)

	driftMinute int64     // the home face stands where this minute has it
	driftAt     time.Time // since then

	retryWait time.Duration // how long the last failed picture waits, 0 while they go through
	retryAt   time.Time     // no picture is drawn before this
	drawLogAt time.Time     // when a failed picture was last logged
}

// New makes the app from what the daemon said in hello. state is the folder the owner's icons are kept in,
// "" for none.
func New(api API, w addonapi.Welcome, state string) (*App, error) {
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
		lang:   w.Device.Language,
		pics:   newAlbum(api),
		// TECHO5 before home faces never grants this.
		canFace: slices.Contains(w.Capabilities, addonapi.CapScreenFace),
	}
	a.applyLocale(w.Device.TimeZone, w.Device.Clock24, w.Device)
	var err error
	if a.icons, err = core.LoadOwnIcons(state); err != nil {
		log.Print(err)
	}
	a.showOwnIcons()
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

// Init reads what the device knows and sets the page, with the clock on it: TECHO5 shows an add-on's home
// face only once it has set one.
func (a *App) Init(ctx context.Context, now time.Time) error {
	a.setDisplayEntity(ctx, false)
	a.takeWeather(a.api.WeatherGet(ctx))
	if r, err := a.api.RadioStatus(ctx); err == nil {
		a.radio = r
	}
	now = now.In(a.loc)
	if _, err := a.present(ctx, a.clock(now), 0, now, restFor(false, 0), now); err != nil {
		return err
	}
	a.askFace(ctx, now)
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

// showOwnIcons hands the owner's icons to the renderer.
func (a *App) showOwnIcons() {
	art := map[string]render.Art{}
	for name, pic := range a.icons.All() {
		art[name] = render.Art(pic)
	}
	render.SetOwn(art)
}

// setIcon keeps an icon the owner made, or deletes one.
func (a *App) setIcon(args map[string]any, now time.Time) error {
	picture, _ := args["picture"].(string)
	changed, err := a.icons.Set(strCap(args, "name", core.MaxIconLen), picture)
	if err != nil || !changed {
		return err
	}
	a.showOwnIcons()
	// The caller hears that it was not saved; the icon works until a restart.
	return a.SaveIcons(now, false)
}

// SaveIcons writes the owner's icons when they changed and it is due (core.OwnIcons.Save).
func (a *App) SaveIcons(now time.Time, last bool) error { return a.icons.Save(now, last) }

// has is whether there is an icon of name, built in or the owner's: any there is fits a large place.
func (a *App) has(name string) bool { return hasIconFn(name, true) }

// hasSmall is whether there is one for a small place, where the owner's 16x16 ones don't go.
func (a *App) hasSmall(name string) bool { return hasIconFn(name, false) }

// large is whether the icon of a message or a screen is a large one. The owner's own 16x16 one always is:
// it is not made smaller, and there is room for it.
func (a *App) large(c core.IconChoice) bool {
	return c.IsLarge(a.set.LargeIcons) || render.OwnLarge(c.Name)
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
	case addonapi.EventFaceState:
		var f addonapi.FaceStatus
		if a.canFace && ev.Decode(&f) == nil {
			a.faceStatus(ctx, f, now)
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
		if ev.State.Shown != a.page {
			a.setView(ctx, ev.State.Shown, a.face, now)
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
	a.animStart = now
}

func (a *App) entity(ctx context.Context, c addonapi.EntityCommand, now time.Time) {
	switch c.ID {
	case EntityDisplay:
		on := core.ParseBool(c.State, false)
		if on {
			a.forMessage = false
			if err := a.api.OpenScreen(ctx); err != nil {
				log.Printf("screen.open: %v", err)
				a.setDisplayEntity(ctx, a.page)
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
	case CmdIcon:
		err = a.setIcon(c.Args, now)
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
	icon, err := core.ParseIcon(str(args, "icon"), a.has)
	if err != nil {
		return core.Message{}, err
	}
	m := core.Message{
		Name:   core.NormalizeName(strCap(args, "name", core.MaxNameLen)),
		Text:   text,
		Icon:   icon,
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
	icon, err := core.ParseIcon(str(args, "icon"), a.has)
	if err != nil {
		return err
	}
	c := core.Custom{
		Name:   name,
		Text:   text,
		Icon:   icon,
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
	def := a.set.MessageDur
	if !m.Hold {
		// Without a time of its own a message stays until its text has gone round once.
		def = max(def, core.PassTime(render.Period(a.matrix, a.messageScreen(m))))
	}
	m = m.Normalize(def)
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

// clock applies the display preferences to the device's local time.
func (a *App) clock(now time.Time) render.Clock {
	c := render.Clock{Now: now, Use24h: a.set.Use24h(a.device24h), MondayFirst: a.set.MondayFirst, Lang: a.lang}
	if a.set.ShowWeather && a.weather.Available && a.weather.Current != nil {
		c.WeatherIcon = core.WeatherIcon(a.weather.Current.Condition, a.hasSmall)
		if t := a.weather.Current.Temperature; t != nil {
			c.Temp = fmt.Sprintf("%.0f°", *t)
		}
	}
	return c
}

// messageScreen is m as the renderer takes it.
func (a *App) messageScreen(m core.Message) render.Message {
	return render.Message{
		Text:        m.Text,
		Icon:        m.Icon.Name,
		Large:       a.large(m.Icon),
		Color:       m.Color,
		Color2:      m.Color2,
		Effect:      render.Effect(m.Effect),
		Progress:    m.Progress,
		HasProgress: m.HasProgress,
		Flash:       m.Flash,
		Hold:        m.Hold,
	}
}

func (a *App) customScreen(c core.Custom) render.Custom {
	return render.Custom{
		Text:        c.Text,
		Icon:        c.Icon.Name,
		Large:       a.large(c.Icon),
		Color:       c.Color,
		Color2:      c.Color2,
		Effect:      render.Effect(c.Effect),
		Progress:    c.Progress,
		HasProgress: c.HasProgress,
	}
}

// restFor is how long moving text rests at its start: a moment before the first time round, then by what
// it is. A message goes round and round while it is up. One held for long, t into its showing, mostly
// rests, and so does what may be up for as long as music plays.
func restFor(message bool, t time.Duration) restFn {
	return func(passes int, pass time.Duration) time.Duration {
		switch {
		case message && t >= render.HoldBusy:
			return max(core.RestHeld, 3*pass)
		case message || passes == 0:
			return core.RestStart
		}
		return core.RestMusic
	}
}

// slots is the screens in the rotation now. One whose text moves stays until it has gone round once,
// unless it was sent with a time of its own.
func (a *App) slots(rows int, mus render.Music, playing bool, now time.Time) []core.Slot {
	customs := a.screens.Active(now)
	out := core.Available(a.set, rows, playing, customs)
	for i := range out {
		period := 0
		switch s := &out[i]; s.Screen.Kind {
		case core.KindMusic:
			period = render.Period(a.matrix, mus)
		case core.KindCustom:
			if c, ok := a.screens.Get(s.Screen.Name); ok && c.Duration <= 0 {
				period = render.Period(a.matrix, a.customScreen(c))
			}
		}
		if period > 0 {
			out[i].Duration = max(out[i].Duration, core.PassTime(period))
			out[i].Busy = a.curValid && out[i].Screen == a.curScreen && a.scroll != nil && a.scroll.passes == 0 && a.retryWait == 0
		}
	}
	return out
}

// Step draws what is due at now, if the display is in view and the picture changed, and says how long to
// wait before the next step. A zero wait means nothing needs drawing until the next event.
func (a *App) Step(ctx context.Context, now time.Time) time.Duration {
	if !a.visible {
		return 0
	}
	now = now.In(a.loc)
	var (
		scr      render.Screen
		start    time.Time
		rest     restFn
		deadline time.Time
	)
	if m, ok := a.queue.Current(now); ok {
		a.showingMsg = true
		a.nextShown = false
		scr, start = a.messageScreen(m), a.queue.Started()
		t := now.Sub(start)
		deadline, _ = a.queue.Deadline()
		rest = restFor(true, 0)
		if m.Hold {
			rest = restFor(true, t)
			if t < render.HoldBusy {
				deadline = start.Add(render.HoldBusy)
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
				if a.page {
					if err := a.api.CloseScreen(ctx); err != nil {
						log.Printf("screen.close: %v", err)
					}
					return 0
				}
			}
		}
		rows := a.infoRows()
		mus, playing := a.music(now)
		avail := a.slots(len(rows), mus, playing, now)
		a.avail = avail
		cur := a.rot.Update(now, avail)
		if !a.curValid {
			a.curScreen, a.curValid = cur, true
		} else if cur != a.curScreen {
			a.curScreen, a.animStart = cur, now
		}
		a.nextShown = len(avail) > 1
		start, rest = a.animStart, restFor(false, 0)
		if d := a.rot.Deadline(); len(avail) > 1 && d.After(now) {
			deadline = d
		}
		if exp, ok := a.screens.NextExpiry(); ok && (deadline.IsZero() || exp.Before(deadline)) {
			deadline = exp
		}
		scr = a.clock(now)
		switch cur.Kind {
		case core.KindInfo:
			scr = render.Info{Rows: rows}
		case core.KindMusic:
			scr = mus
		case core.KindCustom:
			if cs, ok := a.screens.Get(cur.Name); ok {
				scr = a.customScreen(cs)
			}
		}
	}
	wait := core.StillEvery
	if !now.Before(a.retryAt) {
		w, err := a.present(ctx, scr, now.Sub(start), start, rest, now)
		wait = w
		if err != nil {
			a.drawFailed(now, err)
		} else {
			a.retryWait = 0
		}
	}
	if left := a.retryAt.Sub(now); left > 0 {
		wait = left // nothing is drawn until then
	}
	if !deadline.IsZero() {
		wait = min(wait, deadline.Sub(now))
	}
	return max(wait, 10*time.Millisecond)
}

// drawFailed puts the next try off, and logs the failure unless one was logged lately.
func (a *App) drawFailed(now time.Time, err error) {
	a.retryWait = min(max(2*a.retryWait, retryMin), retryMax)
	a.retryAt = now.Add(a.retryWait)
	if a.drawLogAt.IsZero() || now.Sub(a.drawLogAt) >= drawLogEvery {
		a.drawLogAt = now
		log.Printf("%v (trying again, less often while it fails)", err)
	}
}

// encode is a picture as a JPEG that fits one image.put: the best quality of quals that does.
func (a *App) encode(img image.Image, quals []int) ([]byte, error) {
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
