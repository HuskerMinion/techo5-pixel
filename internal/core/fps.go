package core

import "time"

// Frame intervals: a still screen draws once a second (the clock's colon); while text scrolls or a
// border flashes it draws 5 times a second. Every frame is a whole screen's picture for the device to
// decode: at 10 a second a Show 5 spent more than one of its cores on it.
const (
	StillEvery = time.Second
	AnimEvery  = 200 * time.Millisecond
)

// Interval is how long to wait before the next frame.
func Interval(scrolling, flashing bool) time.Duration {
	if scrolling || flashing {
		return AnimEvery
	}
	return StillEvery
}

// Scrolls is whether any text is wider than the room it has: widthOf is the renderer's TextWidth and
// room is how many LEDs wide it may be.
func Scrolls(widthOf func(string) int, room int, texts ...string) bool {
	if widthOf == nil {
		return false
	}
	for _, t := range texts {
		if t != "" && widthOf(t) > room {
			return true
		}
	}
	return false
}

// MatrixFor picks the LED matrix for a screen size in pixels: 64x40 on a screen as tall as the Show 8's,
// 64x32 otherwise (the Show 5). It returns width and height in LEDs.
func MatrixFor(screenW, screenH int) (w, h int) {
	if screenH >= 700 && screenW >= 1000 {
		return 64, 40
	}
	return 64, 32
}
