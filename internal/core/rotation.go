package core

import "time"

// ScreenKind distinguishes built-in screens from pushed custom screens.
type ScreenKind int

const (
	KindClock ScreenKind = iota
	KindInfo
	KindMusic
	KindCustom
)

// Screen identifies one rotating screen.
type Screen struct {
	Kind ScreenKind
	Name string // normalized name when Kind == KindCustom
}

// The built-in rotating screens, in the order they come.
var (
	Clock = Screen{Kind: KindClock}
	Info  = Screen{Kind: KindInfo}
	Music = Screen{Kind: KindMusic}
)

// CustomScreen returns the Screen identifier for a pushed screen name.
func CustomScreen(name string) Screen {
	return Screen{Kind: KindCustom, Name: NormalizeName(name)}
}

// String formats s for test and log messages.
func (s Screen) String() string {
	switch s.Kind {
	case KindClock:
		return "clock"
	case KindInfo:
		return "info"
	case KindMusic:
		return "music"
	case KindCustom:
		return "custom:" + s.Name
	}
	return "unknown"
}

// Slot pairs a rotating screen with how long it stays on screen each turn.
type Slot struct {
	Screen   Screen
	Duration time.Duration
	// Busy keeps the screen up past its time while its text is still on its first way round, but never
	// past twice its time.
	Busy bool
}

// Available lists the screens that take part in the rotation now: the clock always, the information
// screen when it is on and has rows, music when it is on and something plays, then custom screens in
// the order they were first added. Music with priority is the only one while something plays.
func Available(s Settings, infoRows int, playing bool, custom []Custom) []Slot {
	if s.Music == MusicPriority && playing {
		return []Slot{{Screen: Music, Duration: s.Rotate}}
	}
	out := []Slot{{Screen: Clock, Duration: s.Rotate}}
	if s.ShowInfo && infoRows > 0 {
		out = append(out, Slot{Screen: Info, Duration: s.Rotate})
	}
	if s.Music != MusicOff && playing {
		out = append(out, Slot{Screen: Music, Duration: s.Rotate})
	}
	for _, c := range custom {
		dur := c.Duration
		if dur <= 0 {
			dur = s.Rotate
		}
		out = append(out, Slot{Screen: Screen{Kind: KindCustom, Name: c.Name}, Duration: dur})
	}
	return out
}

// Rotator keeps which screen shows and since when.
type Rotator struct {
	cur       Screen
	curDur    time.Duration
	since     time.Time
	started   bool
	lastOrder []Screen
}

// Update returns the screen to show at now: the current one until its time is up or it is no longer
// available, then the next available one in order. Updating a showing screen's duration takes effect
// without resetting its elapsed time.
func (r *Rotator) Update(now time.Time, avail []Slot) Screen {
	if len(avail) == 0 {
		avail = []Slot{{Screen: Clock, Duration: DefaultRotate}}
	}
	if !r.started {
		r.started, r.cur, r.curDur, r.since = true, avail[0].Screen, avail[0].Duration, now
		r.saveOrder(avail)
		return r.cur
	}
	idx := indexSlot(avail, r.cur)
	if idx < 0 {
		next := r.nextFrom(avail)
		r.cur, r.curDur, r.since = next.Screen, next.Duration, now
		r.saveOrder(avail)
		return r.cur
	}
	r.curDur = avail[idx].Duration
	if up := now.Sub(r.since); up >= r.curDur && !(avail[idx].Busy && up < 2*r.curDur) {
		if len(avail) > 1 {
			next := avail[(idx+1)%len(avail)]
			r.cur, r.curDur = next.Screen, next.Duration
		}
		// With one screen, its time starts again, so Deadline stays ahead of now.
		r.since = now
	}
	r.saveOrder(avail)
	return r.cur
}

// Restart starts the current screen's time again, as when a message has gone and the rotation resumes.
func (r *Rotator) Restart(now time.Time) { r.since = now }

// Deadline is when the current screen's time is up.
func (r *Rotator) Deadline() time.Time { return r.since.Add(r.curDur) }

func (r *Rotator) saveOrder(avail []Slot) {
	if cap(r.lastOrder) < len(avail) {
		r.lastOrder = make([]Screen, len(avail))
	} else {
		r.lastOrder = r.lastOrder[:len(avail)]
	}
	for i, s := range avail {
		r.lastOrder[i] = s.Screen
	}
}

func (r *Rotator) nextFrom(avail []Slot) Slot {
	if len(r.lastOrder) > 0 {
		pos := -1
		for i, s := range r.lastOrder {
			if s == r.cur {
				pos = i
				break
			}
		}
		if pos >= 0 {
			for step := 1; step <= len(r.lastOrder); step++ {
				cand := r.lastOrder[(pos+step)%len(r.lastOrder)]
				if idx := indexSlot(avail, cand); idx >= 0 {
					return avail[idx]
				}
			}
		}
	}
	return avail[0]
}

// Step moves dir places along the available screens (1 the next, -1 the one before), as a tap on Next
// or a swipe does, and starts the new one's time.
func (r *Rotator) Step(now time.Time, avail []Slot, dir int) Screen {
	if len(avail) == 0 {
		avail = []Slot{{Screen: Clock, Duration: DefaultRotate}}
	}
	i := indexSlot(avail, r.cur)
	if i < 0 || !r.started {
		i = 0
	}
	n := len(avail)
	next := avail[((i+dir)%n+n)%n]
	r.started, r.cur, r.curDur, r.since = true, next.Screen, next.Duration, now
	r.saveOrder(avail)
	return r.cur
}

func indexSlot(l []Slot, s Screen) int {
	for i, x := range l {
		if x.Screen == s {
			return i
		}
	}
	return -1
}
