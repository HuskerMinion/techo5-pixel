package app

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/HuskerMinion/techo5-pixel/internal/core"
	"github.com/HuskerMinion/techo5-pixel/render"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The real renderer's picture fits one image.put and the page's canvas is one the device accepts.
func TestRealRendererFitsAnImage(t *testing.T) {
	if err := addonapi.ValidCanvas(addonapi.Canvas("matrix_0", ""), addonapi.LookOptions{Width: 1280, Height: 800, Full: true}, nil); err != nil {
		t.Fatal(err)
	}
	for _, sz := range []struct {
		m render.Size
		r image.Rectangle
	}{{render.Show5, image.Rect(0, 0, 960, 480)}, {render.Show8, image.Rect(0, 0, 1280, 800)}} {
		m := render.Frame(sz.m, render.Clock{Now: time.Date(2026, 12, 21, 12, 34, 56, 0, time.UTC), Temp: "72°"}, 0)
		dst := image.NewRGBA(sz.r)
		render.Panel(dst, m, render.Fill(sz.m, sz.r.Dx(), sz.r.Dy()), render.Square)
		b, err := (&App{}).encode(dst, jpegQuals)
		if err != nil || len(b) > addonapi.MaxImage {
			t.Fatalf("%v: %d bytes, %v", sz.m, len(b), err)
		}
		t.Logf("%v: %d bytes", sz.m, len(b))
	}
}

// Every other word for an icon leads to one the renderer has, and is not the name of an icon itself.
func TestOtherWordsLeadToIcons(t *testing.T) {
	has := func(n string) bool { return slices.Contains(render.Icons(), n) }
	for word, name := range core.IconWords() {
		if has(word) || !has(name) || core.IconIfKnown(word, has) != name {
			t.Errorf("%q for %q", word, name)
		}
	}
}
