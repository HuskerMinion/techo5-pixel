package app

import (
	"testing"

	"github.com/HuskerMinion/techo5-pixel/internal/core"
	"github.com/HuskerMinion/techo5-pixel/render"
)

// Every condition TECHO5 may send has a built-in icon, in both sizes: Home Assistant's, and TECHO5's own
// partlycloudy-night.
func TestEveryConditionHasAnIcon(t *testing.T) {
	for _, c := range []string{"clear-night", "cloudy", "exceptional", "fog", "hail", "lightning", "lightning-rainy",
		"partlycloudy", "partlycloudy-night", "pouring", "rainy", "snowy", "snowy-rainy", "sunny", "windy", "windy-variant"} {
		for _, large := range []bool{false, true} {
			has := func(n string) bool { return render.HasIcon(n, large) }
			if n := core.WeatherIcon(c, has); n == "" {
				t.Errorf("%s (large %v) has no icon", c, large)
			}
		}
	}
}
