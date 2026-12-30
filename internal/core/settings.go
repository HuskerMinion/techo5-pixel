// Package core is the logic of the pixel display that needs neither the add-on API nor the renderer:
// the settings, the rotation, the message queue, the weather icons and the frame rate. It is tested on
// its own.
package core

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Setting keys, as addon.json declares them.
const (
	KeyRotate      = "rotate_seconds"
	KeyClock       = "clock_format"
	KeyMondayFirst = "week_starts_monday"
	KeyShowWeather = "show_weather"
	KeyShowInfo    = "show_info"
	KeyMusic       = "music"
	KeyShape       = "pixel_shape"
	KeyMessageSecs = "message_seconds"
	KeyIconSize    = "icon_size"
)

// Limits and defaults.
const (
	DefaultRotate    = 10 * time.Second
	MinRotate        = 3 * time.Second
	MaxRotate        = 120 * time.Second
	DefaultMessage   = 10 * time.Second
	MinMessage       = time.Second
	MaxMessage       = 10 * time.Minute
	MaxRepeat        = 20
	MinScreenMinutes = time.Minute
	MaxScreenMinutes = 1440 * time.Minute

	MaxNameLen   = 32
	MaxTextLen   = 200
	MaxInfoText  = 64
	MaxSourceLen = 64
	MaxTrackLen  = 128
	MaxIconLen   = 32
	MaxIconArg   = 40 // an icon, a comma and its size
	MaxColorLen  = 16
	MaxColorsLen = 32 // two colors and a comma
	MaxEffectLen = 16
)

// Text effects.
const (
	EffectNone     = ""
	EffectRainbow  = "rainbow"
	EffectGradient = "gradient"
	EffectBlink    = "blink"
)

// Clock formats.
const (
	ClockAuto = "auto" // the device's own 12 or 24 hour setting
	Clock12   = "12"
	Clock24   = "24"
)

// When the music screen shows, as the setting's choices say it. It took the place of an on/off setting,
// show_music, whose saved value TECHO5 does not hand on: it gives an add-on only what addon.json declares.
const (
	MusicOff      = "off"
	MusicRotation = "in the rotation"
	MusicPriority = "priority while playing" // the only screen while something plays; messages still win
)

// Pixel shapes.
const (
	ShapeRound  = "round"
	ShapeSquare = "square"
)

// Icon sizes, as the setting's choices say them.
const (
	IconSmall = "small (8x8)"
	IconLarge = "large (16x16)"
)

// ParseIconSize reads an icon size: small or 8x8, large or 16x16, or one of the setting's choices.
func ParseIconSize(s string) (large, ok bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "small", "8x8", IconSmall:
		return false, true
	case "large", "16x16", IconLarge:
		return true, true
	}
	return false, false
}

// Settings are the owner's settings, parsed and held to their limits.
type Settings struct {
	Rotate      time.Duration
	Clock       string
	MondayFirst bool
	ShowWeather bool
	ShowInfo    bool
	Music       string
	Square      bool // square pixels, not round ones
	MessageDur  time.Duration
	LargeIcons  bool // 16x16 icons in messages and screens, not 8x8 ones
}

// DefaultSettings is what an add-on with no saved settings runs on.
func DefaultSettings() Settings {
	return Settings{Rotate: DefaultRotate, Clock: ClockAuto, ShowWeather: true, ShowInfo: true, Music: MusicRotation, MessageDur: DefaultMessage}
}

// ParseSettings reads the values the daemon sends (numbers as float64, booleans, strings) and holds
// each to its limits; a missing or unreadable value keeps its default.
func ParseSettings(v map[string]any) Settings {
	s := DefaultSettings()
	if n, ok := number(v[KeyRotate]); ok {
		s.Rotate = Seconds(n, MinRotate, MaxRotate)
	}
	if n, ok := number(v[KeyMessageSecs]); ok {
		s.MessageDur = Seconds(n, MinMessage, MaxMessage)
	}
	if str, ok := v[KeyClock].(string); ok {
		switch strings.TrimSpace(str) {
		case Clock12, "12h":
			s.Clock = Clock12
		case Clock24, "24h":
			s.Clock = Clock24
		case ClockAuto, "":
			s.Clock = ClockAuto
		}
	}
	if b, ok := boolean(v[KeyMondayFirst]); ok {
		s.MondayFirst = b
	}
	if b, ok := boolean(v[KeyShowWeather]); ok {
		s.ShowWeather = b
	}
	if b, ok := boolean(v[KeyShowInfo]); ok {
		s.ShowInfo = b
	}
	if str, ok := v[KeyMusic].(string); ok {
		switch str = strings.TrimSpace(str); str {
		case MusicOff, MusicRotation, MusicPriority:
			s.Music = str
		}
	}
	if str, ok := v[KeyShape].(string); ok {
		s.Square = strings.TrimSpace(str) == ShapeSquare
	}
	if str, ok := v[KeyIconSize].(string); ok {
		s.LargeIcons, _ = ParseIconSize(str)
	}
	return s
}

// Use24h is whether the clock shows 24 hours, given the device's own setting.
func (s Settings) Use24h(device bool) bool {
	switch s.Clock {
	case Clock12:
		return false
	case Clock24:
		return true
	}
	return device
}

func clampDur(d, lo, hi time.Duration) time.Duration { return min(max(d, lo), hi) }

// Seconds is n seconds held to lo and hi. The limits are applied before the conversion: a number too big
// for a Duration converts to anything at all.
func Seconds(n float64, lo, hi time.Duration) time.Duration {
	return time.Duration(min(max(n, lo.Seconds()), hi.Seconds()) * float64(time.Second))
}

// Minutes is n minutes held to lo and hi, clamped before conversion.
func Minutes(n float64, lo, hi time.Duration) time.Duration {
	return time.Duration(min(max(n, lo.Minutes()), hi.Minutes()) * float64(time.Minute))
}

// CapText trims s and cuts it to at most maxRunes runes.
func CapText(s string, maxRunes int) string {
	s = strings.TrimSpace(s)
	if maxRunes <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	n := 0
	for i := range s {
		if n == maxRunes {
			return strings.TrimSpace(s[:i])
		}
		n++
	}
	return s
}

// NormalizeName trims, caps to MaxNameLen runes, and lowercases a screen or message name.
func NormalizeName(s string) string {
	return strings.ToLower(CapText(s, MaxNameLen))
}

// ParseProgress reads a percentage (0..100) and returns 0..1. Unreadable or negative values return false.
func ParseProgress(v any) (float64, bool) {
	n, ok := ParseNumber(v)
	if !ok || n < 0 {
		return 0, false
	}
	return min(n, 100) / 100, true
}

// ParseEffect validates a text effect name.
func ParseEffect(s string) (string, error) {
	s = strings.ToLower(CapText(s, MaxEffectLen))
	switch s {
	case EffectNone, EffectRainbow, EffectGradient, EffectBlink:
		return s, nil
	}
	return "", fmt.Errorf("unknown effect %q: use rainbow, gradient or blink", s)
}

func number(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, x == x
	case int:
		return float64(x), true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f, err == nil && f == f
	}
	return 0, false
}

func boolean(v any) (bool, bool) {
	switch x := v.(type) {
	case bool:
		return x, true
	case string:
		b, err := strconv.ParseBool(strings.TrimSpace(x))
		return b, err == nil
	}
	return false, false
}

var colorNames = map[string]color.RGBA{
	"white":  {255, 255, 255, 255},
	"red":    {255, 40, 40, 255},
	"green":  {40, 220, 60, 255},
	"blue":   {60, 100, 255, 255},
	"yellow": {255, 210, 0, 255},
	"orange": {255, 130, 0, 255},
	"purple": {170, 70, 255, 255},
	"pink":   {255, 90, 180, 255},
	"cyan":   {0, 220, 230, 255},
}

// ParseColor reads a color name (red, green, blue, yellow, orange, white, purple, pink, cyan) or
// #rrggbb; anything else, or empty, is def.
func ParseColor(s string, def color.RGBA) color.RGBA {
	s = strings.ToLower(strings.TrimSpace(s))
	if c, ok := colorNames[s]; ok {
		return c
	}
	if len(s) == 7 && s[0] == '#' {
		if n, err := strconv.ParseUint(s[1:], 16, 32); err == nil {
			return color.RGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}
		}
	}
	return def
}

// ParseBool reads a command argument that may be a bool, a number or text.
func ParseBool(v any, def bool) bool {
	if b, ok := boolean(v); ok {
		return b
	}
	if n, ok := number(v); ok {
		return n != 0
	}
	return def
}

// ParseNumber reads a command argument that may be a number or text.
func ParseNumber(v any) (float64, bool) { return number(v) }
