package core

import (
	"maps"
	"strings"
)

// weatherIcons are, for each Home Assistant weather condition, the icon names to try in order; the first
// the renderer has is used.
var weatherIcons = map[string][]string{
	"sunny":           {"sun", "sunny", "clear"},
	"clear-night":     {"moon", "night", "clear-night", "clearnight"},
	"partlycloudy":    {"partlycloudy", "partly-cloudy", "cloudsun", "sun-cloud", "cloud-sun", "cloud"},
	"cloudy":          {"cloud", "cloudy"},
	"rainy":           {"rain", "rainy", "cloudrain", "cloud-rain", "drop", "cloud"},
	"pouring":         {"pouring", "rain", "cloudrain", "cloud-rain", "drop", "cloud"},
	"snowy":           {"snow", "snowy", "cloudsnow", "cloud-snow", "cloud"},
	"snowy-rainy":     {"snow", "cloudsnow", "rain", "cloudrain", "cloud"},
	"lightning":       {"lightning", "thunder", "bolt", "storm", "cloud"},
	"lightning-rainy": {"lightning", "thunder", "bolt", "storm", "rain", "cloud"},
	"hail":            {"hail", "snow", "cloudsnow", "cloud"},
	"fog":             {"fog", "mist", "cloud"},
	"windy":           {"wind", "windy", "cloud"},
	"windy-variant":   {"wind", "windy", "cloud"},
}

// WeatherIcon maps a Home Assistant weather condition to the first icon name has accepts, or "" for
// none (an unknown condition, or the renderer lacks every candidate).
func WeatherIcon(condition string, has func(name string) bool) string {
	c := strings.ToLower(strings.TrimSpace(condition))
	if c == "" || has == nil {
		return ""
	}
	cands := append([]string{c}, weatherIcons[c]...)
	for _, n := range cands {
		if has(n) {
			return n
		}
	}
	return ""
}

// iconNames are other words for an icon, and the name it has.
var iconNames = map[string]string{
	"refrigerator":    "fridge",
	"freezer":         "fridge",
	"tumble-dryer":    "dryer",
	"washing-machine": "washer",
	"tea":             "coffee",
	"shutters":        "blinds",
	"garage-door":     "garage",
	"user":            "person",
	"family":          "people",
	"bicycle":         "bike",
	"airplane":        "plane",
	"flight":          "plane",
	"christmas-tree":  "tree",
	"present":         "gift",
	"birthday":        "cake",
	"alarm-clock":     "alarm",
	"outlet":          "plug",
	"wi-fi":           "wifi",
	"pill":            "medicine",
	"pills":           "medicine",
	"cart":            "shopping",
	"arrow-up":        "up",
	"arrow-down":      "down",
	"close":           "cross",
	"garbage":         "trash",
	"vacuum":          "robot-vacuum",
	"television":      "tv",
	"parcel":          "package",
	"email":           "mail",
}

// IconWords is the other words for icons, with the names they stand for.
func IconWords() map[string]string { return maps.Clone(iconNames) }

// IconIfKnown returns the icon of name, or of another word for it, when has accepts it, or "".
func IconIfKnown(name string, has func(string) bool) string {
	name = strings.ToLower(strings.TrimSpace(name))
	if name != "" && has != nil && has(name) {
		return name
	}
	if other := iconNames[name]; other != "" && has != nil && has(other) {
		return other
	}
	return ""
}
