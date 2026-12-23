package app

import (
	"context"
	"strings"
	"testing"
	"time"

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
	if c, ok := a.screens.Get("s"); !ok || c.Icon != "my-dot" {
		t.Errorf("after a restart the icon is %q", c.Icon)
	}
	if ok, text := send(CmdIcon, map[string]any{"name": "my-dot"}); !ok || a.has("my-dot") {
		t.Errorf("not deleted: %q", text)
	}
}
