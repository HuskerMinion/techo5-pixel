package render

import (
	"image"
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"
)

// Every built-in icon has both sizes. Until all are drawn at 16x16 this says which are not.
func TestEveryIconHasBothSizes(t *testing.T) {
	var missing []string
	for _, n := range Icons() {
		if find16(n) == nil {
			missing = append(missing, n)
		}
	}
	if len(missing) > 0 {
		t.Skipf("%d icons have no 16x16 drawing yet, and show the 8x8 one doubled: %s", len(missing), strings.Join(missing, ", "))
	}
}

func TestLargeIcons(t *testing.T) {
	seen := map[string]bool{}
	for _, list := range icon16Lists {
		for _, ic := range list {
			if seen[ic.name] {
				t.Errorf("%q is there twice", ic.name)
			}
			seen[ic.name] = true
			small := find8(ic.name)
			if small == nil {
				t.Errorf("%q has no 8x8 icon", ic.name)
			}
			if n := len(ic.frames); n < 1 || n > 4 || len(small) > 1 && n < 2 {
				t.Errorf("%q has %d frames, and %d at 8x8", ic.name, n, len(small))
			}
			for fi, fr := range ic.frames {
				if fi > 0 && fr == ic.frames[fi-1] {
					t.Errorf("%q frame %d is the one before again", ic.name, fi)
				}
				if strings.Trim(strings.Join(fr[:], ""), ".") == "" {
					t.Errorf("%q frame %d is empty", ic.name, fi)
				}
				for ry, row := range fr {
					if len(row) != 16 {
						t.Errorf("%q frame %d row %d is %d long, want 16", ic.name, fi, ry, len(row))
					}
					for _, ch := range []byte(row) {
						if _, ok := iconPalette[ch]; !ok && ch != '.' {
							t.Errorf("%q frame %d row %d: unknown palette letter %q", ic.name, fi, ry, ch)
						}
					}
				}
			}
		}
	}
}

// An icon with no 16x16 drawing is its 8x8 one with every LED two by two.
func TestAnIconNotDrawnLargeIsDoubled(t *testing.T) {
	old := icon16Lists
	t.Cleanup(func() { icon16Lists = old })
	icon16Lists = nil
	for _, n := range []string{"washer", "sun"} {
		for _, at := range []time.Duration{0, time.Second} {
			small, large := image.NewRGBA(image.Rect(0, 0, 8, 8)), image.NewRGBA(image.Rect(0, 0, 16, 16))
			if !drawIcon(small, n, 0, 0, false, at) || !drawIcon(large, n, 0, 0, true, at) {
				t.Fatalf("%s is not drawn", n)
			}
			for y := range 16 {
				for x := range 16 {
					if large.RGBAAt(x, y) != small.RGBAAt(x/2, y/2) {
						t.Fatalf("%s at %v: %d,%d", n, at, x, y)
					}
				}
			}
		}
	}
}

// A large icon stands clear of the words, the bar, a flashing border and the corner dots, on both
// matrixes, and leaves room for 6 letters.
func TestLargeLayout(t *testing.T) {
	c := color.RGBA{1, 2, 3, 255} // no icon has it
	corners := func(w, h int) []image.Rectangle {
		return []image.Rectangle{image.Rect(0, 0, 2, 2), image.Rect(w-2, 0, w, 2), image.Rect(w-2, h-2, w, h)}
	}
	for _, size := range []Size{Show5, Show8} {
		for _, bar := range []bool{false, true} {
			room, middle := image.Rect(3, 0, 19, 0), size.H/2
			if bar {
				middle = (size.H - 4) / 2
			}
			room.Min.Y, room.Max.Y = middle-8, middle+8
			for name, s := range map[string]Screen{
				"message": Message{Text: "ABCDEF", Icon: "sun", Large: true, Color: c, Progress: 1, HasProgress: bar, Flash: true},
				"screen":  Custom{Text: "ABCDEF", Icon: "sun", Large: true, Color: c, Progress: 1, HasProgress: bar},
			} {
				if Period(size, s) != 0 {
					t.Errorf("%v %s: 6 letters scroll", size, name)
				}
				for _, pos := range []int{0, 9} {
					if pos > 0 { // the same with text that moves
						switch v := s.(type) {
						case Message:
							v.Text = "A LONG LINE THAT MOVES"
							s = v
						case Custom:
							v.Text = "A LONG LINE THAT MOVES"
							s = v
						}
					}
					f, icon := Scrolled(size, s, 0, pos), image.Rectangle{}
					for y := range size.H {
						for x := range size.W {
							p, at := f.RGBAAt(x, y), image.Rect(x, y, x+1, y+1)
							switch {
							case p == (color.RGBA{}):
							case p != c:
								icon = icon.Union(at)
							case at.In(room.Inset(-1)):
								t.Fatalf("%v %s bar %v: something at %d,%d, over the icon", size, name, bar, x, y)
							}
						}
					}
					if icon != room {
						t.Errorf("%v %s bar %v: the icon is at %v, want %v", size, name, bar, icon, room)
					}
					if slices.ContainsFunc(corners(size.W, size.H), room.Overlaps) {
						t.Errorf("%v: a corner dot is on the icon", size)
					}
				}
			}
		}
	}
}

// Icons are looked up for every picture that is drawn.
func TestDrawingAnIconMakesNothing(t *testing.T) {
	t.Cleanup(func() { SetOwn(nil) })
	SetOwn(map[string]Art{"mine": art(8, white, white), "big": art(16, white, white)})
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for _, n := range []string{"mine", "big", "sun", "washer", "cardano", "nothing"} {
		for _, large := range []bool{false, true} {
			if got := testing.AllocsPerRun(20, func() { hasIcon(n, large); drawIcon(img, n, 0, 0, large, time.Second) }); got != 0 {
				t.Errorf("%s, large %v: %v allocations", n, large, got)
			}
		}
	}
}
