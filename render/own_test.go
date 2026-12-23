package render

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"time"
)

// art is an icon of side with one LED lit in each frame: the first in the top left corner, the second in
// the bottom right.
func art(side int, first, second color.RGBA) Art {
	a := Art{Side: side, Frames: [][]color.RGBA{make([]color.RGBA, side*side), make([]color.RGBA, side*side)}}
	a.Frames[0][0], a.Frames[1][side*side-1] = first, second
	return a
}

func TestOwnIcons(t *testing.T) {
	t.Cleanup(func() { SetOwn(nil) })
	red, blue := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}
	info := Info{Rows: []InfoRow{{Icon: "rain", Text: "1"}}}
	before := Frame(Show5, info, 0)
	small := art(8, red, blue)
	SetOwn(map[string]Art{"mine": small, "rain": small, "none": {}})

	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	if !drawIcon(img, "mine", 0, 0, true, 0) || img.RGBAAt(1, 1) != red || img.RGBAAt(2, 0).A != 0 || img.RGBAAt(15, 15).A != 0 {
		t.Error("the first frame, twice as large")
	}
	img = image.NewRGBA(image.Rect(0, 0, 8, 8))
	if !drawIcon(img, "mine", 0, 0, false, time.Second) || img.RGBAAt(7, 7) != blue || img.RGBAAt(0, 0).A != 0 {
		t.Error("the second frame, a second later")
	}
	if drawIcon(img, "none", 0, 0, false, 0) || HasIcon("none", true) {
		t.Error("an icon with no frames was drawn")
	}
	// One of a built-in icon's name takes its place, its large weather art too, until it is gone.
	mine := Frame(Show5, info, 0)
	if mine.RGBAAt(2, 2) != red || bytes.Equal(before.Pix, mine.Pix) {
		t.Error("the information tile keeps the built-in art")
	}
	SetOwn(nil)
	if !bytes.Equal(before.Pix, Frame(Show5, info, 0).Pix) {
		t.Error("the built-in icon does not come back")
	}
}

// One drawn at 16x16 is not made smaller: a small place has the built-in icon of that name, or none and
// its room goes to the text.
func TestOwnLargeIcons(t *testing.T) {
	t.Cleanup(func() { SetOwn(nil) })
	red, blue := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}
	draw := func(name string, large bool, at time.Duration) (*image.RGBA, bool) {
		img := image.NewRGBA(image.Rect(0, 0, 20, 20))
		return img, drawIcon(img, name, 0, 0, large, at)
	}
	bell, _ := draw("bell", false, 0)
	big := art(16, red, blue)
	SetOwn(map[string]Art{"mine": big, "bell": big, "music-note": big})

	for _, name := range []string{"mine", "bell"} {
		one, ok := draw(name, true, 0)
		two, _ := draw(name, true, time.Second)
		if !ok || one.RGBAAt(0, 0) != red || lit(one) != 1 || two.RGBAAt(15, 15) != blue || lit(two) != 1 {
			t.Errorf("%s is not drawn as it is", name)
		}
	}
	if img, ok := draw("bell", false, 0); !ok || !bytes.Equal(img.Pix, bell.Pix) {
		t.Error("a small place does not have the built-in bell")
	}
	if img, ok := draw("mine", false, 0); ok || lit(img) != 0 || HasIcon("mine", false) || !HasIcon("mine", true) {
		t.Error("a 16x16 icon was drawn in a small place")
	}
	for _, size := range []Size{Show5, Show8} {
		for name, two := range map[string][2]Screen{
			"message": {Message{Text: "EIGHT LE", Icon: "mine"}, Message{Text: "EIGHT LE"}},
			"screen":  {Custom{Text: "EIGHT LETTERS", Icon: "mine"}, Custom{Text: "EIGHT LETTERS"}},
			"tile":    {Info{Rows: []InfoRow{{Text: "1"}, {Icon: "mine", Text: "12345"}}}, Info{Rows: []InfoRow{{Text: "1"}, {Text: "12345"}}}},
		} {
			if !bytes.Equal(Frame(size, two[0], 0).Pix, Frame(size, two[1], 0).Pix) {
				t.Errorf("%v %s: an icon that does not fit leaves a gap", size, name)
			}
		}
		// The two places that are large whatever was asked for.
		if f := Frame(size, Info{Rows: []InfoRow{{Icon: "mine", Text: "1"}}}, 0); f.RGBAAt(2, 2) != red {
			t.Errorf("%v: not on the information screen's top row", size)
		}
		if f := Frame(size, Music{Source: "X", Title: "Y"}, 0); f.RGBAAt(2, (size.H-32)/2+2) != red {
			t.Errorf("%v: not on the music screen", size)
		}
	}
}
