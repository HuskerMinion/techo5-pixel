package core

import (
	"image/color"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)

func TestParseSettings(t *testing.T) {
	if got := ParseSettings(nil); got != DefaultSettings() {
		t.Fatalf("defaults: %+v", got)
	}
	s := ParseSettings(map[string]any{KeyRotate: 1.0, KeyMessageSecs: "30", KeyClock: "24", KeyShowInfo: false, KeyShowMusic: "false"})
	if s.Rotate != MinRotate || s.MessageDur != 30*time.Second || s.Clock != Clock24 || s.ShowInfo || s.ShowMusic || !s.ShowWeather {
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
	avail := Available(s, 2, false)
	if len(avail) != 2 || avail[1] != Info {
		t.Fatalf("avail without music: %v", avail)
	}
	if r.Update(t0, avail, s.Rotate) != Clock {
		t.Fatal("starts on the clock")
	}
	if r.Update(t0.Add(9*time.Second), avail, s.Rotate) != Clock {
		t.Fatal("too early")
	}
	if r.Update(t0.Add(10*time.Second), avail, s.Rotate) != Info {
		t.Fatal("info after 10 s")
	}
	if r.Update(t0.Add(20*time.Second), avail, s.Rotate) != Clock {
		t.Fatal("music skipped while nothing plays")
	}
	avail = Available(s, 2, true)
	if r.Update(t0.Add(30*time.Second), avail, s.Rotate) != Info || r.Update(t0.Add(40*time.Second), avail, s.Rotate) != Music {
		t.Fatal("music joins while playing")
	}
	// Playback stops while music shows: the next screen at once.
	if got := r.Update(t0.Add(41*time.Second), Available(s, 2, false), s.Rotate); got != Clock {
		t.Fatalf("music left: %v", got)
	}
	if len(Available(Settings{ShowMusic: false, ShowInfo: true}, 1, true)) != 2 {
		t.Fatal("music setting off")
	}
	if len(Available(s, 0, false)) != 1 {
		t.Fatal("info needs rows")
	}
}

func TestRotationSingleScreenDeadlineAdvances(t *testing.T) {
	var r Rotator
	d := 10 * time.Second
	r.Update(t0, []Screen{Clock}, d)
	r.Update(t0.Add(11*time.Second), []Screen{Clock}, d)
	if !r.Deadline(d).After(t0.Add(11 * time.Second)) {
		t.Fatal("deadline stuck in the past")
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

func TestFrameRateStillVersusScrolling(t *testing.T) {
	width := func(s string) int { return len(s) * 6 }
	if Interval(false, false) != time.Second {
		t.Fatal("still is 1 fps")
	}
	if Interval(true, false) != AnimEvery || Interval(false, true) != AnimEvery || AnimEvery != 200*time.Millisecond {
		t.Fatal("animation interval")
	}
	if Scrolls(width, 64, "hi", "ok") {
		t.Fatal("short text does not scroll")
	}
	if !Scrolls(width, 64, "hi", "a long song title") {
		t.Fatal("long text scrolls")
	}
	if Scrolls(nil, 64, "x") {
		t.Fatal("no renderer")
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
	avail := []Screen{Clock, Info, Music}
	r.Update(t0, avail, time.Minute)
	if got := r.Step(t0.Add(time.Second), avail, 1); got != Info {
		t.Fatalf("next from the clock = %v, want Info", got)
	}
	if got := r.Step(t0.Add(2*time.Second), avail, -1); got != Clock {
		t.Fatalf("back from Info = %v, want Clock", got)
	}
	if got := r.Step(t0.Add(3*time.Second), avail, -1); got != Music {
		t.Fatalf("back from the clock = %v, want Music (round)", got)
	}
	if d := r.Deadline(time.Minute); !d.Equal(t0.Add(3*time.Second + time.Minute)) {
		t.Fatalf("deadline %v: the step did not start the screen's time", d)
	}
}
