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
}

func icons() []string {
	names := make([]string, len(iconList))
	for i, ic := range iconList {
		names[i] = ic.name
	}
	return names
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

// drawIcon paints the named icon (each LED scale x scale) with its top left at x,y for time t; it
// reports whether the name exists.
func drawIcon(img *image.RGBA, name string, x, y, scale int, t time.Duration) bool {
	if art, ok := ownIcon(name); ok {
		for i, c := range art[iconFrame(t, len(art))] {
			if c.A == 0 {
				continue
			}
			for a := range scale {
				for b := range scale {
					img.SetRGBA(x+i%8*scale+a, y+i/8*scale+b, c)
				}
			}
		}
		return true
	}
	for _, ic := range iconList {
		if ic.name != name {
			continue
		}
		rows := ic.frames[iconFrame(t, len(ic.frames))]
		for ry, row := range rows {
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
