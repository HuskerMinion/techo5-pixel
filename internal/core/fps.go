package core

import "time"

// Frame intervals. A still screen is looked at once a second (the clock's colon), a flashing border 5
// times a second, and moving text goes one LED every ScrollEvery, which is as often as TECHO5 draws an
// add-on's page. Moving text sends no pictures but the few new letters coming in.
const (
	StillEvery  = time.Second
	AnimEvery   = 200 * time.Millisecond
	ScrollEvery = 100 * time.Millisecond
)

// Rests of moving text at its start, before it goes round.
const (
	RestStart = time.Second      // before the first pass, and between a message's passes
	RestMusic = 15 * time.Second // between passes of the same title or custom screen
	RestHeld  = time.Minute      // between passes of a message held long, or three passes when that is more
)

// Interval is how long to wait before the next look at a screen whose text does not move.
func Interval(flashing bool) time.Duration {
	if flashing {
		return AnimEvery
	}
	return StillEvery
}

// PassTime is how long text takes to go round once, period LEDs, from the moment its screen comes up: its
// rest at the start and the time its first pieces take to load.
func PassTime(period int) time.Duration {
	if period <= 0 {
		return 0
	}
	return RestStart + 2*time.Second + time.Duration(period)*ScrollEvery
}

// MatrixFor picks the LED matrix for a screen size in pixels: 64x40 on a screen as tall as the Show 8's,
// 64x32 otherwise (the Show 5). It returns width and height in LEDs.
func MatrixFor(screenW, screenH int) (w, h int) {
	if screenH >= 700 && screenW >= 1000 {
		return 64, 40
	}
	return 64, 32
}
