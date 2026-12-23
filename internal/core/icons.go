package core

import (
	"fmt"
	"maps"
	"strings"
)

// weatherIcons are, for each Home Assistant weather condition, the icon names to try in order; the first
// the renderer has is used.
var weatherIcons = map[string][]string{
	"sunny":              {"sun", "sunny", "clear"},
	"clear-night":        {"moon", "night", "clear-night", "clearnight"},
	"partlycloudy":       {"partlycloudy", "partly-cloudy", "cloudsun", "sun-cloud", "cloud-sun", "cloud"},
	"partlycloudy-night": {"cloud", "cloudy"}, // TECHO5's own word for partly cloudy with the sun down
	"cloudy":             {"cloud", "cloudy"},
	"rainy":              {"rain", "rainy", "cloudrain", "cloud-rain", "drop", "cloud"},
	"pouring":            {"pouring", "rain", "cloudrain", "cloud-rain", "drop", "cloud"},
	"snowy":              {"snow", "snowy", "cloudsnow", "cloud-snow", "cloud"},
	"snowy-rainy":        {"snow", "cloudsnow", "rain", "cloudrain", "cloud"},
	"lightning":          {"lightning", "thunder", "bolt", "storm", "cloud"},
	"lightning-rainy":    {"lightning", "thunder", "bolt", "storm", "rain", "cloud"},
	"hail":               {"hail", "snow", "cloudsnow", "cloud"},
	"fog":                {"fog", "mist", "cloud"},
	"windy":              {"wind", "windy", "cloud"},
	"windy-variant":      {"wind", "windy", "cloud"},
	"exceptional":        {"warning"},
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
	"refrigerator":      "fridge",
	"freezer":           "fridge",
	"tumble-dryer":      "dryer",
	"washing-machine":   "washer",
	"tea":               "coffee",
	"shutters":          "blinds",
	"garage-door":       "garage",
	"user":              "person",
	"family":            "people",
	"bicycle":           "bike",
	"airplane":          "plane",
	"flight":            "plane",
	"christmas-tree":    "tree",
	"present":           "gift",
	"birthday":          "cake",
	"alarm-clock":       "alarm",
	"outlet":            "plug",
	"wi-fi":             "wifi",
	"pill":              "medicine",
	"pills":             "medicine",
	"cart":              "shopping",
	"arrow-up":          "up",
	"arrow-down":        "down",
	"close":             "cross",
	"garbage":           "trash",
	"vacuum":            "robot-vacuum",
	"television":        "tv",
	"parcel":            "package",
	"email":             "mail",
	"ac":                "air-conditioner",
	"aircon":            "air-conditioner",
	"air-conditioning":  "air-conditioner",
	"heater":            "radiator",
	"heating":           "radiator",
	"heatpump":          "heat-pump",
	"mower":             "robot-mower",
	"lawn-mower":        "robot-mower",
	"lawnmower":         "robot-mower",
	"electricity":       "power-meter",
	"electricity-meter": "power-meter",
	"energy":            "power-meter",
	"solar-inverter":    "inverter",
	"nas":               "server",
	"cpu":               "processor",
	"chip":              "processor",
	"ram":               "memory",
	"hard-disk":         "disk",
	"hard-drive":        "disk",
	"storage":           "disk",
	"offline":           "no-internet",
	"no-wifi":           "no-internet",
	"computer":          "laptop",
	"notebook":          "laptop",
	"loudspeaker":       "speaker",
	"headset":           "headphones",
	"mic":               "microphone",
	"gamepad":           "game-controller",
	"game":              "game-controller",
	"usd":               "dollar",
	"money":             "dollar",
	"eur":               "euro",
	"graph":             "chart",
	"bar-chart":         "chart",
	"trending-up":       "price-up",
	"trending-down":     "price-down",
	"subscribers":       "followers",
	"thumbs-up":         "like",
	"yt":                "youtube",
	"insta":             "instagram",
	"btc":               "bitcoin",
	"eth":               "ethereum",
	"ada":               "cardano",
}

// IconWords is the other words for icons, with the names they stand for.
func IconWords() map[string]string { return maps.Clone(iconNames) }

// IconChoice is an icon and the size asked for it.
type IconChoice struct {
	Name  string
	Sized bool // Large was asked for, or small: the setting does not count
	Large bool
}

// IsLarge is whether the icon is a large one, with def the setting's word.
func (c IconChoice) IsLarge(def bool) bool {
	if c.Sized {
		return c.Large
	}
	return def
}

// ParseIcon reads an icon that may have a size after a comma, like "washer,large". TECHO5 lets a command
// declare 8 arguments, and message and screen have them all, so the size has none of its own. An icon that
// has does not know has no name.
func ParseIcon(s string, has func(string) bool) (IconChoice, error) {
	s = CapText(s, MaxIconArg)
	if name := IconIfKnown(s, has); name != "" {
		return IconChoice{Name: name}, nil // the owner's own may have a comma in its name
	}
	i := strings.LastIndexByte(s, ',')
	if i < 0 {
		return IconChoice{}, nil
	}
	c := IconChoice{Name: IconIfKnown(s[:i], has)}
	if size := strings.TrimSpace(s[i+1:]); size != "" {
		if c.Large, c.Sized = ParseIconSize(size); !c.Sized {
			return IconChoice{}, fmt.Errorf("unknown icon size %q: use small or large", size)
		}
	}
	return c, nil
}

// IconIfKnown returns the icon of name, or of another word for it, when has accepts it, or "".
func IconIfKnown(name string, has func(string) bool) string {
	name = IconName(name)
	if name != "" && has != nil && has(name) {
		return name
	}
	if other := iconNames[name]; other != "" && has != nil && has(other) {
		return other
	}
	return ""
}
