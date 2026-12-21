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
	screens := []struct {
		name string
		s    render.Screen
		t    time.Duration
	}{
		{"clock", render.Clock{Now: now, WeatherIcon: "sun", Temp: "34°F"}, 0},
		{"info", render.Info{Rows: []render.InfoRow{
			{Icon: "snow", Text: "28°", Color: color.RGBA{255, 255, 255, 255}},
			{Icon: "home", Text: "70°", Color: color.RGBA{0xff, 0x9a, 0x3c, 255}},
			{Icon: "drop", Text: "41%", Color: color.RGBA{0x5a, 0xd1, 0xff, 255}},
			{Icon: "door", Text: "OK", Color: color.RGBA{0x33, 0xdd, 0x66, 255}},
			{Icon: "lock", Text: "LOCKED", Color: color.RGBA{0xd8, 0xd8, 0xd8, 255}},
		}}, 0},
		{"music", render.Music{Source: "KEXP 90.3 FM", Title: "No Surprises", Artist: "Radiohead", Progress: 0.35, Playing: true}, 2 * time.Second},
		{"message", render.Message{Text: "WASHER DONE", Icon: "washer", Color: orange, Flash: true}, 0},
		{"message-scroll", render.Message{Text: "DINNER IS READY IN THE KITCHEN"}, time.Second},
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
	}
	// Icon sheet: every icon in a 64 wide matrix, 8 per row.
	names := render.Icons()
	m := image.NewRGBA(image.Rect(0, 0, 64, 32))
	for i, n := range names {
		one := render.Frame(render.Size{W: 14, H: 8}, render.Message{Icon: n}, 0)
		for y := 0; y < 8; y++ {
			for x := 0; x < 8; x++ {
				m.Set(x+(i%8)*8, y+(i/8)*8, one.At(x+3, y))
			}
		}
	}
	write(filepath.Join(*out, "icons.png"), 960, 480, m)
}

func write(path string, w, h int, matrix *image.RGBA) {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	render.Panel(dst, matrix)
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
