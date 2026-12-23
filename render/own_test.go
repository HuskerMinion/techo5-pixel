package render

import (
	"bytes"
	"image"
	"image/color"
	"testing"
	"time"
)

func TestOwnIcons(t *testing.T) {
	t.Cleanup(func() { SetOwn(nil) })
	red, blue := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 0, 255, 255}
	art := make(Art, 2)
	art[0][0], art[1][63] = red, blue
	info := Info{Rows: []InfoRow{{Icon: "rain", Text: "1"}}}
	before := Frame(Show5, info, 0)
	SetOwn(map[string]Art{"mine": art, "rain": art, "none": nil})

	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	if !drawIcon(img, "mine", 0, 0, 2, 0) || img.RGBAAt(1, 1) != red || img.RGBAAt(2, 0).A != 0 || img.RGBAAt(15, 15).A != 0 {
		t.Error("the first frame, twice as large")
	}
	img = image.NewRGBA(image.Rect(0, 0, 8, 8))
	if !drawIcon(img, "mine", 0, 0, 1, time.Second) || img.RGBAAt(7, 7) != blue || img.RGBAAt(0, 0).A != 0 {
		t.Error("the second frame, a second later")
	}
	if drawIcon(img, "none", 0, 0, 1, 0) {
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
