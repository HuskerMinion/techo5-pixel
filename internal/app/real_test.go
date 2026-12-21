package app

import (
	"image"
	"testing"
	"time"

	"github.com/HuskerMinion/techo5-pixel/render"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The real renderer's picture fits one image.put and the page's canvas is one the device accepts.
func TestRealRendererFitsAnImage(t *testing.T) {
	if err := addonapi.ValidCanvas(addonapi.Canvas(imageName, ""), addonapi.LookOptions{Width: 1280, Height: 800, Full: true}, nil); err != nil {
		t.Fatal(err)
	}
	for _, sz := range []struct {
		m render.Size
		r image.Rectangle
	}{{render.Show5, image.Rect(0, 0, 960, 480)}, {render.Show8, image.Rect(0, 0, 1280, 800)}} {
		m := render.Frame(sz.m, render.Clock{Now: time.Date(2026, 12, 21, 12, 34, 56, 0, time.UTC), Temp: "72°"}, 0)
		dst := image.NewRGBA(sz.r)
		render.Panel(dst, m)
		for _, quals := range [][]int{jpegQuals, moveQuals} {
			b, err := (&App{}).encode(dst, quals)
			if err != nil || len(b) > addonapi.MaxImage {
				t.Fatalf("%v: %d bytes, %v", sz.m, len(b), err)
			}
			t.Logf("%v: %d bytes", sz.m, len(b))
		}
	}
}
