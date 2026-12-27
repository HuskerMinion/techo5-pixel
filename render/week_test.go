package render

import (
	"testing"
	"time"
)

// TestWeekDashes checks that only today's dash lights up in either week order.
func TestWeekDashes(t *testing.T) {
	sunday := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	for _, mondayFirst := range []bool{false, true} {
		first := sunday
		if mondayFirst {
			first = sunday.AddDate(0, 0, 1)
		}
		for _, size := range []Size{Show5, Show8} {
			for d := 0; d < 7; d++ {
				m := Frame(size, Clock{Now: first.AddDate(0, 0, d), MondayFirst: mondayFirst}, 0)
				y := (m.Bounds().Dy()-32)/2 + 30
				for i := 0; i < 7; i++ {
					if lit := m.RGBAAt(28+i*5, y) == white; lit != (i == d) {
						t.Errorf("%v, Monday first %v, day %d: dash %d lit is %v", size, mondayFirst, d, i, lit)
					}
				}
			}
		}
	}
}
