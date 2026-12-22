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
		"clock":  Clock{Now: testNow, WeatherIcon: "sun", Temp: "34°F"},
		"info":   Info{Rows: []InfoRow{{Icon: "snow", Text: "28°F", Color: c}, {Text: "a very long text that cannot fit"}, {}, {}, {}, {}}},
		"music":  Music{Source: "KEXP", Title: "A long song title that scrolls", Artist: "Artist", Progress: 0.5, Playing: true},
		"msg":    Message{Text: "DINNER IS READY FOR EVERYONE", Icon: "bell", Color: c, Flash: true},
		"custom": Custom{Text: "LIVING ROOM TEMPERATURE 72°F", Icon: "home", Color: c, Progress: 0.5, HasProgress: true},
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
	for _, name := range []string{"music", "msg", "custom"} {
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

// Scrolls says what the drawing does within one second: animated icons and blink change only on the
// second, so only scrolling text moves inside a second.
func TestScrollsAgreesWithTheDrawing(t *testing.T) {
	for _, size := range []Size{Show5, Show8} {
		for n := 1; n <= 24; n++ {
			text := strings.Repeat("A", n)
			for name, s := range map[string]Screen{
				"message":         Message{Text: text},
				"icon message":    Message{Text: text, Icon: "bell"},
				"blink message":   Message{Text: text, Effect: EffectBlink},
				"rainbow message": Message{Text: text, Effect: EffectRainbow},
				"custom":          Custom{Text: text},
				"icon custom":     Custom{Text: text, Icon: "charging"},
				"blink custom":    Custom{Text: text, Effect: EffectBlink},
				"gradient custom": Custom{Text: text, Color: color.RGBA{255, 0, 0, 255}, Color2: color.RGBA{0, 0, 255, 255}, Effect: EffectGradient},
				"title":           Music{Source: "KXYZ 90.3 FM", Title: text},
				"artist + title":  Music{Source: "KXYZ", Title: text, Artist: text},
				"long source":     Music{Source: text + " " + text, Title: "A"},
				"info":            Info{Rows: []InfoRow{{Text: text}, {Icon: "sun", Text: text}}},
			} {
				first, moves := Frame(size, s, 0), false
				for ms := 200; ms < 1000; ms += 200 {
					moves = moves || !bytes.Equal(first.Pix, Frame(size, s, time.Duration(ms)*time.Millisecond).Pix)
				}
				if got := Scrolls(size, s); got != moves {
					t.Errorf("%v %s of %d: Scrolls %v, the drawing moves %v", size, name, n, got, moves)
				}
			}
		}
	}
}

func TestCustomScreen(t *testing.T) {
	c := color.RGBA{40, 220, 60, 255}
	short := Custom{Text: "OK", Icon: "check", Color: c, Progress: 0.5, HasProgress: true}
	if Scrolls(Show5, short) {
		t.Error("short custom screen should not scroll")
	}
	f := Frame(Show5, short, 0)
	if got := f.RGBAAt(2, 29); got != c {
		t.Errorf("progress start = %v, want %v", got, c)
	}
	if got := f.RGBAAt(61, 29); got != track {
		t.Errorf("progress end = %v, want %v", got, track)
	}
	// Without HasProgress, row H-3 stays empty for short text.
	noBar := Frame(Show5, Custom{Text: "OK", Color: c}, 0)
	if noBar.RGBAAt(2, 29) != (color.RGBA{}) {
		t.Error("unexpected bar drawn without HasProgress")
	}
}

func TestEffects(t *testing.T) {
	// Zero color with EffectNone must draw white, not rainbow.
	plain := Frame(Show5, Message{Text: "AB"}, 0)
	for y := 0; y < Show5.H; y++ {
		for x := 0; x < Show5.W; x++ {
			p := plain.RGBAAt(x, y)
			if p.A != 0 && p != white {
				t.Fatalf("zero color without effect drew %v at %d,%d, want white", p, x, y)
			}
		}
	}
	// Rainbow uses multiple colors from the rainbow list.
	rb := Frame(Show5, Message{Text: "A°B", Effect: EffectRainbow}, 0)
	seen := map[color.RGBA]bool{}
	for y := 0; y < Show5.H; y++ {
		for x := 0; x < Show5.W; x++ {
			if p := rb.RGBAAt(x, y); p.A != 0 {
				seen[p] = true
			}
		}
	}
	if len(seen) < 3 {
		t.Errorf("rainbow drew only %d colors: %v", len(seen), seen)
	}
	// Gradient starts at Color and ends at Color2.
	c1 := color.RGBA{255, 0, 0, 255}
	c2 := color.RGBA{0, 0, 255, 255}
	grad := Frame(Show5, Message{Text: "A°B", Color: c1, Color2: c2, Effect: EffectGradient}, 0)
	hasC1, hasC2 := false, false
	for y := 0; y < Show5.H; y++ {
		for x := 0; x < Show5.W; x++ {
			p := grad.RGBAAt(x, y)
			if p == c1 {
				hasC1 = true
			}
			if p == c2 {
				hasC2 = true
			}
		}
	}
	if !hasC1 || !hasC2 {
		t.Errorf("gradient missing endpoints: c1=%v c2=%v", hasC1, hasC2)
	}
	// Blink is on during even seconds and off during odd seconds.
	bl := Message{Text: "HI", Color: c1, Effect: EffectBlink}
	if Scrolls(Show5, bl) {
		t.Error("blinking short text should not report Scrolls")
	}
	if lit(Frame(Show5, bl, 0)) == 0 || lit(Frame(Show5, bl, 800*time.Millisecond)) == 0 {
		t.Error("blink should be visible during second 0")
	}
	if lit(Frame(Show5, bl, time.Second)) != 0 || lit(Frame(Show5, bl, 1800*time.Millisecond)) != 0 {
		t.Error("blink should be off during second 1")
	}
	if lit(Frame(Show5, bl, 2*time.Second)) == 0 {
		t.Error("blink should return during second 2")
	}
}

func TestMessageProgressAndFlashBorder(t *testing.T) {
	c := color.RGBA{255, 130, 0, 255}
	m := Message{Text: "DRYER", Color: c, Progress: 1.0, HasProgress: true, Flash: true}
	f := Frame(Show5, m, 0)
	// Border on bottom row (y=31) and side edges (x=0, x=63).
	if f.RGBAAt(0, 31) != c || f.RGBAAt(63, 31) != c {
		t.Fatal("flash border missing")
	}
	// Progress bar sits at y=29, x=2..61.
	if f.RGBAAt(2, 29) != c || f.RGBAAt(61, 29) != c {
		t.Fatal("progress bar missing")
	}
	// Gap between progress bar and flash border stays dark.
	if f.RGBAAt(1, 29) != (color.RGBA{}) || f.RGBAAt(62, 29) != (color.RGBA{}) || f.RGBAAt(10, 30) != (color.RGBA{}) {
		t.Error("progress bar collides with flash border")
	}
}

func TestHoldScrollRestInRender(t *testing.T) {
	m := Message{Text: "A LONG HELD MESSAGE THAT SCROLLS ACROSS", Color: white, Hold: true}
	pass := ScrollPass(Show5, m)
	if pass <= 0 || pass >= time.Minute {
		t.Fatalf("unexpected pass duration: %v", pass)
	}
	start := Frame(Show5, m, 0)
	// Moves during first 60s.
	if bytes.Equal(start.Pix, Frame(Show5, m, 500*time.Millisecond).Pix) {
		t.Error("held message did not scroll in first minute")
	}
	// Rests at start from 60s to 120s.
	if !bytes.Equal(start.Pix, Frame(Show5, m, 60*time.Second).Pix) || !bytes.Equal(start.Pix, Frame(Show5, m, 119*time.Second).Pix) {
		t.Error("held message did not rest during second minute")
	}
	// Scrolls one pass at 120s, then rests again.
	if bytes.Equal(start.Pix, Frame(Show5, m, 120*time.Second+500*time.Millisecond).Pix) {
		t.Error("held message did not scroll at start of third minute")
	}
	if !bytes.Equal(start.Pix, Frame(Show5, m, 120*time.Second+pass).Pix) {
		t.Error("held message did not rest after one pass")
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
	for _, ic := range iconList {
		if seen[ic.name] {
			t.Errorf("duplicate %q", ic.name)
		}
		seen[ic.name] = true
		if len(ic.frames) < 1 || len(ic.frames) > 4 {
			t.Errorf("%q has %d frames, want 1..4", ic.name, len(ic.frames))
		}
		for fi, fr := range ic.frames {
			for ry, row := range fr {
				if len(row) != 8 {
					t.Errorf("%q frame %d row %d len %d, want 8", ic.name, fi, ry, len(row))
				}
				for rx := 0; rx < len(row); rx++ {
					ch := row[rx]
					if ch == '.' {
						continue
					}
					if _, ok := iconPalette[ch]; !ok {
						t.Errorf("%q frame %d (%d,%d): unknown palette letter %q", ic.name, fi, rx, ry, ch)
					}
				}
			}
		}
		img := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if !drawIcon(img, ic.name, 0, 0, 1, 0) || lit(img) == 0 {
			t.Errorf("%q frame 0 does not draw", ic.name)
		}
	}
	wantAll := []string{
		"sun", "cloud", "partly-cloudy", "rain", "snow", "storm", "fog", "moon", "wind",
		"thermometer", "drop", "bell", "music-note", "home", "light-bulb", "door", "lock",
		"warning", "info", "heart", "check", "battery", "charging", "washer", "calendar",
		"mail", "phone", "timer", "car", "trash", "plant", "fire", "leak", "fan", "tv",
		"robot-vacuum", "package",
	}
	for _, n := range wantAll {
		if !seen[n] {
			t.Errorf("missing icon %q", n)
		}
	}
	wantAnim := []string{"rain", "snow", "storm", "wind", "sun", "bell", "washer", "heart", "music-note", "charging", "warning"}
	for _, n := range wantAnim {
		a := image.NewRGBA(image.Rect(0, 0, 8, 8))
		b := image.NewRGBA(image.Rect(0, 0, 8, 8))
		drawIcon(a, n, 0, 0, 1, 0)
		drawIcon(b, n, 0, 0, 1, time.Second)
		if bytes.Equal(a.Pix, b.Pix) {
			t.Errorf("animated icon %q did not change from 0s to 1s", n)
		}
	}
}

func TestWeather16Icons(t *testing.T) {
	want := []string{"sun", "partly-cloudy", "cloud", "rain", "snow", "storm", "fog", "moon", "wind"}
	seen := map[string]bool{}
	for _, ic := range weather16List {
		if seen[ic.name] {
			t.Errorf("duplicate weather16 %q", ic.name)
		}
		seen[ic.name] = true
		if len(ic.frames) < 2 || len(ic.frames) > 4 {
			t.Errorf("weather16 %q has %d frames, want 2..4", ic.name, len(ic.frames))
		}
		for fi, fr := range ic.frames {
			for ry, row := range fr {
				if len(row) != 16 {
					t.Errorf("weather16 %q frame %d row %d len %d, want 16", ic.name, fi, ry, len(row))
				}
				for rx := 0; rx < len(row); rx++ {
					ch := row[rx]
					if ch == '.' {
						continue
					}
					if _, ok := iconPalette[ch]; !ok {
						t.Errorf("weather16 %q frame %d (%d,%d): unknown palette letter %q", ic.name, fi, rx, ry, ch)
					}
				}
			}
		}
		// Distinct frames and still within a second.
		a := image.NewRGBA(image.Rect(0, 0, 16, 16))
		mid := image.NewRGBA(image.Rect(0, 0, 16, 16))
		b := image.NewRGBA(image.Rect(0, 0, 16, 16))
		if !drawWeather16(a, ic.name, 0, 0, 0) || lit(a) == 0 {
			t.Errorf("weather16 %q frame 0 does not draw", ic.name)
		}
		drawWeather16(mid, ic.name, 0, 0, 800*time.Millisecond)
		drawWeather16(b, ic.name, 0, 0, time.Second)
		if !bytes.Equal(a.Pix, mid.Pix) {
			t.Errorf("weather16 %q changed before 1s", ic.name)
		}
		if bytes.Equal(a.Pix, b.Pix) {
			t.Errorf("weather16 %q did not animate at 1s", ic.name)
		}
	}
	for _, n := range want {
		if !seen[n] {
			t.Errorf("missing weather16 %q", n)
		}
	}
	// Info row 0 uses 16x16 weather art and animates only each second.
	in := Info{Rows: []InfoRow{{Icon: "rain", Text: "55°"}}}
	f0 := Frame(Show5, in, 0)
	f800 := Frame(Show5, in, 800*time.Millisecond)
	f1s := Frame(Show5, in, time.Second)
	if !bytes.Equal(f0.Pix, f800.Pix) || bytes.Equal(f0.Pix, f1s.Pix) {
		t.Error("info weather16 animation did not step on whole seconds")
	}
	// Clock small icon also steps only on whole seconds.
	clk := Clock{Now: testNow, WeatherIcon: "rain", Temp: "55°"}
	c0 := Frame(Show5, clk, 0)
	c800 := Frame(Show5, clk, 800*time.Millisecond)
	c1s := Frame(Show5, clk, time.Second)
	if !bytes.Equal(c0.Pix, c800.Pix) || bytes.Equal(c0.Pix, c1s.Pix) {
		t.Error("clock weather icon animation did not step on whole seconds")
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

func TestHoldScroll(t *testing.T) {
	pass := 10 * time.Second
	cases := []struct {
		elapsed time.Duration
		pass    time.Duration
		scrollT time.Duration
		moving  bool
		until   time.Duration
	}{
		{5 * time.Second, 0, 0, false, 0},
		{0, pass, 0, true, 60 * time.Second},
		{45 * time.Second, pass, 45 * time.Second, true, 15 * time.Second},
		{60 * time.Second, pass, 0, false, 60 * time.Second},
		{90 * time.Second, pass, 0, false, 30 * time.Second},
		{120 * time.Second, pass, 0, true, 10 * time.Second},
		{125 * time.Second, pass, 5 * time.Second, true, 5 * time.Second},
		{130 * time.Second, pass, 0, false, 60 * time.Second},
		{192 * time.Second, pass, 2 * time.Second, true, 8 * time.Second},
		{125 * time.Second, 90 * time.Second, 0, false, 205 * time.Second},
		{335 * time.Second, 90 * time.Second, 5 * time.Second, true, 85 * time.Second},
	}
	for _, c := range cases {
		st, mv, un := HoldScroll(c.elapsed, c.pass)
		if st != c.scrollT || mv != c.moving || un != c.until {
			t.Errorf("HoldScroll(%v, %v) = (%v, %v, %v), want (%v, %v, %v)", c.elapsed, c.pass, st, mv, un, c.scrollT, c.moving, c.until)
		}
	}
}
