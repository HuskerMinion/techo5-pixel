package app

import (
	"context"
	"log"
	"time"

	"github.com/HuskerMinion/techo5-pixel/render"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The display is in view in two ways: as its page, opened from the drawer or for a message, and as the
// home face, when the owner chose it on TECHO5's Clock style. Both draw the same scene. The face comes and
// goes with TECHO5's clock, which face.state says; nothing is drawn while neither is in view. How bright
// the screen is, and when it dims or goes dark, is TECHO5's: it sets the backlight, whatever is drawn.
//
// A face can be up all day, so it moves a little against burn-in, unlit LEDs and all. TECHO5 moves its own
// clock but not an add-on's face. The LEDs are a pixel or so smaller than on the page, which leaves at
// least one LED's room to move in both ways: see drift.

// faceStale is how long a face out of view keeps the messages that end on their own. It is away for a
// voice turn for seconds; what was news before the night is not in the morning.
const faceStale = time.Minute

// driftLate is how long the face waits for a new picture to move with before it sends one to move.
const driftLate = 2 * time.Minute

// onFace is whether what is in view is the home face, and not the page.
func (a *App) onFace() bool { return a.face && !a.page }

// setView notes that the page or the face came into view or went.
func (a *App) setView(ctx context.Context, page, face bool, now time.Time) {
	was := a.visible
	if page != a.page {
		a.setDisplayEntity(ctx, page)
	}
	if a.page && !page {
		// The owner left the page or a ring covered it: messages wait no more.
		a.forMessage, a.showingMsg = false, false
		a.queue.Clear()
	}
	a.page, a.face, a.visible = page, face, page || face
	switch {
	case a.visible && !was:
		if !page && now.Sub(a.hiddenAt) > faceStale {
			a.queue.DropTimed()
		}
		a.animStart, a.scroll = now, nil
		a.pics.unseen()
		a.retryWait, a.retryAt = 0, time.Time{}
		a.curValid = false
		a.rot.Restart(now)
	case was && !a.visible:
		a.hiddenAt = now
	}
}

// faceStatus takes what the device says of the home face.
func (a *App) faceStatus(ctx context.Context, s addonapi.FaceStatus, now time.Time) {
	a.setView(ctx, a.page, s.Chosen && s.Shown, now)
}

// askFace asks whether the display is the home face, on a device that has them and granted it.
func (a *App) askFace(ctx context.Context, now time.Time) {
	if !a.canFace {
		return
	}
	s, err := a.api.FaceStatus(ctx)
	if err != nil {
		log.Printf("face.status: %v", err)
		return
	}
	a.faceStatus(ctx, s, now)
}

// faceGrid is where the LEDs are on the home face at minute: at the largest pitch that leaves an LED's
// room to spare both ways, moved by drift.
func faceGrid(size render.Size, w, h int, minute int64) render.Grid {
	p := min(w/(size.W+1), h/(size.H+1))
	dx, dy := drift(p, minute)
	return render.Grid{Pitch: p, X: (w-p*size.W-p)/2 + dx, Y: (h-p*size.H-p)/2 + dy}
}

// drift is how far the face is moved at minute, from 0 to p pixels each way: one pixel a minute, across
// and back, and one down (later up) at each end. It stands in each of the (p+1) x (p+1) places as long as
// in any other, so no part of an LED or of the dark between them stays where it is.
func drift(p int, minute int64) (dx, dy int) {
	if p < 1 {
		return 0, 0
	}
	n := int64(p) + 1
	row, col := minute/n, minute%n
	if row%2 == 1 {
		col = int64(p) - col
	}
	down := row % (2 * int64(p))
	if down > int64(p) {
		down = 2*int64(p) - down
	}
	return int(col), int(down)
}

// grid is where the LEDs are now. The page fills the screen; the face moves, but not while its text does,
// and with a picture that is due anyway (fresh) unless none comes for driftLate.
func (a *App) grid(now time.Time, fresh bool) render.Grid {
	if !a.onFace() {
		return render.Fill(a.matrix, a.screen.Dx(), a.screen.Dy())
	}
	minute := now.Unix() / 60
	moving := a.scroll != nil && a.scroll.pos > 0
	if a.driftAt.IsZero() || minute != a.driftMinute && !moving && (fresh || now.Sub(a.driftAt) >= driftLate) {
		a.driftMinute, a.driftAt = minute, now
	}
	return faceGrid(a.matrix, a.screen.Dx(), a.screen.Dy(), a.driftMinute)
}
