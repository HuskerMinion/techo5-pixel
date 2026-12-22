// Package render draws the pixel display: a simulated LED matrix (64x32 on an Echo Show 5, 64x40 on
// an Echo Show 8), its fonts and icons, and the four screens. It knows nothing about the add-on API or
// Home Assistant: the add-on fills in the screen values and hands the result to the screen.
package render

import (
	"image"
	"image/color"
	"time"
)

// Size is the matrix in LEDs.
type Size struct{ W, H int }

var (
	Show5 = Size{64, 32}
	Show8 = Size{64, 40}
)

// Screen is one of Clock, Info, Music, Message or Custom.
type Screen interface{ isScreen() }

// Effect is a text coloring or blinking style for Message and Custom screens.
type Effect string

const (
	EffectNone     Effect = ""
	EffectRainbow  Effect = "rainbow"
	EffectGradient Effect = "gradient"
	EffectBlink    Effect = "blink"
)

// Clock is the pixel clock: big time, date, weather icon and temperature, weekday bar.
type Clock struct {
	Now         time.Time
	Use24h      bool
	WeatherIcon string // an icon name from Icons(), "" for none
	Temp        string // already formatted, like "72°" ; "" for none
}

// InfoRow is one line of the information screen.
type InfoRow struct {
	Icon  string // from Icons(), "" for none
	Text  string // already formatted, like "71.6°F"
	Color color.RGBA
}

// Info is weather and Home Assistant sensor values, a few rows with icons.
type Info struct{ Rows []InfoRow }

// Music is what plays: station or source, title scrolling, progress.
type Music struct {
	Source, Title, Artist string
	Progress              float64 // 0..1, negative when unknown (a live station)
	Playing               bool
}

// Message is a full-screen notification sent from Home Assistant.
type Message struct {
	Text        string
	Icon        string // from Icons(), "" for none
	Color       color.RGBA
	Color2      color.RGBA // second color for EffectGradient
	Effect      Effect
	Progress    float64 // 0..1 when HasProgress is true
	HasProgress bool
	Flash       bool // a flashing border
	Hold        bool // up until dismissed: after HoldBusy it moves little (HoldScroll)
}

// Custom is a pushed screen that takes part in the rotation.
type Custom struct {
	Text        string
	Icon        string // from Icons(), "" for none
	Color       color.RGBA
	Color2      color.RGBA // second color for EffectGradient
	Effect      Effect
	Progress    float64 // 0..1 when HasProgress is true
	HasProgress bool
}

func (Clock) isScreen()   {}
func (Info) isScreen()    {}
func (Music) isScreen()   {}
func (Message) isScreen() {}
func (Custom) isScreen()  {}

// Frame is the matrix for screen s at time t into the screen's life (t drives scrolling and flashing):
// W x H, one pixel per LED, black for an LED that is off.
func Frame(size Size, s Screen, t time.Duration) *image.RGBA { return frame(size, s, t) }

// Panel draws matrix onto dst as LEDs: round glowing dots with dim unlit LEDs, centered, scaled to the
// largest whole LED pitch that fits dst.
func Panel(dst *image.RGBA, matrix *image.RGBA) { panel(dst, matrix) }

// Icons is the names of the built-in 8x8 icons.
func Icons() []string { return icons() }

// Scrolls is whether s has text that moves on a matrix of size, so it needs more than a frame a second.
func Scrolls(size Size, s Screen) bool { return scrolls(size, s) }

// ScrollPass is how long one full pass of scrolling text takes on size, or 0 when s does not scroll.
func ScrollPass(size Size, s Screen) time.Duration { return scrollPass(size, s) }
