package app

import (
	"context"
	"fmt"
	"hash/fnv"
	"image"
	"time"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The pictures the device holds for the display. The device keeps what it is sent, so a picture sent once
// is shown again, or somewhere else, by naming it in the scene: a colon that blinks, a border that
// flashes and text that moves send nothing new.
//
// The device decodes an add-on's pictures 8 at once and then 2 a second, and draws a gray box for one
// that is not ready. It does not say when one is, so the album keeps count as the device does, on the slow
// side, and says when a picture can be relied on.

const (
	maxTiles = 40 // pieces of text held at once; the device holds 64 pictures of any kind

	decodeBurst = 8.0
	decodeRate  = 1.9 // a second; the device's is 2
	// How long one takes on the slowest Show once its turn comes, generously, and how long the device may
	// take to draw a scene it was sent.
	decodeScreen = 350 * time.Millisecond
	decodeTile   = 40 * time.Millisecond
	drawWithin   = 200 * time.Millisecond
	// A picture not drawn for this long may have been let go by the device, and is counted as new.
	decodedFor = 10 * time.Second
)

// picture is one the device holds.
type picture struct {
	name   string
	key    uint64 // what is on it
	screen bool   // a whole screen, not a piece
	cost   int    // of the device's room for the add-on's pictures
	used   uint64 // when it was last wanted, by the album's count
	seen   time.Time
	ready  time.Time // when it can be drawn; zero before it was in a scene
}

type album struct {
	api  API
	held map[string]*picture
	tick uint64
	last uint64 // tick as this frame began: what was wanted since is not let go

	left  float64 // pictures the device would decode at once now, as counted
	at    time.Time
	until time.Time // when the device is through with those it has
}

func newAlbum(api API) album { return album{api: api, held: map[string]*picture{}, left: decodeBurst} }

// keyOf names what is on a picture by what it is made of.
func keyOf(pix []byte, parts ...int) uint64 {
	h := fnv.New64a()
	_, _ = h.Write(pix)
	for _, p := range parts {
		_, _ = fmt.Fprintf(h, ",%d", p)
	}
	return h.Sum64()
}

func costOf(w, h int) int { return addonapi.ImageCost(w, h, 0) }

// find is the held picture of key, now wanted.
func (l *album) find(key uint64) *picture {
	for _, p := range l.held {
		if p.key == key {
			l.tick++
			p.used = l.tick
			return p
		}
	}
	return nil
}

// used is the room the held pictures take, name's left out.
func (l *album) used(but string) int {
	n := 0
	for name, p := range l.held {
		if name != but {
			n += p.cost
		}
	}
	return n
}

// oldest is the held picture longest not wanted that is neither in the scene shown nor in the one being
// made, of one kind or (any) of either; nil with none.
func (l *album) oldest(shown func(string) bool, screen, any bool) *picture {
	var out *picture
	for _, p := range l.held {
		if (any || p.screen == screen) && p.used <= l.last && !shown(p.name) && (out == nil || p.used < out.used) {
			out = p
		}
	}
	return out
}

// room is a name for a new picture of cost, made free by letting go of the ones longest not wanted, never
// one in the scene shown. "" when there is none.
func (l *album) room(ctx context.Context, screen bool, cost int, shown func(string) bool) (string, error) {
	prefix, most := "led_", maxTiles
	if screen {
		prefix, most = "matrix_", addonapi.MaxImageBudget/cost
	}
	name := ""
	for i := 0; i < most && name == ""; i++ {
		if n := fmt.Sprintf("%s%d", prefix, i); l.held[n] == nil {
			name = n
		}
	}
	if name == "" {
		p := l.oldest(shown, screen, false)
		if p == nil {
			return "", nil
		}
		name = p.name // the new one takes its place
	}
	for l.used(name)+cost > addonapi.MaxImageBudget {
		p := l.oldest(func(n string) bool { return n == name || shown(n) }, screen, true)
		if p == nil {
			return "", nil
		}
		if _, err := l.api.DropImage(ctx, p.name); err != nil {
			return "", fmt.Errorf("image.drop: %w", err)
		}
		delete(l.held, p.name)
	}
	return name, nil
}

// put sends a picture of key under name.
func (l *album) put(ctx context.Context, name string, key uint64, screen bool, size image.Point, data []byte) (*picture, error) {
	if _, err := l.api.PutImage(ctx, name, data); err != nil {
		return nil, fmt.Errorf("image.put: %w", err)
	}
	l.tick++
	p := &picture{name: name, key: key, screen: screen, cost: costOf(size.X, size.Y), used: l.tick}
	l.held[name] = p
	return p, nil
}

// drawn notes that the device was sent a scene with the pictures of names, in the order it draws them.
func (l *album) drawn(names []string, now time.Time) {
	l.left = min(decodeBurst, l.left+max(now.Sub(l.at), 0).Seconds()*decodeRate)
	l.at = now
	for _, n := range names {
		p := l.held[n]
		if p == nil {
			continue
		}
		if p.ready.IsZero() || now.Sub(p.seen) > decodedFor {
			start := now
			if l.left < 1 {
				start = now.Add(time.Duration((1 - l.left) / decodeRate * float64(time.Second)))
			}
			l.left--
			took := decodeTile
			if p.screen {
				took = decodeScreen
			}
			if l.until.After(start) {
				start = l.until
			}
			l.until = start.Add(took)
			p.ready = l.until.Add(drawWithin)
		}
		p.seen = now
	}
}

// unseen forgets what the device has decoded: while the display was out of view it drew nothing.
func (l *album) unseen() {
	for _, p := range l.held {
		p.ready = time.Time{}
	}
}

// isReady is whether the picture has been in a scene long enough to be drawn.
func (p *picture) isReady(now time.Time) bool {
	return !p.ready.IsZero() && !now.Before(p.ready)
}
