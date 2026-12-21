package render

import (
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"
	"time"
)

var testNow = time.Date(2026, 12, 21, 7, 42, 0, 0, time.UTC)

func testScreens() map[string]Screen {
	c := color.RGBA{255, 128, 0, 255}
	return map[string]Screen{
		"clock": Clock{Now: testNow, WeatherIcon: "sun", Temp: "34°F"},
		"info":  Info{Rows: []InfoRow{{Icon: "snow", Text: "28°F", Color: c}, {Text: "a very long text that cannot fit"}, {}, {}, {}, {}}},
		"music": Music{Source: "KEXP", Title: "A long song title that scrolls", Artist: "Artist", Progress: 0.5, Playing: true},
		"msg":   Message{Text: "DINNER IS READY FOR EVERYONE", Icon: "bell", Color: c, Flash: true},
	}
}

func lit(img *image.RGBA) int {
	n := 0
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i]|img.Pix[i+1]|img.Pix[i+2] != 0 {
			n++
		}
	}
	return n
}

func TestFrameSizes(t *testing.T) {
	for _, sz := range []Size{Show5, Show8} {
		for name, s := range testScreens() {
			f := Frame(sz, s, time.Second)
			if f.Rect.Dx() != sz.W || f.Rect.Dy() != sz.H {
				t.Errorf("%s %v: got %v", name, sz, f.Rect)
			}
			if lit(f) == 0 {
				t.Errorf("%s %v: nothing drawn", name, sz)
			}
		}
	}
}

func TestScrollMoves(t *testing.T) {
	for _, name := range []string{"music", "msg"} {
		s := testScreens()[name]
		a, b := Frame(Show5, s, 0), Frame(Show5, s, 700*time.Millisecond)
		if string(a.Pix) == string(b.Pix) {
			t.Errorf("%s does not scroll", name)
		}
	}
	// Text that fits does not move.
	m := Message{Text: "HI", Color: color.RGBA{255, 0, 0, 255}}
	if string(Frame(Show5, m, 0).Pix) != string(Frame(Show5, m, time.Second).Pix) {
		t.Error("short message moved")
	}
}

func TestFlashToggles(t *testing.T) {
	m := Message{Text: "HI", Color: color.RGBA{255, 0, 0, 255}, Flash: true}
	on, off := Frame(Show5, m, 0), Frame(Show5, m, 500*time.Millisecond)
	if on.RGBAAt(0, 0).R == 0 || off.RGBAAt(0, 0).R != 0 {
		t.Errorf("flash: on %v off %v", on.RGBAAt(0, 0), off.RGBAAt(0, 0))
	}
	if Frame(Show5, m, 900*time.Millisecond).RGBAAt(0, 0).R == 0 {
		t.Error("flash is not 2 Hz")
	}
}

func TestColonBlinks(t *testing.T) {
	a := Frame(Show5, Clock{Now: testNow}, 0)
	b := Frame(Show5, Clock{Now: testNow.Add(time.Second)}, 0)
	if string(a.Pix) == string(b.Pix) {
		t.Error("colon does not blink")
	}
}

func TestTextWidthMatchesDrawn(t *testing.T) {
	for _, s := range []string{"A", "12:45", "HELLO WORLD", "a.b", "é"} {
		img := image.NewRGBA(image.Rect(0, 0, 200, 8))
		font7.draw(img, s, 0, 0, 1, color.RGBA{255, 255, 255, 255}, img.Bounds())
		maxX := -1
		for y := 0; y < 8; y++ {
			for x := 0; x < 200; x++ {
				if img.RGBAAt(x, y).A != 0 && x > maxX {
					maxX = x
				}
			}
		}
		if got := font7.width(s); got != maxX+1 {
			t.Errorf("%q: width %d, drawn %d", s, got, maxX+1)
		}
	}
	if font7.width("") != 0 {
		t.Error("empty text has width")
	}
}

// Scrolls says what the drawing does: a picture that moves is one that needs the faster frames.
func TestScrollsAgreesWithTheDrawing(t *testing.T) {
	for _, size := range []Size{Show5, Show8} {
		for n := 1; n <= 24; n++ {
			text := strings.Repeat("A", n)
			for name, s := range map[string]Screen{
				"message":        Message{Text: text},
				"icon message":   Message{Text: text, Icon: "bell"},
				"title":          Music{Source: "KXYZ 90.3 FM", Title: text},
				"artist + title": Music{Source: "KXYZ", Title: text, Artist: text},
				"long source":    Music{Source: text + " " + text, Title: "A"},
				"info":           Info{Rows: []InfoRow{{Text: text}, {Icon: "sun", Text: text}}},
			} {
				first, moves := Frame(size, s, 0), false
				for ms := 200; ms <= 2000; ms += 200 {
					moves = moves || !bytes.Equal(first.Pix, Frame(size, s, time.Duration(ms)*time.Millisecond).Pix)
				}
				if got := Scrolls(size, s); got != moves {
					t.Errorf("%v %s of %d: Scrolls %v, the drawing moves %v", size, name, n, got, moves)
				}
			}
		}
	}
}

func TestInfoCutsCleanly(t *testing.T) {
	if got := font7.fit("HELLO WORLD", 20); font7.width(got) > 20 || got != "HEL" {
		t.Errorf("fit = %q", got)
	}
	rows := make([]InfoRow, 9)
	for i := range rows {
		rows[i] = InfoRow{Icon: "sun", Text: "X"}
	}
	f := Frame(Show5, Info{Rows: rows}, 0)
	if f.Rect.Dy() != 32 {
		t.Fatal("size")
	}
}

func TestFontsCoverASCII(t *testing.T) {
	for _, f := range []*font{font7, font5} {
		for r := rune(32); r <= 126; r++ {
			l := r
			if l >= 'a' && l <= 'z' {
				l -= 32
			}
			if _, ok := f.g[l]; !ok {
				t.Errorf("height %d: missing %q", f.h, r)
			}
		}
		if _, ok := f.g['°']; !ok {
			t.Errorf("height %d: missing degree", f.h)
		}
		for r, g := range f.g {
			if len(g.rows) != f.h {
				t.Errorf("height %d: %q has %d rows", f.h, r, len(g.rows))
			}
		}
	}
}

func TestIcons(t *testing.T) {
	seen := map[string]bool{}
	for _, n := range Icons() {
		if seen[n] {
			t.Errorf("duplicate %q", n)
		}
		seen[n] = true
		img := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if !drawIcon(img, n, 0, 0, 1) || lit(img) == 0 {
			t.Errorf("%q does not draw", n)
		}
	}
	for _, n := range []string{"sun", "cloud", "partly-cloudy", "rain", "snow", "storm", "fog", "moon", "wind", "thermometer", "drop", "bell", "music-note", "home", "light-bulb", "door", "lock", "warning", "info", "heart", "check", "battery"} {
		if !seen[n] {
			t.Errorf("missing icon %q", n)
		}
	}
}

func TestPanel(t *testing.T) {
	for _, c := range []struct {
		sz   Size
		w, h int
		p    int
	}{{Show5, 960, 480, 15}, {Show8, 1280, 800, 20}, {Show5, 1000, 500, 15}} {
		m := image.NewRGBA(image.Rect(0, 0, c.sz.W, c.sz.H))
		want := color.RGBA{10, 200, 90, 255}
		m.SetRGBA(3, 2, want)
		dst := image.NewRGBA(image.Rect(0, 0, c.w, c.h))
		Panel(dst, m)
		if dst.Rect.Dx() != c.w {
			t.Fatal("size")
		}
		ox, oy := (c.w-c.sz.W*c.p)/2, (c.h-c.sz.H*c.p)/2
		if got := dst.RGBAAt(ox+3*c.p+c.p/2, oy+2*c.p+c.p/2); got != want {
			t.Errorf("%v: lit center %v, want %v", c.sz, got, want)
		}
		if got := dst.RGBAAt(ox+10*c.p+c.p/2, oy+10*c.p+c.p/2); got.R > 0x20 || got.A != 255 {
			t.Errorf("unlit center %v", got)
		}
		if got := dst.RGBAAt(0, 0); got != (color.RGBA{0, 0, 0, 255}) && ox > 0 {
			t.Errorf("margin %v", got)
		}
	}
}

func BenchmarkPanel1280x800(b *testing.B) {
	m := Frame(Show8, Info{Rows: []InfoRow{{Icon: "sun", Text: "72°F"}, {Icon: "home", Text: "ABCDEFG"}, {Icon: "drop", Text: "41%"}}}, 0)
	dst := image.NewRGBA(image.Rect(0, 0, 1280, 800))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		Panel(dst, m)
	}
}
