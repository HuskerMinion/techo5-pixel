package app

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"strings"
	"testing"
	"time"

	"github.com/HuskerMinion/techo5-pixel/internal/core"
	"github.com/HuskerMinion/techo5-pixel/render"
	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// An icon sent by an automation is used by name, stays through a restart, and goes when it is deleted.
func TestIconCommand(t *testing.T) {
	t.Cleanup(func() { render.SetOwn(nil) })
	ctx, now, dir := context.Background(), time.Unix(1e9, 0), t.TempDir()
	w := addonapi.Welcome{Device: addonapi.Device{Width: 960, Height: 480, TimeZone: "UTC"}}
	f := &fakeAPI{}
	a, err := New(f, w, dir)
	if err != nil {
		t.Fatal(err)
	}
	send := func(cmd string, args map[string]any) (bool, string) {
		a.command(ctx, addonapi.CommandEvent{Call: 1, Command: cmd, Args: args}, now)
		return f.replies[len(f.replies)-1], f.replyTexts[len(f.replyTexts)-1]
	}
	dot := "r=ff0000|r" + strings.Repeat(".", 63)
	if ok, text := send(CmdIcon, map[string]any{"name": "My Dot", "picture": dot}); !ok {
		t.Fatal(text)
	}
	if ok, text := send(CmdIcon, map[string]any{"name": "bad", "picture": "r=ff0000|r"}); ok || !strings.Contains(text, "1 pixels, not 64") {
		t.Errorf("a bad picture: %v %q", ok, text)
	}
	if f.opens != 0 {
		t.Error("an icon opened the display")
	}
	if a, err = New(f, w, dir); err != nil {
		t.Fatal(err)
	}
	if ok, text := send(CmdScreen, map[string]any{"name": "s", "text": "x", "icon": "my dot"}); !ok {
		t.Fatal(text)
	}
	if c, ok := a.screens.Get("s"); !ok || c.Icon.Name != "my-dot" {
		t.Errorf("after a restart the icon is %q", c.Icon.Name)
	}
	if ok, text := send(CmdIcon, map[string]any{"name": "my-dot"}); !ok || a.has("my-dot") {
		t.Errorf("not deleted: %q", text)
	}
}

// The size of an icon is the setting's, unless the message, the pin or the screen says another.
func TestTheSizeOfAnIcon(t *testing.T) {
	t.Cleanup(func() { render.SetOwn(nil) })
	for _, sz := range screenSizes {
		a, f := newApp(t, sz[0], sz[1])
		ctx := context.Background()
		set := func(size any) {
			b, _ := json.Marshal(map[string]any{"values": map[string]any{core.KeyIconSize: size}})
			a.Event(ctx, addonapi.Event{Event: addonapi.EventSettings, Data: b}, t0)
		}
		for _, c := range []struct {
			setting any
			icon    string
			large   bool
		}{
			{nil, "bell", false}, {core.IconSmall, "bell", false}, {core.IconLarge, "bell", true},
			{nil, "bell,large", true}, {core.IconSmall, "bell,large", true}, {core.IconLarge, "bell,small", false},
		} {
			set(c.setting)
			for _, name := range []string{CmdMessage, CmdPin, CmdScreen} {
				a.queue.Clear()
				cmd(a, name, map[string]any{"name": "x", "text": "hi", "icon": c.icon}, t0)
				var icon string
				var large bool
				if name == CmdScreen {
					s, _ := a.screens.Get("x")
					scr := a.customScreen(s)
					icon, large = scr.Icon, scr.Large
				} else {
					m, _ := a.queue.Current(t0)
					scr := a.messageScreen(m)
					icon, large = scr.Icon, scr.Large
				}
				if icon != "bell" || large != c.large {
					t.Errorf("%s of %q with the setting %v: %q, large %v", name, c.icon, c.setting, icon, large)
				}
			}
		}
		// A change of the setting is for what is up already too.
		cmd(a, CmdScreen, map[string]any{"name": "x", "text": "hi", "icon": "bell"}, t0)
		s, _ := a.screens.Get("x")
		for _, size := range []string{core.IconLarge, core.IconSmall} {
			set(size)
			if a.customScreen(s).Large != (size == core.IconLarge) {
				t.Errorf("the setting %q does not reach a screen that is up", size)
			}
		}
		cmd(a, CmdMessage, map[string]any{"text": "hi", "icon": "bell,huge"}, t0)
		if n := len(f.replies) - 1; f.replies[n] || !strings.Contains(f.replyTexts[n], "small or large") {
			t.Errorf("a size there is not: %q", f.replyTexts[n])
		}
	}
}

// The owner's 16x16 icon goes from the command to the picture, large whatever size is set or asked for; on
// the clock, which has no room for it, the weather keeps the icon it had.
func TestALargeIconOfTheOwners(t *testing.T) {
	t.Cleanup(func() { render.SetOwn(nil) })
	a, f := newApp(t, 960, 480)
	big := "r=ff0000|" + strings.Repeat("r", 256)
	for _, n := range []string{"mine", "sunny"} {
		if cmd(a, CmdIcon, map[string]any{"name": n, "picture": big}, t0); !f.replies[len(f.replies)-1] {
			t.Fatal(f.replyTexts)
		}
	}
	at := func(icon string) *image.RGBA {
		cmd(a, CmdScreen, map[string]any{"name": "s", "text": "x", "icon": icon}, t0)
		s, _ := a.screens.Get("s")
		return render.Frame(a.matrix, a.customScreen(s), 0)
	}
	want := at("mine,large")
	if c := want.RGBAAt(3, 8); c.R != 255 {
		t.Errorf("not drawn: %v", c)
	}
	for _, icon := range []string{"mine", "mine,small"} {
		if !bytes.Equal(at(icon).Pix, want.Pix) {
			t.Errorf("%q is not large on a screen", icon)
		}
		cmd(a, CmdMessage, map[string]any{"text": "x", "icon": icon}, t0)
		if m, ok := a.queue.Current(t0); !ok || !a.messageScreen(m).Large {
			t.Errorf("%q is not large in a message", icon)
		}
		a.queue.Clear()
	}
	warm := 70.0
	a.weather = addonapi.Weather{Available: true, Current: &addonapi.WeatherCurrent{Condition: "sunny", Temperature: &warm}}
	if icon := a.clock(t0).WeatherIcon; icon != "sun" {
		t.Errorf("the clock has %q", icon)
	}
	if icon := a.infoRows()[0].Icon; icon != "sunny" {
		t.Errorf("the information screen has %q", icon)
	}
}
