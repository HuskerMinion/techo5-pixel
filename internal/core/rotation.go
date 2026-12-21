package core

import "time"

// Screen is one of the rotating screens.
type Screen int

// The rotating screens, in the order they come.
const (
	Clock Screen = iota
	Info
	Music
)

var order = []Screen{Clock, Info, Music}

// Available lists the screens that take part in the rotation now: the clock always, the information
// screen when it is on and has rows, music when it is on and something plays.
func Available(s Settings, infoRows int, playing bool) []Screen {
	out := []Screen{Clock}
	if s.ShowInfo && infoRows > 0 {
		out = append(out, Info)
	}
	if s.ShowMusic && playing {
		out = append(out, Music)
	}
	return out
}

// Rotator keeps which screen shows and since when.
type Rotator struct {
	cur     Screen
	since   time.Time
	started bool
}

// Update returns the screen to show at now: the current one until its time is up or it is no longer
// available, then the next available one in order.
func (r *Rotator) Update(now time.Time, avail []Screen, dur time.Duration) Screen {
	if len(avail) == 0 {
		avail = []Screen{Clock}
	}
	if !r.started {
		r.started, r.cur, r.since = true, avail[0], now
		return r.cur
	}
	if !has(avail, r.cur) {
		r.cur, r.since = r.next(avail), now
		return r.cur
	}
	if now.Sub(r.since) >= dur {
		if len(avail) > 1 {
			r.cur = r.next(avail)
		}
		// With one screen, its time starts again, so Deadline stays ahead of now.
		r.since = now
	}
	return r.cur
}

// Restart starts the current screen's time again, as when a message has gone and the rotation resumes.
func (r *Rotator) Restart(now time.Time) { r.since = now }

// Deadline is when the current screen's time is up.
func (r *Rotator) Deadline(dur time.Duration) time.Time { return r.since.Add(dur) }

func (r *Rotator) next(avail []Screen) Screen {
	i := 0
	for k, s := range order {
		if s == r.cur {
			i = k
		}
	}
	for step := 1; step <= len(order); step++ {
		c := order[(i+step)%len(order)]
		if has(avail, c) {
			return c
		}
	}
	return avail[0]
}

func has(l []Screen, s Screen) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// Step moves dir places along the available screens (1 the next, -1 the one before), as a tap on Next
// or a swipe does, and starts the new one's time.
func (r *Rotator) Step(now time.Time, avail []Screen, dir int) Screen {
	if len(avail) == 0 {
		avail = []Screen{Clock}
	}
	i := index(avail, r.cur)
	if i < 0 || !r.started {
		i = 0
	}
	n := len(avail)
	r.started, r.cur, r.since = true, avail[((i+dir)%n+n)%n], now
	return r.cur
}

// Jump shows the available screen at i, as a tap on one of the page dots does, and starts its time.
func (r *Rotator) Jump(now time.Time, avail []Screen, i int) Screen {
	if i >= 0 && i < len(avail) {
		r.started, r.cur, r.since = true, avail[i], now
	}
	return r.cur
}

// Index is where the current screen is among avail, or -1.
func (r *Rotator) Index(avail []Screen) int { return index(avail, r.cur) }

func index(l []Screen, s Screen) int {
	for i, x := range l {
		if x == s {
			return i
		}
	}
	return -1
}
