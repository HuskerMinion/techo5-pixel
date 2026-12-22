package render

import (
	"testing"
	"time"
)

// The seven dashes under the clock run from Sunday to Saturday, and only today's is lit.
func TestTheWeekStartsOnSunday(t *testing.T) {
	sunday := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	for _, size := range []Size{Show5, Show8} {
		for d := 0; d < 7; d++ {
			m := Frame(size, Clock{Now: sunday.AddDate(0, 0, d)}, 0)
			y := (m.Bounds().Dy()-32)/2 + 30
			for i := 0; i < 7; i++ {
				if lit := m.RGBAAt(28+i*5, y) == white; lit != (i == d) {
					t.Errorf("%v, day %d: dash %d lit is %v", size, d, i, lit)
				}
			}
		}
	}
}
