package app

import (
	"context"
	"time"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// Loop runs the app until shutdown, the connection ending or ctx. It sleeps until the next frame is due,
// and not at all while the page is out of view.
func Loop(ctx context.Context, a *App, events <-chan addonapi.Event, screens <-chan addonapi.ScreenEvent, done <-chan struct{}) error {
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for {
		wait := a.Step(ctx, nowFn())
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		if wait > 0 {
			timer.Reset(wait)
		}
		var tick <-chan time.Time
		if wait > 0 {
			tick = timer.C
		}
		select {
		case ev, ok := <-events:
			if !ok {
				return nil
			}
			opCtx, cancel := context.WithTimeout(ctx, opTimeout*2)
			stop := a.Event(opCtx, ev, nowFn())
			cancel()
			if stop {
				return nil
			}
		case ev, ok := <-screens:
			if !ok {
				screens = nil
				continue
			}
			opCtx, cancel := context.WithTimeout(ctx, opTimeout)
			a.Screen(opCtx, ev, nowFn())
			cancel()
		case <-tick:
		case <-done:
			return nil
		case <-ctx.Done():
			return nil
		}
	}
}
