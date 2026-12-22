package render

import "time"

// HoldBusy is how long a held message may move freely. After it the message is up for hours perhaps, so
// its text mostly rests and its border flashes once a second.
const HoldBusy = time.Minute

// HoldScroll is a held message's scroll at elapsed into its showing, with one pass of its text taking
// pass: the scroll's own clock, whether the text moves, and how long until that changes. After HoldBusy
// it rests at its start, at least a minute and at least three times a pass, between single passes.
func HoldScroll(elapsed, pass time.Duration) (scrollT time.Duration, moving bool, until time.Duration) {
	if pass <= 0 {
		return 0, false, 0
	}
	elapsed = max(elapsed, 0)
	if elapsed < HoldBusy {
		return elapsed, true, HoldBusy - elapsed
	}
	rest := max(time.Minute, 3*pass)
	at := (elapsed - HoldBusy) % (rest + pass)
	if at < rest {
		return 0, false, rest - at
	}
	return at - rest, true, rest + pass - at
}
