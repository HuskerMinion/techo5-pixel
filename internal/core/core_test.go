package core

import (
	"image/color"
	"math"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

// TestMondayFirst keeps Sunday first for existing installations.
func TestMondayFirst(t *testing.T) {
	if ParseSettings(nil).MondayFirst {
		t.Fatal("expected Sunday first by default")
	}
	for _, on := range []bool{true, false} {
		if ParseSettings(map[string]any{"week_starts_monday": on}).MondayFirst != on {
			t.Errorf("week_starts_monday = %v was ignored", on)
		}
	}
}

func TestParseSettings(t *testing.T) {
	if got := ParseSettings(nil); got != DefaultSettings() {
		t.Fatalf("defaults: %+v", got)
	}
	s := ParseSettings(map[string]any{KeyRotate: 1.0, KeyMessageSecs: "30", KeyClock: "24", KeyShowInfo: false, KeyMusic: "off", KeyShape: "square"})
	if s.Rotate != MinRotate || s.MessageDur != 30*time.Second || s.Clock != Clock24 || s.ShowInfo || s.Music != MusicOff || !s.Square || !s.ShowWeather {
		t.Fatalf("parsed: %+v", s)
	}
	if ParseSettings(map[string]any{KeyRotate: 9999.0}).Rotate != MaxRotate {
		t.Fatal("rotate not capped")
	}
	if ParseSettings(map[string]any{KeyRotate: "x", KeyClock: 7}).Rotate != DefaultRotate {
		t.Fatal("bad value must keep the default")
	}
	if !s.Use24h(false) || ParseSettings(map[string]any{KeyClock: "12"}).Use24h(true) || !DefaultSettings().Use24h(true) {
		t.Fatal("clock format")
	}
}

func TestParseColor(t *testing.T) {
	def := color.RGBA{1, 2, 3, 255}
	if ParseColor("#ff8000", def) != (color.RGBA{255, 128, 0, 255}) || ParseColor("RED", def) != colorNames["red"] || ParseColor("nope", def) != def || ParseColor("", def) != def {
		t.Fatal("colors")
	}
}

func TestRotationAndMusicOnlyWhilePlaying(t *testing.T) {
	s := DefaultSettings()
	var r Rotator
	avail := Available(s, 2, false, nil)
	if len(avail) != 2 || avail[1].Screen != Info {
		t.Fatalf("avail without music: %v", avail)
	}
	if r.Update(t0, avail) != Clock {
		t.Fatal("starts on the clock")
	}
	if r.Update(t0.Add(9*time.Second), avail) != Clock {
		t.Fatal("too early")
	}
	if r.Update(t0.Add(10*time.Second), avail) != Info {
		t.Fatal("info after 10 s")
	}
	if r.Update(t0.Add(20*time.Second), avail) != Clock {
		t.Fatal("music skipped while nothing plays")
	}
	avail = Available(s, 2, true, nil)
	if r.Update(t0.Add(30*time.Second), avail) != Info || r.Update(t0.Add(40*time.Second), avail) != Music {
		t.Fatal("music joins while playing")
	}
	// Playback stops while music shows: the next screen at once.
	if got := r.Update(t0.Add(41*time.Second), Available(s, 2, false, nil)); got != Clock {
		t.Fatalf("music left: %v", got)
	}
	if len(Available(Settings{Music: MusicOff, ShowInfo: true}, 1, true, nil)) != 2 {
		t.Fatal("music setting off")
	}
	if len(Available(s, 0, false, nil)) != 1 {
		t.Fatal("info needs rows")
	}
}

func TestRotationSingleScreenDeadlineAdvances(t *testing.T) {
	var r Rotator
	d := 10 * time.Second
	avail := []Slot{{Screen: Clock, Duration: d}}
	r.Update(t0, avail)
	r.Update(t0.Add(11*time.Second), avail)
	if !r.Deadline().After(t0.Add(11 * time.Second)) {
		t.Fatal("deadline stuck in the past")
	}
}

func TestScreenStoreAndCustomRotation(t *testing.T) {
	var st ScreenStore
	// Order and case-insensitive trimmed names.
	if ch, err := st.Set(Custom{Name: "  First ", Text: "one", Duration: 5 * time.Second}, t0); err != nil || !ch {
		t.Fatalf("add first: %v %v", ch, err)
	}
	if _, err := st.Set(Custom{Name: "second", Text: "two", TTL: time.Minute}, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.Set(Custom{Name: "third", Text: "three"}, t0); err != nil {
		t.Fatal(err)
	}
	// Update in place with unchanged text keeps order and reports textChanged=false.
	if ch, err := st.Set(Custom{Name: "FIRST", Text: "one", Duration: 20 * time.Second}, t0); err != nil || ch {
		t.Fatalf("in-place unchanged: %v %v", ch, err)
	}
	if st.Active(t0)[0].Name != "first" || st.Active(t0)[0].Duration != 20*time.Second {
		t.Fatalf("order or duration broken: %+v", st.Active(t0))
	}
	// Cap at 8 screens; 9th refused.
	for i := 4; i <= MaxCustomScreens; i++ {
		if _, err := st.Set(Custom{Name: string(rune('a' + i)), Text: "x"}, t0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := st.Set(Custom{Name: "ninth", Text: "nope"}, t0); err != ErrScreensFull || st.Len() != MaxCustomScreens {
		t.Fatalf("9th screen: %v len %d", err, st.Len())
	}
	// Expiry drops second after 1 minute.
	if exp, ok := st.NextExpiry(); !ok || !exp.Equal(t0.Add(time.Minute)) {
		t.Fatalf("NextExpiry: %v %v", exp, ok)
	}
	st.Prune(t0.Add(time.Minute))
	if _, ok := st.Get("second"); ok || st.Len() != MaxCustomScreens-1 {
		t.Fatal("expired screen not pruned")
	}
	// Empty text removes.
	if ch, err := st.Set(Custom{Name: "  THIRD ", Text: ""}, t0); err != nil || ch {
		t.Fatalf("empty text remove: %v %v", ch, err)
	}
	if _, ok := st.Get("third"); ok {
		t.Fatal("third should be removed")
	}
	// Rotation with custom screen durations and removal while showing.
	s := DefaultSettings()
	var r Rotator
	customs := []Custom{
		{Name: "a", Text: "A", Duration: 4 * time.Second},
		{Name: "b", Text: "B"}, // uses s.Rotate = 10s
	}
	avail := Available(s, 0, false, customs)
	if len(avail) != 3 || avail[0].Screen != Clock || avail[1].Screen != CustomScreen("a") || avail[2].Screen != CustomScreen("b") {
		t.Fatalf("avail: %v", avail)
	}
	if r.Update(t0, avail) != Clock {
		t.Fatal("clock first")
	}
	if r.Update(t0.Add(10*time.Second), avail) != CustomScreen("a") {
		t.Fatal("custom a after clock")
	}
	// Duration updated in place while showing does not reset elapsed time.
	avail[1].Duration = 6 * time.Second
	if r.Update(t0.Add(12*time.Second), avail) != CustomScreen("a") || !r.Deadline().Equal(t0.Add(16*time.Second)) {
		t.Fatalf("in-place duration update failed: deadline %v", r.Deadline())
	}
	// Removing custom a while showing advances to custom b immediately.
	avail = Available(s, 0, false, customs[1:])
	if got := r.Update(t0.Add(13*time.Second), avail); got != CustomScreen("b") {
		t.Fatalf("removed showing screen went to %v, want custom:b", got)
	}
	st.Clear()
	if st.Len() != 0 {
		t.Fatal("clear")
	}
}

func msg(text string, d time.Duration, rep int) Message {
	return Message{Text: text}.Normalize(10*time.Second).withDur(d, rep)
}

func (m Message) withDur(d time.Duration, rep int) Message {
	if d > 0 {
		m.Duration = d
	}
	if rep > 0 {
		m.Repeat = rep
	}
	return m
}

func TestQueueDurationRepeatAndOrder(t *testing.T) {
	var q Queue
	if _, ok := q.Current(t0); ok {
		t.Fatal("empty queue")
	}
	_ = q.Push(msg("a", 5*time.Second, 2))
	_ = q.Push(msg("b", 0, 0))
	if m, ok := q.Current(t0); !ok || m.Text != "a" {
		t.Fatal("a first")
	}
	if m, _ := q.Current(t0.Add(4 * time.Second)); m.Text != "a" {
		t.Fatal("a still")
	}
	if m, _ := q.Current(t0.Add(6 * time.Second)); m.Text != "a" {
		t.Fatal("a repeats")
	}
	if m, ok := q.Current(t0.Add(10 * time.Second)); !ok || m.Text != "b" {
		t.Fatalf("b after two showings of a: %v %v", m, ok)
	}
	if m, ok := q.Current(t0.Add(19 * time.Second)); !ok || m.Text != "b" {
		t.Fatal("b lasts the default 10 s from its own start")
	}
	if _, ok := q.Current(t0.Add(20 * time.Second)); ok {
		t.Fatal("queue should be empty")
	}
}

func TestQueueCapAndDismiss(t *testing.T) {
	var q Queue
	for i := 0; i < MaxQueue; i++ {
		if err := q.Push(msg("m", 0, 0)); err != nil {
			t.Fatal(err)
		}
	}
	if q.Push(msg("x", 0, 0)) != ErrFull || q.Len() != 10 {
		t.Fatal("cap 10")
	}
	q.Current(t0)
	if !q.Dismiss() || q.Len() != 9 {
		t.Fatal("dismiss drops the current one")
	}
	q.Clear()
	if q.Dismiss() || q.Len() != 0 {
		t.Fatal("nothing to dismiss")
	}
	// A dismissed message with repeats is gone entirely.
	_ = q.Push(msg("r", time.Second, 5))
	_ = q.Push(msg("n", time.Second, 1))
	q.Current(t0)
	q.Dismiss()
	if m, _ := q.Current(t0.Add(time.Second)); m.Text != "n" {
		t.Fatal("next message after dismiss")
	}
}

func TestQueueHoldNamedAndDismissName(t *testing.T) {
	var q Queue
	held := Message{Name: "Door", Text: "open", Hold: true, Duration: time.Second, Repeat: 3}.Normalize(10 * time.Second)
	if held.Duration != 0 || held.Repeat != 1 {
		t.Fatalf("hold should ignore duration/repeat: %+v", held)
	}
	_ = q.Push(held)
	_ = q.Push(Message{Name: "after1", Text: "first"}.Normalize(10 * time.Second))
	_ = q.Push(Message{Name: "after2", Text: "second"}.Normalize(10 * time.Second))
	if m, ok := q.Current(t0); !ok || m.Text != "open" {
		t.Fatal("held first")
	}
	if _, ok := q.Deadline(); ok {
		t.Fatal("held message should have no deadline")
	}
	if m, ok := q.Current(t0.Add(24 * time.Hour)); !ok || m.Text != "open" {
		t.Fatal("held message should stay until dismissed")
	}
	// Replace showing message by name (case-insensitive) and restart its time.
	if err := q.Push(Message{Name: "  door ", Text: "still open", Duration: 5 * time.Second}.Normalize(10 * time.Second)); err != nil {
		t.Fatal(err)
	}
	t1 := t0.Add(25 * time.Hour)
	if m, _ := q.Current(t1); m.Text != "still open" || !q.Started().Equal(t1) {
		t.Fatalf("replace showing: %+v started %v", m, q.Started())
	}
	// Dismiss a waiting message by name keeps order and showing message.
	if !q.DismissName("AFTER1") || q.Len() != 2 {
		t.Fatal("dismiss waiting by name")
	}
	if q.DismissName("missing") {
		t.Fatal("dismiss missing name should return false")
	}
	// Replace waiting message when queue is full.
	for q.Len() < MaxQueue {
		_ = q.Push(msg("filler", time.Second, 1))
	}
	if err := q.Push(Message{Name: "after2", Text: "updated"}.Normalize(10 * time.Second)); err != nil {
		t.Fatalf("replace in full queue failed: %v", err)
	}
	if !q.DismissName("door") {
		t.Fatal("dismiss showing by name")
	}
	if m, _ := q.Current(t1.Add(time.Second)); m.Text != "updated" {
		t.Fatalf("next after dismiss = %q, want updated", m.Text)
	}
}

func TestInputHelpers(t *testing.T) {
	for _, c := range []struct {
		in   string
		want string
		ok   bool
	}{
		{"", EffectNone, true},
		{"  RAINBOW ", EffectRainbow, true},
		{"gradient", EffectGradient, true},
		{"Blink", EffectBlink, true},
		{"sparkle", "", false},
	} {
		got, err := ParseEffect(c.in)
		if (err == nil) != c.ok || got != c.want {
			t.Errorf("ParseEffect(%q) = (%q, %v), want (%q, ok=%v)", c.in, got, err, c.want, c.ok)
		}
	}
	for _, c := range []struct {
		in   any
		want float64
		ok   bool
	}{
		{0.0, 0, true},
		{50.0, 0.5, true},
		{"125", 1, true},
		{math.Inf(1), 1, true},
		{-5.0, 0, false},
		{math.Inf(-1), 0, false},
		{math.NaN(), 0, false},
		{"nan", 0, false},
		{"nope", 0, false},
		{nil, 0, false},
	} {
		got, ok := ParseProgress(c.in)
		if ok != c.ok || got != c.want {
			t.Errorf("ParseProgress(%v) = (%v, %v), want (%v, %v)", c.in, got, ok, c.want, c.ok)
		}
	}
	for _, c := range []struct {
		in   float64
		want time.Duration
	}{
		{-10, MinScreenMinutes},
		{math.Inf(-1), MinScreenMinutes},
		{1, time.Minute},
		{60, time.Hour},
		{1e300, MaxScreenMinutes},
		{math.Inf(1), MaxScreenMinutes},
	} {
		if got := Minutes(c.in, MinScreenMinutes, MaxScreenMinutes); got != c.want {
			t.Errorf("Minutes(%v) = %v, want %v", c.in, got, c.want)
		}
	}
	if got := CapText("  a°b°c  ", 3); got != "a°b" {
		t.Errorf("CapText UTF-8 = %q, want a°b", got)
	}
	if got := CapText("hello", 0); got != "" {
		t.Errorf("CapText(0) = %q", got)
	}
}

func TestMessageNormalize(t *testing.T) {
	m := Message{Duration: time.Hour, Repeat: 99}.Normalize(time.Second)
	if m.Duration != MaxMessage || m.Repeat != MaxRepeat {
		t.Fatalf("%+v", m)
	}
	m = Message{}.Normalize(10 * time.Second)
	if m.Duration != 10*time.Second || m.Repeat != 1 {
		t.Fatalf("%+v", m)
	}
}

func TestWeatherIcon(t *testing.T) {
	have := func(names ...string) func(string) bool {
		return func(n string) bool {
			for _, x := range names {
				if x == n {
					return true
				}
			}
			return false
		}
	}
	cases := []struct {
		cond string
		has  func(string) bool
		want string
	}{
		{"sunny", have("sun"), "sun"},
		{"clear-night", have("moon", "sun"), "moon"},
		{"partlycloudy", have("cloud"), "cloud"},
		{"rainy", have("cloudrain", "cloud"), "cloudrain"},
		{"snowy", have("cloudsnow"), "cloudsnow"},
		{"lightning", have("bolt"), "bolt"},
		{"fog", have("fog"), "fog"},
		{"windy", have("wind"), "wind"},
		{"Cloudy", have("cloud"), "cloud"},
		{"sunny", have(), ""},
		{"exceptional", have("cloud"), ""},
		{"", have("sun"), ""},
	}
	for _, c := range cases {
		if got := WeatherIcon(c.cond, c.has); got != c.want {
			t.Errorf("%q: got %q want %q", c.cond, got, c.want)
		}
	}
	if WeatherIcon("sunny", nil) != "" || IconIfKnown("Bell", have("bell")) != "bell" || IconIfKnown("x", have("bell")) != "" {
		t.Fatal("icon helpers")
	}
}

func TestFrameRateStillVersusMoving(t *testing.T) {
	if Interval(false) != time.Second {
		t.Fatal("still is 1 fps")
	}
	if Interval(true) != AnimEvery || AnimEvery != 200*time.Millisecond || ScrollEvery != 100*time.Millisecond {
		t.Fatal("animation interval")
	}
}

func TestMatrixFor(t *testing.T) {
	for _, c := range []struct{ w, h, mw, mh int }{{960, 480, 64, 32}, {1280, 800, 64, 40}, {0, 0, 64, 32}, {800, 1280, 64, 32}} {
		if w, h := MatrixFor(c.w, c.h); w != c.mw || h != c.mh {
			t.Errorf("%dx%d: %dx%d", c.w, c.h, w, h)
		}
	}
}

// Step goes to the next screen or the one before, round the available ones, and starts its time.
func TestRotatorStep(t *testing.T) {
	var r Rotator
	t0 := time.Unix(0, 0)
	avail := []Slot{
		{Screen: Clock, Duration: time.Minute},
		{Screen: Info, Duration: time.Minute},
		{Screen: Music, Duration: time.Minute},
	}
	r.Update(t0, avail)
	if got := r.Step(t0.Add(time.Second), avail, 1); got != Info {
		t.Fatalf("next from the clock = %v, want Info", got)
	}
	if got := r.Step(t0.Add(2*time.Second), avail, -1); got != Clock {
		t.Fatalf("back from Info = %v, want Clock", got)
	}
	if got := r.Step(t0.Add(3*time.Second), avail, -1); got != Music {
		t.Fatalf("back from the clock = %v, want Music (round)", got)
	}
	if d := r.Deadline(); !d.Equal(t0.Add(3*time.Second + time.Minute)) {
		t.Fatalf("deadline %v: the step did not start the screen's time", d)
	}
}

func TestMusicSetting(t *testing.T) {
	for v, want := range map[any]string{nil: MusicRotation, "off": MusicOff, "in the rotation": MusicRotation, "priority while playing": MusicPriority, "": MusicRotation, "loud": MusicRotation, false: MusicRotation} {
		if got := ParseSettings(map[string]any{KeyMusic: v}).Music; got != want {
			t.Errorf("%v: %q, want %q", v, got, want)
		}
	}
	s := DefaultSettings()
	s.Music = MusicPriority
	custom := []Custom{{Name: "ev", Text: "72%"}}
	if got := Available(s, 3, true, custom); len(got) != 1 || got[0].Screen != Music {
		t.Errorf("priority while playing: %v", got)
	}
	if got := Available(s, 3, false, custom); len(got) != 3 || got[0].Screen != Clock {
		t.Errorf("priority with nothing playing: %v", got)
	}
	// Music starts: it is there at once. It stops: back to the clock.
	var r Rotator
	r.Update(t0, Available(s, 3, false, custom))
	if got := r.Update(t0.Add(time.Second), Available(s, 3, true, custom)); got != Music {
		t.Errorf("music started: %v", got)
	}
	if got := r.Update(t0.Add(time.Hour), Available(s, 3, true, custom)); got != Music {
		t.Errorf("an hour on: %v", got)
	}
	if got := r.Update(t0.Add(2*time.Hour), Available(s, 3, false, custom)); got != Clock {
		t.Errorf("music stopped: %v", got)
	}
}

func TestABusyScreenStaysButNotForever(t *testing.T) {
	var r Rotator
	avail := []Slot{{Screen: Clock, Duration: 10 * time.Second, Busy: true}, {Screen: Info, Duration: 10 * time.Second}}
	r.Update(t0, avail)
	if r.Update(t0.Add(15*time.Second), avail) != Clock {
		t.Error("moved on in the middle of its text")
	}
	if r.Update(t0.Add(20*time.Second), avail) != Info {
		t.Error("stuck")
	}
}

func TestDropTimedKeepsHeld(t *testing.T) {
	var q Queue
	for _, m := range []Message{{Text: "a", Duration: time.Second}, {Text: "b", Hold: true}, {Text: "c", Duration: time.Second}} {
		_ = q.Push(m)
	}
	q.Current(t0)
	q.DropTimed()
	if m, ok := q.Current(t0.Add(time.Hour)); !ok || m.Text != "b" || q.Len() != 1 || !q.Started().Equal(t0.Add(time.Hour)) {
		t.Errorf("%+v %v, %d left, since %v", m, ok, q.Len(), q.Started())
	}
}

func TestOtherWordsForIcons(t *testing.T) {
	has := func(n string) bool { return n == "fridge" || n == "bike" || n == "wi-fi" }
	for in, want := range map[string]string{"Refrigerator": "fridge", " bicycle ": "bike", "fridge": "fridge", "wi-fi": "wi-fi", "pill": "", "nothing": ""} {
		if got := IconIfKnown(in, has); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

func TestIconSize(t *testing.T) {
	for v, want := range map[any]bool{nil: false, "": false, "small (8x8)": false, "large (16x16)": true, " Large ": true, "16x16": true, "huge": false, true: false, 16.0: false} {
		if got := ParseSettings(map[string]any{KeyIconSize: v}).LargeIcons; got != want {
			t.Errorf("%v: large %v", v, got)
		}
	}
	has := func(n string) bool { return n == "washer" || n == "a,b" || n == "light-bulb" }
	for in, want := range map[string]IconChoice{
		"":                       {},
		"washer":                 {Name: "washer"},
		"washer,large":           {Name: "washer", Sized: true, Large: true},
		"Washing Machine, 16x16": {Name: "washer", Sized: true, Large: true},
		"light bulb , Small":     {Name: "light-bulb", Sized: true},
		"washer,8x8":             {Name: "washer", Sized: true},
		"washer,":                {Name: "washer"},
		"a,b":                    {Name: "a,b"},
		"a,b,large":              {Name: "a,b", Sized: true, Large: true},
		"nothing,large":          {Sized: true, Large: true},
		"nothing":                {},
	} {
		if got, err := ParseIcon(in, has); err != nil || got != want {
			t.Errorf("%q: %+v %v", in, got, err)
		}
	}
	if _, err := ParseIcon("washer,huge", has); err == nil {
		t.Error("a size there is not was taken")
	}
	// What was asked for wins over the setting, either way.
	for _, def := range []bool{false, true} {
		if (IconChoice{}).IsLarge(def) != def || !(IconChoice{Sized: true, Large: true}).IsLarge(def) || (IconChoice{Sized: true}).IsLarge(def) {
			t.Errorf("with the setting %v", def)
		}
	}
	if n := strings.Repeat("n", MaxIconLen) + ",16x16"; len(n) > MaxIconArg {
		t.Error("the longest name and its size do not fit the argument")
	}
}
