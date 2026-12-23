package app

import (
	"context"
	"log"
	"time"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// weatherEvery is how often the weather is looked at again while there is none or it is stale.
const weatherEvery = 2 * time.Minute

// Loop runs the app until shutdown, the connection ending or ctx. It sleeps until the next frame is due,
// and not at all while the page is out of view.
func Loop(ctx context.Context, a *App, events <-chan addonapi.Event, screens <-chan addonapi.ScreenEvent, done <-chan struct{}) error {
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	weather := time.NewTicker(weatherEvery)
	defer weather.Stop()
	defer func() {
		if err := a.SaveIcons(nowFn(), true); err != nil {
			log.Print(err)
		}
	}()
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
		case <-weather.C:
			opCtx, cancel := context.WithTimeout(ctx, opTimeout)
			a.RefreshWeather(opCtx, nowFn())
			_ = a.SaveIcons(nowFn(), false) // what waited; whoever sent it was told when it first failed
			cancel()
		case <-done:
			return nil
		case <-ctx.Done():
			return nil
		}
	}
}
