package render

import (
	"image"
	"image/color"
)

// iconPalette maps the letters used in the icon bitmaps to colors; "." is off.
var iconPalette = map[byte]color.RGBA{
	'y': {0xff, 0xc4, 0x00, 255}, 'o': {0xff, 0x7a, 0x00, 255}, 'w': {0xe8, 0xf0, 0xff, 255},
	'g': {0x8a, 0x96, 0xa8, 255}, 'b': {0x2f, 0x8c, 0xff, 255}, 'c': {0x5a, 0xd1, 0xff, 255},
	'r': {0xff, 0x30, 0x40, 255}, 'G': {0x33, 0xdd, 0x66, 255}, 'p': {0xc0, 0x50, 0xff, 255},
	'k': {0x3a, 0x3f, 0x48, 255}, 's': {0xd8, 0xd8, 0xd8, 255},
}

type namedIcon struct {
	name string
	rows [8]string
}

var iconList = []namedIcon{
	{"sun", [8]string{"...y....", "y..y..y.", ".yyyyy..", "yyyyyyyy", ".yyyyy..", "y..y..y.", "...y....", "........"}},
	{"cloud", [8]string{"........", "..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "........", "........"}},
	{"partly-cloudy", [8]string{"y..y.gg.", ".yy.gwwg", "yyyygwwg", ".yggwwwg", "y.gwwwwg", "..gggggg", "........", "........"}},
	{"rain", [8]string{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "..c..c..", ".c..c..c", "........"}},
	{"snow", [8]string{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "..w..w..", ".w..w..w", "..w..w.."}},
	{"storm", [8]string{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "...yy...", "..yy....", "...y...."}},
	{"fog", [8]string{"........", ".gggggg.", "........", "gggggggg", "........", ".gggggg.", "........", "gggggggg"}},
	{"moon", [8]string{"..yyy...", ".yy.....", "yy......", "yy......", "yy......", ".yy...yy", "..yyyyy.", "........"}},
	{"wind", [8]string{"........", "..ccccc.", "......c.", "cccccc.c", "........", ".ccccc..", ".....c..", ".ccccc.."}},
	{"thermometer", [8]string{"..www...", ".w...w..", ".w.r.w..", ".w.r.w..", ".w.r.w..", "wrrrrrw.", "wrrrrrw.", ".wwwww.."}},
	{"drop", [8]string{"...c....", "...c....", "..ccc...", "..ccc...", ".ccccc..", ".ccwcc..", "..ccc...", "........"}},
	{"bell", [8]string{"...yy...", "..yyyy..", ".yyyyyy.", ".yyyyyy.", ".yyyyyy.", "yyyyyyyy", "........", "...yy..."}},
	{"music-note", [8]string{"....pppp", "....p..p", "....p..p", "....p..p", "..ppp.pp", ".pppp.pp", "..pp....", "........"}},
	{"home", [8]string{"...oo...", "..oooo..", ".oooooo.", "oooooooo", ".wwwwww.", ".ww..ww.", ".ww..ww.", ".wwwwww."}},
	{"light-bulb", [8]string{"..yyyy..", ".yyyyyy.", ".yyyyyy.", ".yyyyyy.", "..yyyy..", "..gggg..", "..gggg..", "...gg..."}},
	{"door", [8]string{".kkkkkk.", ".kooook.", ".kooook.", ".kooook.", ".koooyk.", ".kooook.", ".kooook.", ".kkkkkk."}},
	{"lock", [8]string{"..gggg..", ".g....g.", ".g....g.", "yyyyyyyy", "yyykkyyy", "yyykkyyy", "yyyyyyyy", "yyyyyyyy"}},
	{"warning", [8]string{"...yy...", "...yy...", "..yrry..", "..yrry..", ".yyrryy.", ".yyyyyy.", "yyyrryyy", "yyyyyyyy"}},
	{"info", [8]string{"..bbbb..", ".bbwwbb.", "bbbbbbbb", "bbbwwbbb", "bbbwwbbb", "bbbwwbbb", ".bbwwbb.", "..bbbb.."}},
	{"heart", [8]string{"........", ".rr..rr.", "rrrrrrrr", "rrrrrrrr", "rrrrrrrr", ".rrrrrr.", "..rrrr..", "...rr..."}},
	{"check", [8]string{"........", "......G.", ".....GG.", "G...GG..", "GG.GG...", ".GGGG...", "..GG....", "........"}},
	{"battery", [8]string{"........", "ssssssss", "sGGGGGGs", "sGGGGGGss", "sGGGGGGss", "sGGGGGGs", "ssssssss", "........"}},
	{"washer", [8]string{"ssssssss", "sr.sssks", "ssssssss", "s.cccc.s", "s.cbbc.s", "s.cccc.s", "s..cc..s", "ssssssss"}},
	{"calendar", [8]string{"r.r..r.r", "rrrrrrrr", "wwwwwwww", "wkwkwkww", "wwwwwwww", "wkwkwkww", "wwwwwwww", "wwwwwwww"}},
}

func icons() []string {
	names := make([]string, len(iconList))
	for i, ic := range iconList {
		names[i] = ic.name
	}
	return names
}

// drawIcon paints the named icon (each LED scale x scale) with its top left at x,y; it reports whether
// the name exists.
func drawIcon(img *image.RGBA, name string, x, y, scale int) bool {
	for _, ic := range iconList {
		if ic.name != name {
			continue
		}
		for ry, row := range ic.rows {
			for rx := 0; rx < 8 && rx < len(row); rx++ {
				c, ok := iconPalette[row[rx]]
				if !ok {
					continue
				}
				for a := 0; a < scale; a++ {
					for b := 0; b < scale; b++ {
						img.SetRGBA(x+rx*scale+a, y+ry*scale+b, c)
					}
				}
			}
		}
		return true
	}
	return false
}
