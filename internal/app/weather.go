package app

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"github.com/HuskerMinion/techo5-pixel/internal/core"
	"github.com/HuskerMinion/techo5-pixel/render"
)

// The information screen's weather colors: the reading now in white, today's in amber, the hours ahead
// dimmer, so the rows tell apart at a glance.
var (
	weatherNowColor   = color.RGBA{255, 255, 255, 255}
	weatherTodayColor = color.RGBA{255, 176, 32, 255}
	weatherHourColor  = color.RGBA{120, 190, 255, 255}
)

// weatherRows is the device's weather as information rows: now (the condition's icon, the temperature
// and the humidity) and today (the high and low), then the next hours, each its own row. None when the
// weather is off in the settings or the device has none.
func (a *App) weatherRows() (now, hours []render.InfoRow) {
	w := a.weather
	if !a.set.ShowWeather || !w.Available {
		return nil, nil
	}
	if c := w.Current; c != nil {
		txt := ""
		if c.Temperature != nil {
			txt = fmt.Sprintf("%.0f°%s", *c.Temperature, w.Units)
		}
		if c.Humidity != nil {
			txt += fmt.Sprintf(" %.0f%%", *c.Humidity)
		}
		if txt = strings.TrimSpace(txt); txt != "" {
			now = append(now, render.InfoRow{Icon: core.WeatherIcon(c.Condition, a.has), Text: txt, Color: weatherNowColor})
		}
	}
	if t := w.Today; t != nil && (t.High != nil || t.Low != nil) {
		// A small tile of the screen: "72/55", no icon, so both numbers fit.
		var parts []string
		if t.High != nil {
			parts = append(parts, fmt.Sprintf("%.0f", *t.High))
		}
		if t.Low != nil {
			parts = append(parts, fmt.Sprintf("%.0f", *t.Low))
		}
		now = append(now, render.InfoRow{Text: strings.Join(parts, "/"), Color: weatherTodayColor})
	}
	use24 := a.set.Use24h(a.device24h)
	for _, h := range w.Hours {
		if h.Temperature == nil {
			continue
		}
		at, err := time.Parse(time.RFC3339, h.Time)
		if err != nil {
			continue
		}
		// A small tile too: the hour and the temperature, "3P 64", no icon.
		hours = append(hours, render.InfoRow{
			Text:  hourLabel(at.In(a.loc), use24) + fmt.Sprintf(" %.0f", *h.Temperature),
			Color: weatherHourColor,
		})
	}
	return now, hours
}

// hourLabel is an hour as the clock tells it, short enough for a small tile: "15", or "3P".
func hourLabel(t time.Time, use24 bool) string {
	if use24 {
		return t.Format("15")
	}
	return strings.TrimSuffix(t.Format("3PM"), "M")
}
