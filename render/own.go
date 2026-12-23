package render

import (
	"image/color"
	"sync"
)

// Art is an icon as pixels: its frames, row by row, one second each. Side is 8 or 16, the LEDs along each
// side of it. A color with no alpha is an LED that is off.
type Art struct {
	Side   int
	Frames [][]color.RGBA
}

var (
	ownMu sync.RWMutex
	own   map[string]Art
)

// SetOwn gives the icons that are not built in, by name, in place of those given before. One with a
// built-in icon's name is drawn instead of it wherever it fits. The map is not to be changed afterwards.
func SetOwn(icons map[string]Art) {
	ownMu.Lock()
	defer ownMu.Unlock()
	own = icons
}

// ownIcon is the icon of name given to SetOwn, if it can be drawn at that size: one of 8x8 can be doubled
// for a large place, one of 16x16 is not shrunk for a small one.
func ownIcon(name string, large bool) (Art, bool) {
	ownMu.RLock()
	defer ownMu.RUnlock()
	a := own[name]
	return a, len(a.Frames) > 0 && (large || a.Side == 8)
}

// OwnLarge is whether the icon of name given to SetOwn is one of 16x16.
func OwnLarge(name string) bool {
	ownMu.RLock()
	defer ownMu.RUnlock()
	a := own[name]
	return len(a.Frames) > 0 && a.Side == 16
}
