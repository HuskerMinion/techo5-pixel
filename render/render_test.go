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
		a, b := Frame(Show5, s, 0), Scrolled(Show5, s, 0, 7)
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

// Period says what the drawing does: text has a way to go exactly when it does not fit.
func TestPeriodAgreesWithTheDrawing(t *testing.T) {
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
				"large message":   Message{Text: text, Icon: "bell", Large: true},
				"large and bar":   Message{Text: text, Icon: "sun", Large: true, Flash: true, Progress: 0.5, HasProgress: true},
				"large custom":    Custom{Text: text, Icon: "charging", Large: true, Progress: 0.5, HasProgress: true},
				"large blink":     Custom{Text: text, Icon: "rain", Large: true, Effect: EffectBlink},
				"no such icon":    Message{Text: text, Icon: "nothing", Large: true},
				"blink custom":    Custom{Text: text, Effect: EffectBlink},
				"gradient custom": Custom{Text: text, Color: color.RGBA{255, 0, 0, 255}, Color2: color.RGBA{0, 0, 255, 255}, Effect: EffectGradient},
				"title":           Music{Source: "KXYZ 90.3 FM", Title: text},
				"artist + title":  Music{Source: "KXYZ", Title: text, Artist: text},
				"long source":     Music{Source: text + " " + text, Title: "A"},
				"info":            Info{Rows: []InfoRow{{Text: text}, {Icon: "sun", Text: text}}},
			} {
				first, period := Frame(size, s, 0), Period(size, s)
				if moves := !bytes.Equal(first.Pix, Scrolled(size, s, 0, 5).Pix); moves != (period > 0) {
					t.Errorf("%v %s of %d: period %d, the drawing moves %v", size, name, n, period, moves)
				}
				if period > 0 && !bytes.Equal(first.Pix, Scrolled(size, s, 0, period).Pix) {
					t.Errorf("%v %s of %d: not back at its start after %d", size, name, n, period)
				}
			}
		}
	}
}

func TestCustomScreen(t *testing.T) {
	c := color.RGBA{40, 220, 60, 255}
	short := Custom{Text: "OK", Icon: "check", Color: c, Progress: 0.5, HasProgress: true}
	if Period(Show5, short) != 0 {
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
	if Period(Show5, bl) != 0 {
		t.Error("blinking short text should not move")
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
		if !drawIcon(img, ic.name, 0, 0, false, 0) || lit(img) == 0 {
			t.Errorf("%q frame 0 does not draw", ic.name)
		}
	}
	wantAll := []string{
		"sun", "cloud", "partly-cloudy", "rain", "snow", "storm", "fog", "moon", "wind",
		"thermometer", "drop", "bell", "music-note", "home", "light-bulb", "door", "lock",
		"warning", "info", "heart", "check", "battery", "charging", "washer", "calendar",
		"mail", "phone", "timer", "car", "trash", "plant", "fire", "leak", "fan", "tv",
		"robot-vacuum", "package",
		"dishwasher", "dryer", "oven", "microwave", "fridge", "coffee", "shower", "toilet",
		"bed", "window", "blinds", "garage", "key", "camera", "doorbell", "person",
		"people", "baby", "dog", "cat", "bus", "bike", "plane", "train",
		"sunrise", "sunset", "umbrella", "tree", "gift", "cake", "clock", "alarm",
		"plug", "solar", "wifi", "medicine", "book", "shopping", "up", "down",
		"cross", "question",
		"air-conditioner", "radiator", "heat-pump", "robot-mower", "power-meter", "inverter",
		"server", "processor", "memory", "disk", "upload", "download", "no-internet", "laptop",
		"radio", "speaker", "headphones", "microphone", "game-controller",
		"dollar", "euro", "chart", "price-up", "price-down", "followers", "like",
		"youtube", "instagram", "twitch", "discord", "github", "docker",
		"bitcoin", "ethereum", "cardano",
	}
	if len(iconList) != len(wantAll) {
		t.Errorf("%d icons, want %d", len(iconList), len(wantAll))
	}
	for _, n := range wantAll {
		if !seen[n] {
			t.Errorf("missing icon %q", n)
		}
	}
	wantAnim := []string{"rain", "snow", "storm", "wind", "sun", "bell", "washer", "heart", "music-note", "charging", "warning",
		"dishwasher", "dryer", "coffee", "shower", "doorbell", "cake", "alarm",
		"air-conditioner", "radiator", "heat-pump", "robot-mower", "inverter", "server"}
	for _, n := range wantAnim {
		a := image.NewRGBA(image.Rect(0, 0, 8, 8))
		b := image.NewRGBA(image.Rect(0, 0, 8, 8))
		drawIcon(a, n, 0, 0, false, 0)
		drawIcon(b, n, 0, 0, false, time.Second)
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
		// Distinct frames and still within a second.
		a := image.NewRGBA(image.Rect(0, 0, 16, 16))
		mid := image.NewRGBA(image.Rect(0, 0, 16, 16))
		b := image.NewRGBA(image.Rect(0, 0, 16, 16))
		if !drawIcon(a, ic.name, 0, 0, true, 0) || lit(a) == 0 {
			t.Errorf("weather16 %q frame 0 does not draw", ic.name)
		}
		drawIcon(mid, ic.name, 0, 0, true, 800*time.Millisecond)
		drawIcon(b, ic.name, 0, 0, true, time.Second)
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
		Panel(dst, m, Fill(c.sz, c.w, c.h), Round)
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
		Panel(dst, m, Fill(Show8, 1280, 800), Round)
	}
}

// Round and square LEDs are each drawn their own way, whichever was drawn first at that pitch: square ones
// reach into the corners round ones leave dark.
func TestShapes(t *testing.T) {
	c := color.RGBA{255, 255, 255, 255}
	for _, p := range []int{12, 14, 15, 19, 20} {
		m := image.NewRGBA(image.Rect(0, 0, 3, 3))
		m.SetRGBA(1, 1, c)
		r, s := Cells(m, m.Rect, p, Round), Cells(m, m.Rect, p, Square)
		if bytes.Equal(r.Pix, s.Pix) {
			t.Fatalf("pitch %d: the same", p)
		}
		at := func(i *image.RGBA, x, y int) uint8 { return i.RGBAAt(i.Rect.Min.X+x, i.Rect.Min.Y+y).R }
		corner := p + p/10 + 1 // in the lit LED's cell, just inside the square's corner
		if at(r, corner, corner) > 200 || at(s, corner, corner) < 250 {
			t.Errorf("pitch %d: corner %d round, %d square", p, at(r, corner, corner), at(s, corner, corner))
		}
		for _, i := range []*image.RGBA{r, s} {
			if at(i, p+p/2, p+p/2) != 255 || at(i, p/2, p/2) > 0x20 || at(i, p/2, p/2) == 0 {
				t.Errorf("pitch %d: center %d, unlit %d", p, at(i, p+p/2, p+p/2), at(i, p/2, p/2))
			}
			if at(i, 0, 0) != 0 {
				t.Errorf("pitch %d: no dark between LEDs", p)
			}
		}
	}
}

// The tiles side by side, under the covers, are the picture the panel would show with the text there.
func TestTilesMakeThePanel(t *testing.T) {
	for name, s := range map[string]Screen{
		"music":   Music{Source: "KXYZ 90.3 FM", Title: "A long song title that scrolls", Progress: 0.4, Playing: true},
		"message": Message{Text: "DINNER IS READY IN THE KITCHEN", Icon: "bell", Color: color.RGBA{255, 0, 0, 255}},
		"large":   Message{Text: "DINNER IS READY IN THE KITCHEN", Icon: "sun", Large: true, Color: color.RGBA{255, 0, 0, 255}},
		"rainbow": Custom{Text: "DINNER IS READY IN THE KITCHEN", Effect: EffectRainbow, Progress: 0.5, HasProgress: true},
	} {
		for _, size := range []Size{Show5, Show8} {
			mq, ok := MarqueeOf(size, s)
			if !ok || mq.Period%TileW != 0 || mq.Tiles()*TileW != mq.Period {
				t.Fatalf("%s: %v period %d", name, ok, mq.Period)
			}
			l, r := mq.Covers()
			if on := image.Rect(0, 0, size.W, size.H); !l.In(on) || !r.In(on) || l.Dx() != TileW || r.Dx() != TileW {
				t.Fatalf("%s: covers %v %v", name, l, r)
			}
			for pos := 0; pos <= mq.Period; pos += 3 {
				want := Scrolled(size, s, 0, pos)
				for y := mq.Window.Min.Y; y < mq.Window.Max.Y; y++ {
					for x := mq.Window.Min.X; x < mq.Window.Max.X; x++ {
						along := (x - mq.Window.Min.X + pos) % mq.Period
						if got := mq.Strip.RGBAAt(along, y-mq.Window.Min.Y); got != want.RGBAAt(x, y) {
							t.Fatalf("%s %v at %d: %d,%d is %v, want %v", name, size, pos, x, y, got, want.RGBAAt(x, y))
						}
					}
				}
			}
			// Cut into tiles and put together, the strip is what it is drawn whole, glow and all.
			whole := Cells(mq.Strip, image.Rect(0, 0, mq.Period, mq.Window.Dy()), 15, Round)
			for k := 0; k < mq.Tiles(); k++ {
				tile := Cells(mq.Strip, mq.Tile(k), 15, Round)
				for y := 0; y < tile.Rect.Dy(); y++ {
					for x := 0; x < tile.Rect.Dx(); x++ {
						if tile.RGBAAt(tile.Rect.Min.X+x, tile.Rect.Min.Y+y) != whole.RGBAAt(whole.Rect.Min.X+k*TileW*15+x, whole.Rect.Min.Y+y) {
							t.Fatalf("%s: tile %d differs at %d,%d", name, k, x, y)
						}
					}
				}
			}
		}
	}
}
