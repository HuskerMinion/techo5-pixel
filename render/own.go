package render

import (
	"image/color"
	"sync"
)

// Art is an 8x8 icon that is not built in: its frames, row by row, one second each. A color with no alpha
// is an LED that is off.
type Art [][64]color.RGBA

var (
	ownMu sync.RWMutex
	own   map[string]Art
)

// SetOwn gives the icons that are not built in, by name, in place of those given before. One with a
// built-in icon's name is drawn instead of it. The map is not to be changed afterwards.
func SetOwn(icons map[string]Art) {
	ownMu.Lock()
	defer ownMu.Unlock()
	own = icons
}

func ownIcon(name string) (Art, bool) {
	ownMu.RLock()
	defer ownMu.RUnlock()
	a := own[name]
	return a, len(a) > 0
}
