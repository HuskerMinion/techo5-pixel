package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Limits of the owner's own icons.
const (
	MaxOwnIcons    = 32
	MaxPictureLen  = 1024 // what TECHO5 lets one argument of a command be
	MaxIconFrames  = 8    // at 8x8; MaxPictureLen has room for 3 at 16x16
	ownIconsFile   = "icons.json"
	maxOwnIconFile = 128 << 10

	// The icons are on the device's flash: an automation that sends new ones all day is written at most
	// this many times at once, then once an ownSaveEvery. What waits is in memory, and is written at the end.
	ownSaves     = 40
	ownSaveEvery = time.Hour
)

// Picture is an icon as pixels: its frames, row by row, with Side LEDs, 8 or 16, along each side.
type Picture struct {
	Side   int
	Frames [][]color.RGBA
}

// ParsePicture reads an icon as the icon page writes it: the colors, then up to 8 frames, with a | between.
//
//	r=ff3040 w=ffffff|........ .rr..rr. (8 rows)|...
//
// A frame of 64 pixels is 8x8 and one of 256 is 16x16; an icon's frames are all the same.
//
// A letter or digit is an LED of that color, a dot one that is off. Spaces, commas and line breaks between
// the rows are for people, and are skipped.
func ParsePicture(s string) (Picture, error) {
	if len(s) > MaxPictureLen {
		return Picture{}, fmt.Errorf("the picture is longer than %d characters", MaxPictureLen)
	}
	parts := strings.Split(strings.Trim(strings.TrimSpace(s), "|"), "|")
	if len(parts) < 2 {
		return Picture{}, errors.New("a picture is its colors, a |, and 8 rows of 8 pixels or 16 of 16")
	}
	colors := map[rune]color.RGBA{}
	for _, f := range strings.FieldsFunc(parts[0], func(r rune) bool { return r == ' ' || r == ',' || r == '\n' || r == '\r' || r == '\t' }) {
		k, hex, _ := strings.Cut(f, "=")
		hex = strings.TrimPrefix(hex, "#")
		n, err := strconv.ParseUint(hex, 16, 32)
		if len(k) != 1 || !letter(rune(k[0])) || len(hex) != 6 || err != nil {
			return Picture{}, fmt.Errorf("%.20q is not a color: write a letter or digit, = and six hex digits, like r=ff3040", f)
		}
		colors[rune(k[0])] = color.RGBA{uint8(n >> 16), uint8(n >> 8), uint8(n), 255}
	}
	if parts = parts[1:]; len(parts) > MaxIconFrames {
		return Picture{}, fmt.Errorf("an icon has up to %d frames, this one has %d", MaxIconFrames, len(parts))
	}
	out := Picture{Frames: make([][]color.RGBA, len(parts))}
	for i, p := range parts {
		var pix []color.RGBA
		for _, r := range p {
			switch r {
			case ' ', ',', '\n', '\r', '\t':
				continue
			}
			c, ok := colors[r]
			if !ok && r != '.' {
				return Picture{}, fmt.Errorf("frame %d uses %q, which has no color", i+1, r)
			}
			pix = append(pix, c)
		}
		side := 0
		switch len(pix) {
		case 8 * 8:
			side = 8
		case 16 * 16:
			side = 16
		default:
			return Picture{}, fmt.Errorf("frame %d has %d pixels, not 64 (8 by 8) or 256 (16 by 16)", i+1, len(pix))
		}
		if i > 0 && side != out.Side {
			return Picture{}, fmt.Errorf("frame %d is %d by %d, and the first is %d by %d: an icon has one size", i+1, side, side, out.Side, out.Side)
		}
		out.Side, out.Frames[i] = side, pix
	}
	return out, nil
}

func letter(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

// IconName is a name as icons have them: small letters, with - for a space.
func IconName(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), "-") }

// OwnIcons is the icons the owner made, kept in a file of the add-on's state folder.
type OwnIcons struct {
	path    string // "" keeps them in memory only
	icons   map[string]string
	dirty   bool
	saves   int
	savedAt time.Time
}

// LoadOwnIcons reads the icons kept in dir; with no dir they are kept in memory only. One that does not
// read is left out. The store works whatever the error, which is for the log.
func LoadOwnIcons(dir string) (*OwnIcons, error) {
	o := &OwnIcons{icons: map[string]string{}}
	if dir == "" {
		return o, nil
	}
	o.path = filepath.Join(dir, ownIconsFile)
	st, err := os.Stat(o.path)
	if errors.Is(err, fs.ErrNotExist) {
		return o, nil
	}
	var b []byte
	switch {
	case err != nil:
	case st.Size() > maxOwnIconFile:
		err = fmt.Errorf("%d bytes is too much", st.Size())
	default:
		b, err = os.ReadFile(o.path)
	}
	kept := map[string]string{}
	if err == nil {
		err = json.Unmarshal(b, &kept)
	}
	if err != nil {
		return o, fmt.Errorf("your icons could not be read: %w", err)
	}
	bad := 0
	for name, pic := range kept {
		if _, perr := ParsePicture(pic); perr != nil || name == "" || name != IconName(name) || len(o.icons) >= MaxOwnIcons {
			bad++
			continue
		}
		o.icons[name] = pic
	}
	if bad > 0 {
		return o, fmt.Errorf("%d of your icons could not be read", bad)
	}
	return o, nil
}

// Has is whether name is one of them.
func (o *OwnIcons) Has(name string) bool { return o.icons[name] != "" }

// Set keeps an icon, in place of the one of that name; an empty picture deletes it. It reports whether
// that changed anything.
func (o *OwnIcons) Set(name, picture string) (changed bool, err error) {
	if name = IconName(name); name == "" {
		return false, errors.New("an icon needs a name")
	}
	if picture = strings.TrimSpace(picture); picture == "" {
		if !o.Has(name) {
			return false, fmt.Errorf("there is no icon of yours called %q", name)
		}
		delete(o.icons, name)
		o.dirty = true
		return true, nil
	}
	if _, err := ParsePicture(picture); err != nil {
		return false, err
	}
	if o.icons[name] == picture {
		return false, nil
	}
	if !o.Has(name) && len(o.icons) >= MaxOwnIcons {
		return false, fmt.Errorf("there are %d icons of yours, the most there can be: delete one first", MaxOwnIcons)
	}
	o.icons[name] = picture
	o.dirty = true
	return true, nil
}

// All is every icon's frames, by name.
func (o *OwnIcons) All() map[string]Picture {
	out := make(map[string]Picture, len(o.icons))
	for name, pic := range o.icons {
		if f, err := ParsePicture(pic); err == nil {
			out[name] = f
		}
	}
	return out
}

// Save writes what changed, when it is due: at once, but at most once an hour after the first ownSaves.
// last is the add-on ending: what waits is written whatever the time.
func (o *OwnIcons) Save(now time.Time, last bool) error {
	if !o.dirty || o.path == "" || !last && o.saves >= ownSaves && now.Sub(o.savedAt) < ownSaveEvery {
		return nil
	}
	// Counted whether it goes through or not: a full disk is not tried again and again.
	o.saves++
	o.savedAt = now
	b, err := json.Marshal(o.icons)
	if err != nil {
		return err
	}
	if err := writeFile(o.path, b); err != nil {
		return fmt.Errorf("your icons could not be saved: %w", err)
	}
	o.dirty = false
	return nil
}

// writeFile puts b in path whole or not at all: a power cut leaves the old file or the new.
func writeFile(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".icons-*")
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if serr := f.Sync(); err == nil {
		err = serr
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}
