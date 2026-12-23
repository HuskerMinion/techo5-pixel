// Command preview writes PNG previews of every screen at both sizes: go run ./render/cmd/preview -out DIR.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/HuskerMinion/techo5-pixel/render"
)

func main() {
	out := flag.String("out", "pixel-preview", "folder for the PNGs")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	now := time.Date(2026, 12, 21, 7, 42, 0, 0, time.UTC)
	orange := color.RGBA{0xff, 0x7a, 0, 255}
	green := color.RGBA{0x33, 0xdd, 0x66, 255}
	cyan := color.RGBA{0x5a, 0xd1, 0xff, 255}
	red := color.RGBA{0xff, 0x30, 0x40, 255}
	blue := color.RGBA{0x2f, 0x8c, 0xff, 255}
	song := render.Music{Source: "KXYZ 90.3 FM", Title: "Morning Song", Artist: "The Example Band", Progress: 0.35, Playing: true}
	screens := []struct {
		name string
		s    render.Screen
		t    time.Duration
	}{
		{"clock", render.Clock{Now: now, WeatherIcon: "sun", Temp: "34°F"}, 0},
		{"info", render.Info{Rows: []render.InfoRow{
			{Icon: "snow", Text: "28°", Color: color.RGBA{255, 255, 255, 255}},
			{Icon: "home", Text: "70°", Color: color.RGBA{0xff, 0x9a, 0x3c, 255}},
			{Icon: "drop", Text: "41%", Color: cyan},
			{Icon: "door", Text: "OK", Color: green},
			{Icon: "lock", Text: "LOCKED", Color: color.RGBA{0xd8, 0xd8, 0xd8, 255}},
		}}, 0},
		{"music", song, 2 * time.Second},
		{"message", render.Message{Text: "WASHER DONE", Icon: "washer", Color: orange, Flash: true}, 0},
		{"message-scroll", render.Message{Text: "DINNER IS READY IN THE KITCHEN", Effect: render.EffectRainbow}, time.Second},
		{"message-progress", render.Message{Text: "DRYER", Icon: "timer", Color: cyan, Progress: 0.65, HasProgress: true, Flash: true}, 0},
		{"message-blink", render.Message{Text: "ALERT", Icon: "warning", Color: red, Effect: render.EffectBlink}, 0},
		{"custom", render.Custom{Text: "72%", Icon: "charging", Color: green, Progress: 0.72, HasProgress: true}, 2 * time.Second},
		{"custom-gradient", render.Custom{Text: "SOLAR", Icon: "sun", Color: orange, Color2: blue, Effect: render.EffectGradient}, time.Second},
		{"message-large", render.Message{Text: "WASHER", Icon: "washer", Large: true, Color: orange, Flash: true}, 0},
		{"message-large-scroll", render.Message{Text: "RAIN IN TEN MINUTES", Icon: "rain", Large: true, Color: cyan}, 0},
		{"custom-large", render.Custom{Text: "72%", Icon: "charging", Large: true, Color: green, Progress: 0.72, HasProgress: true}, 2 * time.Second},
	}
	sizes := []struct {
		name string
		sz   render.Size
		w, h int
	}{{"show5", render.Show5, 960, 480}, {"show8", render.Show8, 1280, 800}}
	for _, sz := range sizes {
		for _, sc := range screens {
			write(filepath.Join(*out, sc.name+"-"+sz.name+".png"), sz.w, sz.h, render.Frame(sz.sz, sc.s, sc.t))
		}
		// Text half way round, and the clock in square LEDs.
		write(filepath.Join(*out, "music-moving-"+sz.name+".png"), sz.w, sz.h, render.Scrolled(sz.sz, song, 2*time.Second, 53))
		writeAs(filepath.Join(*out, "clock-square-"+sz.name+".png"), sz.w, sz.h, render.Frame(sz.sz, screens[0].s, 0), render.Square)
		// Preview corner indicators (1 top-left, 2 top-right, 3 bottom-right) over the clock.
		clk := render.Frame(sz.sz, render.Clock{Now: now, WeatherIcon: "rain", Temp: "52°F"}, time.Second)
		paintDot(clk, 0, 0, red)
		paintDot(clk, sz.sz.W-2, 0, green)
		paintDot(clk, sz.sz.W-2, sz.sz.H-2, cyan)
		write(filepath.Join(*out, "indicators-"+sz.name+".png"), sz.w, sz.h, clk)
	}
	// Icon sheet: every 8x8 icon in a 64 wide matrix, 8 per row.
	names := render.Icons()
	rows := (len(names) + 7) / 8
	m := image.NewRGBA(image.Rect(0, 0, 64, rows*8))
	for i, n := range names {
		one := render.Frame(render.Size{W: 14, H: 8}, render.Message{Icon: n}, 0)
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				m.Set(x+(i%8)*8, y+(i/8)*8, one.At(x+3, y))
			}
		}
	}
	write(filepath.Join(*out, "icons.png"), 960, rows*8*15, m)
	// The same at 16x16, 4 per row.
	rows = (len(names) + 3) / 4
	m = image.NewRGBA(image.Rect(0, 0, 64, rows*16))
	for i, n := range names {
		one := render.Frame(render.Show5, render.Info{Rows: []render.InfoRow{{Icon: n}}}, 0)
		for y := 0; y < 16; y++ {
			for x := 0; x < 16; x++ {
				m.Set(x+(i%4)*16, y+(i/4)*16, one.At(x+2, y+2))
			}
		}
	}
	write(filepath.Join(*out, "icons16.png"), 960, rows*16*15, m)
}

func paintDot(img *image.RGBA, x, y int, c color.RGBA) {
	for dy := 0; dy < 2; dy++ {
		for dx := 0; dx < 2; dx++ {
			img.SetRGBA(x+dx, y+dy, c)
		}
	}
}

func write(path string, w, h int, matrix *image.RGBA) { writeAs(path, w, h, matrix, render.Round) }

func writeAs(path string, w, h int, matrix *image.RGBA, shape render.Shape) {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	size := render.Size{W: matrix.Rect.Dx(), H: matrix.Rect.Dy()}
	render.Panel(dst, matrix, render.Fill(size, w, h), shape)
	f, err := os.Create(path)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer f.Close()
	if err := png.Encode(f, dst); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
