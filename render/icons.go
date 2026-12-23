package render

import (
	"image"
	"image/color"
	"time"
)

// iconPalette maps the letters used in the icon bitmaps to colors; "." is off.
var iconPalette = map[byte]color.RGBA{
	'y': {0xff, 0xc4, 0x00, 255}, 'o': {0xff, 0x7a, 0x00, 255}, 'w': {0xe8, 0xf0, 0xff, 255},
	'g': {0x8a, 0x96, 0xa8, 255}, 'b': {0x2f, 0x8c, 0xff, 255}, 'c': {0x5a, 0xd1, 0xff, 255},
	'r': {0xff, 0x30, 0x40, 255}, 'G': {0x33, 0xdd, 0x66, 255}, 'p': {0xc0, 0x50, 0xff, 255},
	'k': {0x3a, 0x3f, 0x48, 255}, 's': {0xd8, 0xd8, 0xd8, 255}, 'n': {0xb8, 0x73, 0x33, 255},
	'e': {0x4a, 0x55, 0x68, 255}, 'd': {0x1c, 0x7a, 0x38, 255},
	'i': {0x58, 0x65, 0xf2, 255},
}

type namedIcon struct {
	name   string
	frames [][8]string
}

var iconList = []namedIcon{
	{"sun", [][8]string{
		{"...y....", "y..y..y.", ".yyyyy..", "yyyyyyyy", ".yyyyy..", "y..y..y.", "...y....", "........"},
		{"...y....", ".o.y.o..", "..yyy...", "yyyyyyyy", "..yyy...", ".o.y.o..", "...y....", "........"},
		{"...o....", "y..y..y.", ".yyyyy..", "oyyyyyyo", ".yyyyy..", "y..y..y.", "...o....", "........"},
		{"..y.y...", "..yyy...", ".yyyyy..", ".yyyyy..", ".yyyyy..", "..yyy...", "..y.y...", "........"},
	}},
	{"cloud", [][8]string{
		{"........", "..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "........", "........"},
	}},
	{"partly-cloudy", [][8]string{
		{"y..y.gg.", ".yy.gwwg", "yyyygwwg", ".yggwwwg", "y.gwwwwg", "..gggggg", "........", "........"},
		{"...o.gg.", "oyy.gwwg", "yyyygwwg", ".oggwwwg", "..gwwwwg", "..gggggg", "........", "........"},
	}},
	{"rain", [][8]string{
		{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "..c..c..", ".c..c..c", "........"},
		{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", ".c..c..c", "..c..c..", "...c..c."},
		{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "...c..c.", "..c..c..", ".c..c..c"},
		{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "....c..c", "...c..c.", "..c..c.."},
	}},
	{"snow", [][8]string{
		{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "..w..w..", ".w..w..w", "..w..w.."},
		{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", ".w..w..w", "..w..w..", "...w..w."},
		{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "...w..w.", "..w..w..", ".w..w..w"},
		{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "..w..w..", "...w..w.", "..w..w.."},
	}},
	{"storm", [][8]string{
		{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "...yy...", "..yy....", "...y...."},
		{"..ggg...", ".geewg..", "gweewggg", "gwwwwwwg", ".gggggg.", "..yww...", ".yyw....", "..y....."},
		{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "........", "...y....", "........"},
		{"..ggg...", ".gwwwg..", "gwwwwwgg", "gwwwwwwg", ".gggggg.", "...ww...", "..wwy...", "...y...."},
	}},
	{"fog", [][8]string{
		{"........", ".gggggg.", "........", "gggggggg", "........", ".gggggg.", "........", "gggggggg"},
		{"........", "..gggggg", "........", ".gggggg.", "........", "gggggg..", "........", ".gggggg."},
	}},
	{"moon", [][8]string{
		{"..yyy...", ".yy.....", "yy......", "yy......", "yy......", ".yy...yy", "..yyyyy.", "........"},
		{"..yyy.w.", ".yy.....", "yy...w..", "yy......", "yy......", ".yy...yy", "..yyyyy.", "........"},
	}},
	{"wind", [][8]string{
		{"........", "..ccccc.", "......c.", "cccccc.c", "........", ".ccccc..", ".....c..", ".ccccc.."},
		{"........", "...cccc.", ".......c", ".cccccc.", "........", "..ccccc.", "......c.", "..cccc.."},
		{"........", ".ccccc..", ".....c..", "..ccccc.", "........", "...cccc.", ".......c", "ccccc..."},
		{"........", "ccccc...", "....c...", "...cccc.", "........", "cccccc..", "......c.", "...cccc."},
	}},
	{"thermometer", [][8]string{
		{"..www...", ".w...w..", ".w.r.w..", ".w.r.w..", ".w.r.w..", "wrrrrrw.", "wrrrrrw.", ".wwwww.."},
	}},
	{"drop", [][8]string{
		{"...c....", "...c....", "..ccc...", "..ccc...", ".ccccc..", ".ccwcc..", "..ccc...", "........"},
	}},
	{"bell", [][8]string{
		{"...yy...", "..yyyy..", ".yyyyyy.", ".yyyyyy.", ".yyyyyy.", "yyyyyyyy", "........", "...yy..."},
		{"...yy...", "..yyyy..", ".yyyyyy.", ".yyyyyy.", "yyyyyyy.", "yyyyyyy.", "........", "..yy...."},
		{"...yy...", "..yyyy..", ".yyyyyy.", ".yyyyyy.", ".yyyyyy.", "yyyyyyyy", "........", "...yy..."},
		{"...yy...", "..yyyy..", ".yyyyyy.", ".yyyyyy.", ".yyyyyyy", ".yyyyyyy", "........", "....yy.."},
	}},
	{"music-note", [][8]string{
		{"....pppp", "....p..p", "....p..p", "....p..p", "..ppp.pp", ".pppp.pp", "..pp....", "........"},
		{"........", "....pppp", "....p..p", "....p..p", "....p..p", "..ppp.pp", ".pppp.pp", "..pp...."},
		{"....pppp", "....p..p", "....p..p", "....p..p", "..ppp.pp", ".pppp.pp", "..pp....", "........"},
		{"...pppp.", "...p..p.", "...p..p.", "...p..p.", ".ppp.pp.", "pppp.pp.", ".pp.....", "........"},
	}},
	{"home", [][8]string{
		{"...oo...", "..oooo..", ".oooooo.", "oooooooo", ".wwwwww.", ".ww..ww.", ".ww..ww.", ".wwwwww."},
	}},
	{"light-bulb", [][8]string{
		{"..yyyy..", ".yyyyyy.", ".yyyyyy.", ".yyyyyy.", "..yyyy..", "..gggg..", "..gggg..", "...gg..."},
	}},
	{"door", [][8]string{
		{".kkkkkk.", ".kooook.", ".kooook.", ".kooook.", ".koooyk.", ".kooook.", ".kooook.", ".kkkkkk."},
	}},
	{"lock", [][8]string{
		{"..gggg..", ".g....g.", ".g....g.", "yyyyyyyy", "yyykkyyy", "yyykkyyy", "yyyyyyyy", "yyyyyyyy"},
	}},
	{"warning", [][8]string{
		{"...yy...", "...yy...", "..yrry..", "..yrry..", ".yyrryy.", ".yyyyyy.", "yyyrryyy", "yyyyyyyy"},
		{"...oo...", "...oo...", "..owwo..", "..owwo..", ".oowwoo.", ".oooooo.", "ooowwooo", "oooooooo"},
	}},
	{"info", [][8]string{
		{"..bbbb..", ".bbwwbb.", "bbbbbbbb", "bbbwwbbb", "bbbwwbbb", "bbbwwbbb", ".bbwwbb.", "..bbbb.."},
	}},
	{"heart", [][8]string{
		{"........", ".rr..rr.", "rrrrrrrr", "rrrrrrrr", "rrrrrrrr", ".rrrrrr.", "..rrrr..", "...rr..."},
		{"........", "........", "..rr.rr.", ".rrrrrr.", ".rrrrrr.", "..rrrr..", "...rr...", "........"},
		{"........", ".rr..rr.", "rrrrwrrr", "rrrwrrrr", "rrrrrrrr", ".rrrrrr.", "..rrrr..", "...rr..."},
		{"........", "........", "..rr.rr.", ".rrrrrr.", ".rrrrrr.", "..rrrr..", "...rr...", "........"},
	}},
	{"check", [][8]string{
		{"........", "......G.", ".....GG.", "G...GG..", "GG.GG...", ".GGGG...", "..GG....", "........"},
	}},
	{"battery", [][8]string{
		{"........", "sssssss.", "sGGGGGs.", "sGGGGGss", "sGGGGGss", "sGGGGGs.", "sssssss.", "........"},
	}},
	{"charging", [][8]string{
		{"........", "sssssss.", "sGkkkks.", "sGkkkkss", "sGkkkkss", "sGkkkks.", "sssssss.", "........"},
		{"........", "sssssss.", "sGGkkks.", "sGGkkkss", "sGGkkkss", "sGGkkks.", "sssssss.", "........"},
		{"........", "sssssss.", "sGGGGks.", "sGGGGkss", "sGGGGkss", "sGGGGks.", "sssssss.", "........"},
		{"........", "sssssss.", "sGGGGGs.", "sGGGGGss", "sGGGGGss", "sGGGGGs.", "sssssss.", "........"},
	}},
	{"washer", [][8]string{
		{"ssssssss", "sr.sssks", "ssssssss", "s.cccc.s", "s.cbbc.s", "s.cccc.s", "s..cc..s", "ssssssss"},
		{"ssssssss", "sr.sssks", "ssssssss", "s.wccc.s", "s.cbwc.s", "s.bcbc.s", "s..bb..s", "ssssssss"},
		{"ssssssss", "sr.sssks", "ssssssss", "s.ccwc.s", "s.bwcb.s", "s.cccb.s", "s..bc..s", "ssssssss"},
		{"ssssssss", "sr.sssks", "ssssssss", "s.cbcc.s", "s.bccw.s", "s.wcbc.s", "s..cc..s", "ssssssss"},
	}},
	{"calendar", [][8]string{
		{"r.r..r.r", "rrrrrrrr", "wwwwwwww", "wkwkwkww", "wwwwwwww", "wkwkwkww", "wwwwwwww", "wwwwwwww"},
	}},
	{"mail", [][8]string{
		{"........", "wwwwwwww", "ww....ww", "w.w..w.w", "w..ww..w", "w......w", "wwwwwwww", "........"},
	}},
	{"phone", [][8]string{
		{".GGGGGG.", "GGGGGGGG", "GG.GG.GG", "...GG...", "..GGGG..", ".GGwwGG.", ".GGwwGG.", ".GGGGGG."},
		{"GGGGGGGG", "GG....GG", "...GG...", "...GG...", "..GGGG..", ".GGwwGG.", ".GGwwGG.", ".GGGGGG."},
	}},
	{"timer", [][8]string{
		{"ssssssss", ".wywyyw.", "..yyyy..", "...yy...", "...kk...", "..kkkk..", ".kkkkkk.", "ssssssss"},
		{"ssssssss", ".wkkkkw.", "..yyyy..", "...yy...", "...yk...", "..kkyk..", ".kkkykk.", "ssssssss"},
		{"ssssssss", ".wkkkkw.", "..kkyk..", "...yk...", "...yk...", "..kyyk..", ".yyyyyy.", "ssssssss"},
		{"ssssssss", ".wkkkkw.", "..kkkk..", "...kk...", "...kk...", "..yyyy..", ".yyyyyy.", "ssssssss"},
	}},
	{"car", [][8]string{
		{"........", "..rrrr..", ".rccrcr.", "rrccrcrr", "yrrrrrrr", "rrrrrrrr", ".gg..gg.", "........"},
	}},
	{"trash", [][8]string{
		{"...ss...", "ssssssss", "........", ".gsgsgs.", ".gsgsgs.", ".gsgsgs.", ".gsgsgs.", ".gggggg."},
	}},
	{"plant", [][8]string{
		{".GG..GG.", "GGdGGdGG", ".GGddGG.", "...dd...", "..nnnn..", ".nnnnnn.", "..nnnn..", "..nnnn.."},
	}},
	{"fire", [][8]string{
		{"...r....", "..rr....", "..ror...", ".rooor..", ".royyor.", "rooyyoor", "rroyyorr", ".rrrrrr."},
		{"....r...", "...rr...", "..ror...", ".rooor..", "royyyor.", "rooyyorr", "rroyyorr", ".rrrrrr."},
		{"...r....", "..ror...", ".rooor..", ".rooyr..", "rooyyor.", "royyyoor", "rroyyorr", ".rrrrrr."},
		{"..r.....", "..rr....", ".roor...", ".royor..", "rooyyorr", "royyyor.", "rroyyorr", ".rrrrrr."},
	}},
	{"leak", [][8]string{
		{"...c....", "..ccc...", "..cwc...", "...c....", "........", "........", "..bbbb..", "...bb..."},
		{"........", "...c....", "..ccc...", "..cwc...", "...c....", "........", "..bbbb..", ".b.bb.b."},
		{"........", "........", "...c....", "..ccc...", "..cwc...", "...c....", ".b.bb.b.", "..bbbb.."},
		{"........", "........", "........", "........", "...c....", "..cwc...", "b.bbbb.b", ".bbbbbb."},
	}},
	{"fan", [][8]string{
		{"...cc...", "...cc...", "...cc...", "cccwwccc", "cccwwccc", "...cc...", "...cc...", "...cc..."},
		{"cc....cc", ".cc..cc.", "..cccc..", "...ww...", "...ww...", "..cccc..", ".cc..cc.", "cc....cc"},
	}},
	{"tv", [][8]string{
		{".s....s.", "..s..s..", "ssssssss", "sbbbbbbs", "sbccbbbs", "sbbbbbbs", "ssssssss", "..k..k.."},
	}},
	{"robot-vacuum", [][8]string{
		{"..ssss..", ".sccccs.", "skkkkkks", "skkGkkks", "skkkkkks", "skkkkkks", ".skkkks.", "..ssss.."},
		{"..ssss..", ".sckkks.", "skkkkkcs", "skkGkkks", "skkkkkks", "skkkkkks", ".skkkks.", "..ssss.."},
		{"..ssss..", ".skkkks.", "skkkkkks", "skkGkkks", "skkkkkks", "skkkkkks", ".sccccs.", "..ssss.."},
		{"..ssss..", ".skkcks.", "sckkkkks", "skkGkkks", "skkkkkks", "skkkkkks", ".skkkks.", "..ssss.."},
	}},
	{"package", [][8]string{
		{"........", "nnnyynnn", "nnnyynnn", "nnnyynnn", "nnnnnnnn", "nnnnnnnn", "nnnnnwwn", "nnnnnnnn"},
	}},
	{"dishwasher", [][8]string{
		{"ssssssss", "s.c..c..", "s.w.w.w.", "s.w.w.w.", "s.w.w.w.", "sggggggg", "s.......", "ssssssss"},
		{"ssssssss", "s...c..c", "s.w.w.w.", "s.w.w.w.", "s.w.w.w.", "sggggggg", "s.......", "ssssssss"},
	}},
	{"dryer", [][8]string{
		{"ssssssss", "so....ss", "ssssssss", "s.oooo.s", "s.oyro.s", "s.oryo.s", "s..oo..s", "ssssssss"},
		{"ssssssss", "so....ss", "ssssssss", "s.oooo.s", "s.oryo.s", "s.oyro.s", "s..oo..s", "ssssssss"},
	}},
	{"oven", [][8]string{
		{"ssssssss", "srsrsrss", "ssssssss", "s.wwww.s", "s......s", "s.oyyo.s", "s.oooo.s", "ssssssss"},
	}},
	{"microwave", [][8]string{
		{"........", "ssssssss", "s.....sG", "s.yyy.ss", "s.yyy.sk", "s.....sk", "ssssssss", "........"},
	}},
	{"fridge", [][8]string{
		{".cccccc.", ".ccccwc.", ".ccccwc.", ".eeeeee.", ".ccccwc.", ".ccccwc.", ".cccccc.", ".k....k."},
	}},
	{"coffee", [][8]string{
		{"..s..s..", ".s..s...", "nnnnnn..", "wwwwwwww", "wwwwww.w", "wwwwww.w", "wwwwwwww", ".wwww..."},
		{".s..s...", "..s..s..", "nnnnnn..", "wwwwwwww", "wwwwww.w", "wwwwww.w", "wwwwwwww", ".wwww..."},
	}},
	{"shower", [][8]string{
		{"ggggg...", "g...g...", "g.sssss.", "g.......", "g.c.c.c.", "g.......", "g.c.c.c.", "g......."},
		{"ggggg...", "g...g...", "g.sssss.", "g.c.c.c.", "g.......", "g.c.c.c.", "g.......", "g.c.c.c."},
	}},
	{"toilet", [][8]string{
		{"www.....", "www.....", "www.....", "wwgggggg", ".wwwwwww", "..wwwww.", "..wwww..", "..wwwww."},
	}},
	{"bed", [][8]string{
		{"........", "n.......", "n.......", "nwwbbbbb", "nwwbbbbb", "nnnnnnnn", "n......n", "........"},
	}},
	{"window", [][8]string{
		{"wwwwwwww", "wccwwccw", "wccwwccw", "wwwwwwww", "wccwwccw", "wccwwccw", "wwwwwwww", "nnnnnnnn"},
	}},
	{"blinds", [][8]string{
		{"gggggggg", "ssssssss", "........", "ssssssss", "........", "ssssssss", "......y.", "......y."},
	}},
	{"garage", [][8]string{
		{"...gg...", ".gggggg.", "gggggggg", "gwwwwwwg", "geeeeeeg", "gwwwwwwg", "geeeeeeg", "gwwwwwwg"},
	}},
	{"key", [][8]string{
		{"........", ".yyy....", "y...y...", "y...yyyy", "y...y.yy", ".yyy..y.", "........", "........"},
	}},
	{"camera", [][8]string{
		{"........", "..sss...", "ssssssrs", "sskbbkss", "ssbccbss", "sskbbkss", "ssssssss", "........"},
	}},
	{"doorbell", [][8]string{
		{".ssssss.", ".s....s.", ".s.yy.s.", ".syyyys.", ".syyyys.", ".s.yy.s.", ".s....s.", ".ssssss."},
		{".ssssss.", ".s....s.", ".s.oo.s.", ".soooos.", ".soooos.", ".s.oo.s.", ".s....s.", ".ssssss."},
	}},
	{"person", [][8]string{
		{"...cc...", "..cccc..", "...cc...", ".bbbbbb.", "bbbbbbbb", "b.bbbb.b", "..b..b..", "..b..b.."},
	}},
	{"people", [][8]string{
		{"........", ".cc..yy.", ".cc..yy.", "........", "bbbboooo", "bbbboooo", "bbbboooo", "........"},
	}},
	{"baby", [][8]string{
		{"...nn...", ".yyyyyy.", "yyyyyyyy", "y.yyyy.y", "yyyyyyyy", "yyyccyyy", ".yyccyy.", "..yyyy.."},
	}},
	{"dog", [][8]string{
		{".nnnnnn.", "nnwwwwnn", "nnkwwknn", "nnwwwwnn", ".wwkkww.", ".wwwwww.", "..wrrw..", "...rr..."},
	}},
	{"cat", [][8]string{
		{"o......o", "oo....oo", "oooooooo", "oGooooGo", "oooooooo", "wowppowo", "oooooooo", ".oooooo."},
	}},
	{"bus", [][8]string{
		{".yyyyyyy", "yccyccyc", "yccyccyc", "yyyyyyyy", "yyyyyyyr", "ykkyykky", ".gg..gg.", "........"},
	}},
	{"bike", [][8]string{
		{".ww.....", "..r..ww.", "..rrrr..", "..r..r..", ".ssrrss.", "s..ss..s", "s..ss..s", ".ss..ss."},
	}},
	{"plane", [][8]string{
		{"...ww...", "...ww...", "..wwww..", "wwwwwwww", "ww.ww.ww", "...ww...", "..wwww..", ".w.ww.w."},
	}},
	{"train", [][8]string{
		{".rrrrrr.", "rccccccr", "rccccccr", "rrrrrrrr", "ryrrrryr", "rrrrrrrr", ".gg..gg.", "gg....gg"},
	}},
	{"sunrise", [][8]string{
		{"...ww...", "..wwww..", "........", "..yyyy..", ".yyyyyy.", "yyyyyyyy", "bbbbbbbb", "........"},
	}},
	{"sunset", [][8]string{
		{"..wwww..", "...ww...", "........", "..oooo..", ".oooooo.", "oooooooo", "bbbbbbbb", "........"},
	}},
	{"umbrella", [][8]string{
		{"...pp...", ".pppppp.", "pppppppp", "p.ps.p.p", "...s....", "...s....", ".s.s....", "..s....."},
	}},
	{"tree", [][8]string{
		{"...GG...", "..GGGG..", "...GG...", "..GGGG..", ".GGGGGG.", "GGGGGGGG", "...nn...", "...nn..."},
	}},
	{"gift", [][8]string{
		{"..y..y..", "...yy...", "rrryyrrr", "yyyyyyyy", "rrryyrrr", "rrryyrrr", "rrryyrrr", "........"},
	}},
	{"cake", [][8]string{
		{"..o..o..", "..w..w..", ".pppppp.", "pwppwppw", "nnnnnnnn", "wwwwwwww", "nnnnnnnn", "........"},
		{"..y..y..", "..w..w..", ".pppppp.", "pwppwppw", "nnnnnnnn", "wwwwwwww", "nnnnnnnn", "........"},
	}},
	{"clock", [][8]string{
		{"..wwww..", ".w.r..w.", "w..r...w", "w..r...w", "w..rrr.w", "w......w", ".w....w.", "..wwww.."},
	}},
	{"alarm", [][8]string{
		{"rr....rr", "r.rrrr.r", ".rwwwwr.", ".rwkwwr.", ".rwkkwr.", ".rwwwwr.", "..rrrr..", ".r....r."},
		{"yy....yy", "y.rrrr.y", ".rwwwwr.", ".rwkwwr.", ".rwkkwr.", ".rwwwwr.", "..rrrr..", ".r....r."},
	}},
	{"plug", [][8]string{
		{"..s..s..", "..s..s..", ".wwwwww.", ".wwwwww.", ".wwwwww.", "..wwww..", "...gg...", "...gg..."},
	}},
	{"solar", [][8]string{
		{"yyy.....", "yyy.....", "yy......", ".wwwwwww", ".wbbwbbw", ".wwwwwww", ".wbbwbbw", ".wwwwwww"},
	}},
	{"wifi", [][8]string{
		{"........", "..cccc..", ".c....c.", "c..cc..c", "..c..c..", "........", "...cc...", "...cc..."},
	}},
	{"medicine", [][8]string{
		{"....rrr.", "...rrrrr", "..rrrrrr", ".wrrrrr.", "wwwwrr..", "wwwww...", "wwwww...", ".www...."},
	}},
	{"book", [][8]string{
		{".bbbbbb.", "bbyyyyb.", "bbbbbbb.", "bbyyybb.", "bbbbbbb.", "bbbbbbb.", "bwwwwww.", ".bbbbbb."},
	}},
	{"shopping", [][8]string{
		{"ss......", ".s......", ".soooooo", ".soooooo", ".sooooo.", ".sssss..", "........", ".s...s.."},
	}},
	{"up", [][8]string{
		{"...GG...", "..GGGG..", ".GGGGGG.", "GGGGGGGG", "...GG...", "...GG...", "...GG...", "...GG..."},
	}},
	{"down", [][8]string{
		{"...oo...", "...oo...", "...oo...", "...oo...", "oooooooo", ".oooooo.", "..oooo..", "...oo..."},
	}},
	{"cross", [][8]string{
		{"rr....rr", "rrr..rrr", ".rrrrrr.", "..rrrr..", "..rrrr..", ".rrrrrr.", "rrr..rrr", "rr....rr"},
	}},
	{"question", [][8]string{
		{"..yyyy..", ".yy..yy.", ".....yy.", "....yy..", "...yy...", "........", "...yy...", "........"},
	}},
	{"air-conditioner", [][8]string{
		{"wwwwwwww", "wwwwwwGw", "wwwwwwww", ".eeeeee.", "........", ".c..c..c", "c..c..c.", ".c..c..c"},
		{"wwwwwwww", "wwwwwwGw", "wwwwwwww", ".eeeeee.", ".c..c..c", "c..c..c.", ".c..c..c", "........"},
	}},
	{"radiator", [][8]string{
		{".o..o..o", "o..o..o.", "........", "ssssssss", "ss.ss.ss", "ss.ss.ss", "ssssssss", "s......s"},
		{"o..o..o.", ".o..o..o", "........", "ssssssss", "ss.ss.ss", "ss.ss.ss", "ssssssss", "s......s"},
	}},
	{"heat-pump", [][8]string{
		{"ssssssss", "s.cc.srs", "scwwcsrs", "scwwcsbs", "s.cc.sbs", "ssssssss", ".g....g.", "........"},
		{"ssssssss", "sc..csrs", "s.ww.srs", "s.ww.sbs", "sc..csbs", "ssssssss", ".g....g.", "........"},
	}},
	{"robot-mower", [][8]string{
		{"........", "........", ".r......", "oooo....", "oooooG.G", "gg.ggGGG", "dddddddd", "........"},
		{"........", "........", "..r.....", ".oooo...", ".ooooo.G", "dgg.ggGG", "dddddddd", "........"},
		{"........", "........", "...r....", "..oooo..", "..oooooG", "ddgg.ggG", "dddddddd", "........"},
		{"........", "........", "....r...", "...oooo.", "...ooooo", "dddgg.gg", "dddddddd", "........"},
	}},
	{"power-meter", [][8]string{
		{"ssssssss", "swkwkwrs", "ssssssss", "s...yy.s", "s..yy..s", "s.yyyy.s", "s..yy..s", "ssysssss"},
	}},
	{"inverter", [][8]string{
		{"ssssssss", "s......s", "s.yy...s", "sy..y..s", "s....yys", "s......s", "ssssssGs", ".g....g."},
		{"ssssssss", "s......s", "syy....s", "s..y..ys", "s...yy.s", "s......s", "ssssssGs", ".g....g."},
	}},
	{"server", [][8]string{
		{"ssssssss", "sGysskks", "........", "ssssssss", "sGksskks", "........", "ssssssss", "sGysskks"},
		{"ssssssss", "sGksskks", "........", "ssssssss", "sGysskks", "........", "ssssssss", "sGksskks"},
	}},
	{"processor", [][8]string{
		{".y.yy.y.", "yeeeeeey", ".ebbbbe.", "yebccbey", "yebccbey", ".ebbbbe.", "yeeeeeey", ".y.yy.y."},
	}},
	{"memory", [][8]string{
		{"........", "GGGGGGGG", "GkkGGkkG", "GkkGGkkG", "GGGGGGGG", "yyyyy.yy", "........", "........"},
	}},
	{"disk", [][8]string{
		{".wwwwww.", "wwwwwwww", "bbbbbbbb", "wbbbbbbw", "bwwwwwwb", "bbbbbbbb", "wbbbbbbw", ".wwwwww."},
	}},
	{"upload", [][8]string{
		{"...cc...", "..cccc..", ".cccccc.", "...cc...", "...cc...", "w..cc..w", "w......w", "wwwwwwww"},
	}},
	{"download", [][8]string{
		{"...GG...", "...GG...", "...GG...", ".GGGGGG.", "..GGGG..", "w..GG..w", "w......w", "wwwwwwww"},
	}},
	{"no-internet", [][8]string{
		{"..gggg..", ".g....g.", "g..gg..g", "..g..g..", "........", "...g.r.r", "...g..r.", ".....r.r"},
	}},
	{"laptop", [][8]string{
		{"........", ".ssssss.", ".sbbbbs.", ".sbccbs.", ".sbbbbs.", ".ssssss.", "gggggggg", "........"},
	}},
	{"radio", [][8]string{
		{"......s.", ".....s..", "....s...", "nnnnnnnn", "nkkknyyn", "nkkknnnn", "nkkknrnn", "nnnnnnnn"},
	}},
	{"speaker", [][8]string{
		{".nnnnnn.", ".nnssnn.", ".nnnnnn.", ".nnssnn.", ".nskksn.", ".nskksn.", ".nnssnn.", ".nnnnnn."},
	}},
	{"headphones", [][8]string{
		{"..pppp..", ".p....p.", "p......p", "p......p", "ww....ww", "ww....ww", "ww....ww", "........"},
	}},
	{"microphone", [][8]string{
		{"...ww...", "..wwww..", "..wwww..", "g.wwww.g", "g..ww..g", ".gggggg.", "...gg...", "..gggg.."},
	}},
	{"game-controller", [][8]string{
		{"........", ".ssssss.", "ssksssys", "skkksbsr", "ssksssGs", "ssssssss", "ss....ss", "........"},
	}},
	{"dollar", [][8]string{
		{"...GG...", ".GGGGGG.", "GG.GG...", ".GGGGGG.", "...GG.GG", ".GGGGGG.", "...GG...", "........"},
	}},
	{"euro", [][8]string{
		{"..yyyyy.", ".yy...yy", "yyyyy...", ".yy.....", "yyyyy...", ".yy...yy", "..yyyyy.", "........"},
	}},
	{"chart", [][8]string{
		{"......GG", "......GG", "...yy.GG", "...yy.GG", "bb.yy.GG", "bb.yy.GG", "bb.yy.GG", "wwwwwwww"},
	}},
	{"price-up", [][8]string{
		{"w...GGGG", "w.....GG", "w.G..G.G", "wG.GG..G", "w.......", "w.......", "w.......", "wwwwwwww"},
	}},
	{"price-down", [][8]string{
		{"w.......", "wr......", "w.r.r...", "w..r.r.r", "w.....rr", "w....rrr", "w.......", "wwwwwwww"},
	}},
	{"followers", [][8]string{
		{"..cc....", "..cc..G.", ".....GGG", ".bbbb.G.", "bbbbbb..", "bbbbbb..", "bbbbbb..", "........"},
	}},
	{"like", [][8]string{
		{"....y...", "...yy...", "...yy...", "bbyyyyyy", "bbyyyooo", "bbyyyyyy", "bbyyyoo.", "bb.yyyy."},
	}},
	{"youtube", [][8]string{
		{"........", ".rrrrrr.", "rrwwrrrr", "rrwwwwrr", "rrwwwwrr", "rrwwrrrr", ".rrrrrr.", "........"},
	}},
	{"instagram", [][8]string{
		{".pppppp.", "p....w.p", "p..pp..r", "r.r..r.r", "r.r..r.r", "o..oo..r", "o......o", ".yyoooo."},
	}},
	{"twitch", [][8]string{
		{".ppppppp", "pwwwwwwp", "pwwpwpwp", "pwwpwpwp", "pwwwwwwp", "ppppppp.", "..pp....", "..p....."},
	}},
	{"discord", [][8]string{
		{"........", ".ii..ii.", "iiiiiiii", "iiwiiwii", "iiwiiwii", "iiiiiiii", "iii..iii", ".i....i."},
	}},
	{"github", [][8]string{
		{"..wwww..", ".wwwwww.", "ww.ww.ww", "ww....ww", "ww....ww", "www..www", "w.w..ww.", "..w..w.."},
	}},
	{"docker", [][8]string{
		{"........", "...c....", ".c.c.c.b", "bbbbbbbb", "bwbbbbb.", "bbbbbb..", ".bbbb...", "........"},
	}},
	{"bitcoin", [][8]string{
		{"..oooo..", ".owwwoo.", "oowoowoo", "oowwwooo", "oowoowoo", "oowoowoo", ".owwwoo.", "..oooo.."},
	}},
	{"ethereum", [][8]string{
		{"...wi...", "..wwii..", ".wwwiii.", "..wwii..", ".w....i.", "..wwii..", "...wi...", "........"},
	}},
	{"cardano", [][8]string{
		{"b..bb..b", "........", ".b.cc.b.", "..c..c..", "..c..c..", ".b.cc.b.", "........", "b..bb..b"},
	}},
}

func icons() []string {
	names := make([]string, len(iconList))
	for i, ic := range iconList {
		names[i] = ic.name
	}
	return names
}

// find8 is the frames of the built-in 8x8 icon of name, nil with none.
func find8(name string) [][8]string {
	for i := range iconList {
		if iconList[i].name == name {
			return iconList[i].frames
		}
	}
	return nil
}

// find16 is the frames of the built-in 16x16 icon of name, nil with none.
func find16(name string) [][16]string {
	for _, list := range icon16Lists {
		for i := range list {
			if list[i].name == name {
				return list[i].frames
			}
		}
	}
	return nil
}

func builtIn(name string, large bool) Art {
	if large {
		art := Art{Side: 16}
		for _, rows := range find16(name) {
			art.Frames = append(art.Frames, pixels(rows[:]))
		}
		return art
	}
	art := Art{Side: 8}
	for _, rows := range find8(name) {
		art.Frames = append(art.Frames, pixels(rows[:]))
	}
	return art
}

func pixels(rows []string) []color.RGBA {
	var out []color.RGBA
	for _, row := range rows {
		for x := range row {
			out = append(out, iconPalette[row[x]])
		}
	}
	return out
}

// iconFrame picks the animation frame for time t, changing only once per second.
func iconFrame(t time.Duration, n int) int {
	if n <= 1 {
		return 0
	}
	sec := int(t / time.Second)
	if sec < 0 {
		sec = 0
	}
	return sec % n
}

// hasIcon is whether drawIcon draws an icon of name at that size.
func hasIcon(name string, large bool) bool {
	if name == "" {
		return false
	}
	_, mine := ownIcon(name, large)
	return mine || find8(name) != nil || large && find16(name) != nil
}

// drawIcon paints the named icon with its top left at x,y for time t, 16x16 LEDs when large and 8x8 when
// not; it reports whether there is one for that size. Asked for large, an icon that has only an 8x8
// picture is that one doubled. It is called for every picture drawn, so it makes nothing.
func drawIcon(img *image.RGBA, name string, x, y int, large bool, t time.Duration) bool {
	if art, ok := ownIcon(name, large); ok {
		scale := 1
		if large {
			scale = 16 / art.Side
		}
		for i, c := range art.Frames[iconFrame(t, len(art.Frames))] {
			if c.A != 0 {
				dot(img, x+i%art.Side*scale, y+i/art.Side*scale, scale, c)
			}
		}
		return true
	}
	scale := 1
	if large {
		if frames := find16(name); len(frames) > 0 {
			drawRows(img, frames[iconFrame(t, len(frames))][:], x, y, 1)
			return true
		}
		scale = 2
	}
	frames := find8(name)
	if len(frames) == 0 {
		return false
	}
	drawRows(img, frames[iconFrame(t, len(frames))][:], x, y, scale)
	return true
}

func drawRows(img *image.RGBA, rows []string, x, y, scale int) {
	for ry, row := range rows {
		for rx := range len(row) {
			if c, ok := iconPalette[row[rx]]; ok {
				dot(img, x+rx*scale, y+ry*scale, scale, c)
			}
		}
	}
}

func dot(img *image.RGBA, x, y, scale int, c color.RGBA) {
	for a := range scale {
		for b := range scale {
			img.SetRGBA(x+a, y+b, c)
		}
	}
}
