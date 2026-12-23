package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var (
	blank   = strings.Repeat(".", 64)
	blank16 = strings.Repeat(".", 256)
)

const heart = "r=ff3040|.rr..rr.,rrrrrrrr,rrrrrrrr,rrrrrrrr,.rrrrrr.,..rrrr..,...rr...,........"

func TestParsePicture(t *testing.T) {
	f, err := ParsePicture(heart)
	if err != nil || f.Side != 8 || len(f.Frames) != 1 || f.Frames[0][0].A != 0 || f.Frames[0][1].R != 0xff || f.Frames[0][1].G != 0x30 || f.Frames[0][1].A != 255 {
		t.Fatalf("%v %v", f, err)
	}
	if f, err = ParsePicture("a=#00FF00, B=0000ff | a" + blank[1:] + " |\n B" + blank[1:] + "|"); err != nil || len(f.Frames) != 2 || f.Frames[0][0].G != 255 || f.Frames[1][0].B != 255 {
		t.Fatalf("two frames: %v %v", f, err)
	}
	for name, bad := range map[string]string{
		"no frame":        "r=ff3040",
		"no colors":       blank,
		"short":           "r=ff3040|rr",
		"long":            "r=ff3040|" + blank + ".",
		"no such color":   "r=ff3040|x" + blank[1:],
		"bad hex":         "r=ff30zz|" + blank,
		"signed hex":      "r=+f3040|" + blank,
		"short hex":       "r=f34|" + blank,
		"a dot's color":   ".=ff3040|" + blank,
		"two letters":     "rr=ff3040|" + blank,
		"empty frame":     "r=ff3040|" + blank + "||" + blank,
		"too many frames": "r=ff3040" + strings.Repeat("|"+blank, 9),
		"too long":        "r=ff3040|" + blank + strings.Repeat(" ", 1024),
		"not ascii":       "é=ff3040|" + blank,
		"two sizes":       "r=ff3040|" + blank + "|" + blank16,
		"between sizes":   "r=ff3040|" + blank + blank,
	} {
		if f, err := ParsePicture(bad); err == nil {
			t.Errorf("%s was taken: %v", name, f)
		}
	}
	// The most an icon can be fits one argument.
	most := make([]string, 0, 16)
	for i := range 16 {
		most = append(most, fmt.Sprintf("%c=ff3040", 'a'+i))
	}
	if s := strings.Join(most, " ") + strings.Repeat("|"+blank, 8); len(s) > MaxPictureLen {
		t.Errorf("16 colors and 8 frames are %d characters", len(s))
	}
	// At 16x16 that is 3 frames, as the icon page has it. A fourth does not fit even with one color.
	f, err = ParsePicture(strings.Join(most, " ") + strings.Repeat("|"+blank16, 3))
	if err != nil || f.Side != 16 || len(f.Frames) != 3 || len(f.Frames[2]) != 256 {
		t.Errorf("16 colors and 3 large frames: %d of %d, %v", len(f.Frames), f.Side, err)
	}
	if _, err := ParsePicture("a=ff3040" + strings.Repeat("|"+blank16, 4)); err == nil {
		t.Error("4 large frames were taken")
	}
}

func TestOwnIconsAreKept(t *testing.T) {
	dir, now := t.TempDir(), time.Unix(1e9, 0)
	o, err := LoadOwnIcons(dir)
	if err != nil {
		t.Fatal(err)
	}
	if ch, err := o.Set(" My  Heart ", heart); !ch || err != nil || !o.Has("my-heart") {
		t.Fatal(ch, err)
	}
	if err := o.Save(now, false); err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(filepath.Join(dir, ownIconsFile))
	// The same again changes nothing and writes nothing.
	if ch, err := o.Set("my-heart", heart); ch || err != nil {
		t.Fatal(ch, err)
	}
	_ = o.Save(now, true)
	if st2, _ := os.Stat(filepath.Join(dir, ownIconsFile)); !os.SameFile(st, st2) {
		t.Error("written again with nothing changed")
	}
	if o, err = LoadOwnIcons(dir); err != nil || !o.Has("my-heart") || len(o.All()) != 1 {
		t.Fatal("not there after a restart", err)
	}
	if _, err := o.Set("my-heart", "nonsense"); err == nil || !o.Has("my-heart") {
		t.Error("a bad picture took the place of a good one")
	}
	if ch, err := o.Set("my-heart", ""); !ch || err != nil || o.Has("my-heart") {
		t.Error("not deleted", err)
	}
	if _, err := o.Set("my-heart", ""); err == nil {
		t.Error("deleted twice")
	}
	if _, err := o.Set("  ", heart); err == nil {
		t.Error("an icon with no name")
	}
	for i := range MaxOwnIcons {
		if _, err := o.Set(fmt.Sprint("i", i), heart); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := o.Set("one-more", heart); err == nil {
		t.Error("more than the most")
	}
	if _, err := o.Set("i3", strings.Replace(heart, "ff3040", "00ff00", 1)); err != nil {
		t.Error("a full store takes no change:", err)
	}
}

func TestOwnIconsFileThatIsBroken(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, ownIconsFile)
	for _, s := range []string{"", "{", "[]", `{"a":3}`, strings.Repeat(" ", maxOwnIconFile+1)} {
		_ = os.WriteFile(p, []byte(s), 0o600)
		if o, err := LoadOwnIcons(dir); err == nil || o == nil || len(o.All()) != 0 {
			t.Errorf("%.10q: %v", s, err)
		}
	}
	_ = os.WriteFile(p, []byte(`{"good":"`+heart+`","bad":"x","Not A Name":"`+heart+`"}`), 0o600)
	if o, err := LoadOwnIcons(dir); err == nil || !o.Has("good") || len(o.All()) != 1 {
		t.Error("the good one is not kept, or nothing was said:", err)
	}
}

// An automation that sends a new picture every minute all day.
func TestOwnIconsWriteLittle(t *testing.T) {
	dir, now, saved := t.TempDir(), time.Unix(1e9, 0), 0
	o, _ := LoadOwnIcons(dir)
	for i := range 24 * 60 {
		if _, err := o.Set("x", fmt.Sprintf("r=%06x|%s", i, blank)); err != nil {
			t.Fatal(err)
		}
		if err := o.Save(now.Add(time.Duration(i)*time.Minute), false); err != nil {
			t.Fatal(err)
		}
		if !o.dirty {
			saved++
		}
	}
	if saved > ownSaves+24 {
		t.Errorf("written %d times in a day", saved)
	}
	if err := o.Save(now, true); err != nil || o.dirty {
		t.Error("not written at the end:", err)
	}
	// A folder that cannot be written is told, and is not tried with every icon.
	o, _ = LoadOwnIcons(filepath.Join(dir, "none"))
	_, _ = o.Set("x", heart)
	if err := o.Save(now, false); err == nil || !o.Has("x") {
		t.Error("no error, or the icon is gone")
	}
}

// The file as 0.4.0 wrote it, with 8x8 icons only, and one with both sizes.
func TestIconsSavedBy040(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, ownIconsFile)
	const saved = `{"my-heart":"r=ff3040|.rr..rr. rrrrrrrr rrrrrrrr rrrrrrrr .rrrrrr. ..rrrr.. ...rr... ........","two":"a=00ff00 b=0000ff|` +
		`aaaaaaaabbbbbbbbaaaaaaaabbbbbbbbaaaaaaaabbbbbbbbaaaaaaaabbbbbbbb|bbbbbbbbaaaaaaaabbbbbbbbaaaaaaaabbbbbbbbaaaaaaaabbbbbbbbaaaaaaaa"}`
	if err := os.WriteFile(p, []byte(saved), 0o600); err != nil {
		t.Fatal(err)
	}
	o, err := LoadOwnIcons(dir)
	if err != nil {
		t.Fatal(err)
	}
	all := o.All()
	if h, two := all["my-heart"], all["two"]; len(all) != 2 || h.Side != 8 || h.Frames[0][1].R != 0xff || two.Side != 8 || len(two.Frames) != 2 || two.Frames[1][0].B != 0xff {
		t.Fatalf("%v", all)
	}
	// Reading them writes nothing.
	if err := o.Save(time.Unix(1e9, 0), true); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != saved {
		t.Error("the file was written")
	}
	if ch, err := o.Set("big", "r=ff3040|r"+blank16[1:]); !ch || err != nil {
		t.Fatal(ch, err)
	}
	if err := o.Save(time.Unix(1e9, 0), false); err != nil {
		t.Fatal(err)
	}
	if o, err = LoadOwnIcons(dir); err != nil || len(o.All()) != 3 || o.All()["big"].Side != 16 {
		t.Error("both sizes together:", err)
	}
}
