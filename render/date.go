package render

import (
	"strings"
	"time"
)

// dateWords is one language's short day names, from Sunday, and month names, in capitals.
type dateWords struct{ days, months []string }

func words(days, months string) dateWords {
	return dateWords{strings.Fields(days), strings.Fields(months)}
}

// dates is the languages the date is written in besides English: the words TECHO5's own short date has
// (echod/internal/lib/locale), without the commas and the periods of an abbreviation, as in English.
// Japanese is not here: its day names can't be drawn 5 LEDs tall.
var dates = map[string]dateWords{
	"ca": words("DG DL DT DC DJ DV DS", "GEN FEBR MARÇ ABR MAIG JUNY JUL AG SET OCT NOV DES"),
	"de": words("SO MO DI MI DO FR SA", "JAN FEB MÄRZ APR MAI JUNI JULI AUG SEP OKT NOV DEZ"),
	"es": words("DOM LUN MAR MIÉ JUE VIE SÁB", "ENE FEB MAR ABR MAY JUN JUL AGO SEPT OCT NOV DIC"),
	"fr": words("DIM LUN MAR MER JEU VEN SAM", "JANV FÉVR MARS AVR MAI JUIN JUIL AOÛT SEPT OCT NOV DÉC"),
	"gl": words("DOM LUN MAR MÉR XOV VEN SÁB", "XAN FEB MAR ABR MAIO XUÑ XUL AGO SET OUT NOV DEC"),
	"it": words("DOM LUN MAR MER GIO VEN SAB", "GEN FEB MAR APR MAG GIU LUG AGO SET OTT NOV DIC"),
	"nl": words("ZO MA DI WO DO VR ZA", "JAN FEB MRT APR MEI JUN JUL AUG SEP OKT NOV DEC"),
	"pl": words("ND PN WT ŚR CZ PT SB", "STY LUT MAR KWI MAJ CZE LIP SIE WRZ PAŹ LIS GRU"),
	"pt": words("DOM SEG TER QUA QUI SEX SÁB", "JAN FEV MAR ABR MAI JUN JUL AGO SET OUT NOV DEZ"),
	"ro": words("DUM LUN MAR MIE JOI VIN SÂM", "IAN FEB MAR APR MAI IUN IUL AUG SEPT OCT NOV DEC"),
	"ru": words("ВС ПН ВТ СР ЧТ ПТ СБ", "ЯНВ ФЕВ МАР АПР МАЯ ИЮН ИЮЛ АВГ СЕН ОКТ НОЯ ДЕК"),
	"tr": words("PAZ PZT SAL ÇAR PER CUM CMT", "OCA ŞUB MAR NİS MAY HAZ TEM AĞU EYL EKİ KAS ARA"),
}

// dateText is the clock's date in lang, a tag as the device says it ("de", "ca-valencia"): "MON JAN 2",
// "MO 2. JAN", "LUN 2 ENE". A language it does not know is English.
func dateText(t time.Time, lang string) string {
	lang, _, _ = strings.Cut(strings.ToLower(lang), "-")
	if lang == "ja" {
		return t.Format("1/2") // the dashes below say the day
	}
	w, ok := dates[lang]
	if !ok {
		return strings.ToUpper(t.Format("Mon Jan 2"))
	}
	num := t.Format("2")
	if lang == "de" {
		num += "."
	}
	return w.days[t.Weekday()] + " " + num + " " + w.months[t.Month()-1]
}

// dateRise is how many LEDs a letter of fontDate may reach above font5's, for its accent. One more row
// below is for a cedilla.
const dateRise = 2

// fontDate is font5 with the letters the dates need, which have room for an accent on the clock.
var fontDate = func() *font {
	defs := make(map[rune]string, len(glyphs5)+len(glyphsDate))
	for r, d := range glyphs5 {
		blank := strings.Repeat("0", strings.IndexByte(d, '/'))
		defs[r] = strings.Repeat(blank+"/", dateRise) + d + "/" + blank
	}
	for r, d := range glyphsDate {
		defs[r] = d
	}
	// The Cyrillic letters that look like Latin ones.
	for i, latin := range []rune("ABEKMHOPCT") {
		defs[[]rune("АВЕКМНОРСТ")[i]] = defs[latin]
	}
	return parseFont(dateRise+6, defs)
}()

// glyphsDate is the letters the dates need that font5 lacks.
var glyphsDate = map[rune]string{
	'Á': "001/010/010/101/111/101/101/000",
	'Â': "010/101/010/101/111/101/101/000",
	'Ä': "101/000/010/101/111/101/101/000",
	'Ç': "000/000/011/100/100/100/011/010",
	'É': "001/010/111/100/110/100/111/000",
	'Ğ': "111/000/011/100/101/101/011/000",
	'İ': "010/000/111/010/010/010/111/000",
	'Ñ': "111/000/110/101/101/101/101/000",
	'Ś': "001/010/011/100/010/001/110/000",
	'Ş': "000/000/011/100/010/001/110/010",
	'Û': "010/101/000/101/101/101/111/000",
	'Ź': "001/010/111/001/010/100/111/000",

	'Б': "000/000/111/100/110/101/110/000",
	'Г': "000/000/111/100/100/100/100/000",
	'Д': "00000/00000/01110/01010/01010/11111/10001/00000",
	'И': "0000/0000/1001/1001/1011/1101/1001/0000",
	'Л': "0000/0000/0111/0101/0101/0101/1001/0000",
	'П': "000/000/111/101/101/101/101/000",
	'Ф': "00000/00000/01110/10101/10101/01110/00100/00000",
	'Ч': "000/000/101/101/011/001/001/000",
	'Ю': "00000/00000/10010/10101/11101/10101/10010/00000",
	'Я': "000/000/011/101/011/101/101/000",
}
