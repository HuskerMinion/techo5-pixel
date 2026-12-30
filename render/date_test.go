package render

import (
	"image"
	"image/color"
	"strings"
	"testing"
	"time"
)

func TestDateText(t *testing.T) {
	for _, c := range []struct {
		lang string
		m    time.Month
		d    int
		want string
	}{
		{"", 12, 30, "WED DEC 30"},
		{"en", 3, 2, "MON MAR 2"},
		{"sv", 3, 2, "MON MAR 2"},
		{"de", 12, 30, "MI 30. DEZ"},
		{"de-AT", 3, 7, "SA 7. MÄRZ"},
		{"ca", 3, 5, "DJ 5 MARÇ"},
		{"ca-valencia", 3, 5, "DJ 5 MARÇ"},
		{"es", 9, 23, "MIÉ 23 SEPT"},
		{"fr", 8, 28, "VEN 28 AOÛT"},
		{"gl", 6, 24, "MÉR 24 XUÑ"},
		{"it", 10, 5, "LUN 5 OTT"},
		{"nl", 3, 1, "ZO 1 MRT"},
		{"pl", 10, 28, "ŚR 28 PAŹ"},
		{"pt", 2, 28, "SÁB 28 FEV"},
		{"ro", 9, 26, "SÂM 26 SEPT"},
		{"ru", 6, 5, "ПТ 5 ИЮН"},
		{"tr", 8, 26, "ÇAR 26 AĞU"},
		{"ja", 12, 30, "12/30"},
	} {
		if got := dateText(time.Date(2026, c.m, c.d, 9, 0, 0, 0, time.UTC), c.lang); got != c.want {
			t.Errorf("%q: %q, want %q", c.lang, got, c.want)
		}
	}
}

// Every letter of fontDate stands where font5 has it, so English looks as it always did.
func TestDateFont(t *testing.T) {
	for r := range glyphs5 {
		a, b := image.NewRGBA(image.Rect(0, 0, 8, 8)), image.NewRGBA(image.Rect(0, 0, 8, 8))
		font5.draw(a, string(r), 0, dateRise, 1, amber, a.Rect)
		fontDate.draw(b, string(r), 0, 0, 1, amber, b.Rect)
		if string(a.Pix) != string(b.Pix) {
			t.Errorf("%q differs", r)
		}
	}
	for r, g := range fontDate.g {
		if len(g.rows) != dateRise+6 {
			t.Errorf("%q has %d rows", r, len(g.rows))
		}
	}
	for r, d := range glyphsDate {
		for _, row := range strings.Split(d, "/") {
			if len(row) != fontDate.g[r].w {
				t.Errorf("%q has rows of different widths", r)
			}
		}
	}
}

// On every day of a year, in every language, the date has all its letters and stands clear of the time,
// the weather and the weekday bar.
func TestDateFitsEveryDay(t *testing.T) {
	langs := []string{"en", "ja", "ca-valencia"}
	for l, w := range dates {
		if len(w.days) != 7 || len(w.months) != 12 {
			t.Fatalf("%s: %d days, %d months", l, len(w.days), len(w.months))
		}
		langs = append(langs, l)
	}
	for _, lang := range langs {
		widest, at := 0, ""
		for day := time.Date(2028, 1, 1, 20, 48, 0, 0, time.UTC); day.Year() == 2028; day = day.AddDate(0, 0, 1) {
			s := dateText(day, lang)
			for _, r := range s {
				if _, ok := fontDate.g[r]; !ok {
					t.Fatalf("%s: no %q for %q", lang, r, s)
				}
			}
			if w := fontDate.width(s); w > widest {
				widest, at = w, s
			}
			for _, size := range []Size{Show5, Show8} {
				m := Frame(size, Clock{Now: day, Use24h: true, Lang: lang, WeatherIcon: "rain", Temp: "-88°"}, 0)
				date := image.NewRGBA(m.Rect)
				fontDate.draw(date, s, (size.W-fontDate.width(s))/2, (size.H-32)/2+17, 1, amber, date.Rect)
				if lit(date) != allLit(s) {
					t.Fatalf("%s %v: %q is cut off", lang, size, s)
				}
				if near := touching(m, date); near != "" {
					t.Fatalf("%s %v: %q %s", lang, size, s, near)
				}
			}
		}
		t.Logf("%s: widest %q, %d LEDs", lang, at, widest)
	}
}

// allLit is how many LEDs the date s has with all the room it wants.
func allLit(s string) int {
	img := image.NewRGBA(image.Rect(0, 0, 200, fontDate.h))
	fontDate.draw(img, s, 0, 0, 1, amber, img.Rect)
	return lit(img)
}

// touching says what is wrong when an LED of date is not in m, or something else in m is right beside one.
func touching(m, date *image.RGBA) string {
	off := color.RGBA{}
	for y := 0; y < m.Rect.Dy(); y++ {
		for x := 0; x < m.Rect.Dx(); x++ {
			if date.RGBAAt(x, y) == off {
				continue
			}
			if m.RGBAAt(x, y) != amber {
				return "is drawn over"
			}
			for _, d := range []image.Point{{-1, -1}, {0, -1}, {1, -1}, {-1, 0}, {1, 0}, {-1, 1}, {0, 1}, {1, 1}} {
				if m.RGBAAt(x+d.X, y+d.Y) != off && date.RGBAAt(x+d.X, y+d.Y) == off {
					return "touches something"
				}
			}
		}
	}
	return ""
}
