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
	MondayFirst bool
	Lang        string // what the date is written in, like "de"; "" is English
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
	Large       bool   // the icon is 16x16, not 8x8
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
	Large       bool   // the icon is 16x16, not 8x8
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

// Frame is the matrix for screen s at time t into the screen's life (t drives icons, blinking and
// flashing): W x H, one pixel per LED, black for an LED that is off. Text too wide for its room stands at
// its start; Marquee and Scrolled say how it moves.
func Frame(size Size, s Screen, t time.Duration) *image.RGBA { return frame(size, s, t, 0) }

// Scrolled is Frame with the moving text pos LEDs along its way: what the screen looks like then.
func Scrolled(size Size, s Screen, t time.Duration, pos int) *image.RGBA {
	return frame(size, s, t, max(pos, 0))
}

// Shape is how one LED is drawn.
type Shape uint8

const (
	Round Shape = iota
	Square
)

// Grid is where the LEDs are on the screen: Pitch pixels from one to the next, the first one's cell with
// its top left at X, Y.
type Grid struct{ Pitch, X, Y int }

// Fill is the largest whole LED pitch at which a matrix of size fits a w x h screen, centered.
func Fill(size Size, w, h int) Grid {
	if size.W <= 0 || size.H <= 0 {
		return Grid{}
	}
	p := min(w/size.W, h/size.H)
	return Grid{Pitch: p, X: (w - p*size.W) / 2, Y: (h - p*size.H) / 2}
}

// Panel draws matrix onto dst as LEDs, glowing dots with dim unlit ones between them, at g. What of dst
// the matrix does not cover is black.
func Panel(dst *image.RGBA, matrix *image.RGBA, g Grid, shape Shape) { panel(dst, matrix, g, shape) }

// Cells draws the part r of matrix as Panel would at that pitch, the glow of the LEDs just outside r
// included, as a picture of its own. LEDs past the matrix's edge are off.
func Cells(matrix *image.RGBA, r image.Rectangle, pitch int, shape Shape) *image.RGBA {
	return cells(matrix, r, pitch, shape)
}

// Icons is the names of the built-in icons.
func Icons() []string { return icons() }

// HasIcon is whether there is an icon of name, built in or given to SetOwn, for a place of 16x16 LEDs
// (large) or 8x8. Every icon there is has one for a large place.
func HasIcon(name string, large bool) bool { return hasIcon(name, large) }

// BuiltIn is the pictures of a built-in icon at 16x16 (large) or 8x8. It has no frames for a name that is
// not one, or that has no 16x16 drawing yet.
func BuiltIn(name string, large bool) Art { return builtIn(name, large) }
