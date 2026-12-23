package main

import (
	"os"
	"strings"
	"testing"

	"github.com/HuskerMinion/techo5-pixel/render"
)

func TestPageIsUpToDate(t *testing.T) {
	want, err := page()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("../../../docs/icons.html")
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(got), "\r\n", "\n") != strings.ReplaceAll(want, "\r\n", "\n") {
		t.Error("docs/icons.html is out of date: run go generate ./render/cmd/gallery")
	}
}

func TestEveryIconIsShown(t *testing.T) {
	all := gallery()
	if len(all) != len(render.Icons()) {
		t.Fatalf("%d icons on the page, %d built in", len(all), len(render.Icons()))
	}
	for _, ic := range all {
		if len(ic.Pictures) == 0 {
			t.Errorf("%q has no picture", ic.Name)
		}
		for i, p := range ic.Pictures {
			if len(p) != 64 || strings.Trim(p, ".") == "" {
				t.Errorf("%q picture %d: %q", ic.Name, i, p)
			}
		}
		for i, p := range ic.Large {
			if len(p) != 256 || strings.Trim(p, ".") == "" {
				t.Errorf("%q large picture %d: %q", ic.Name, i, p)
			}
		}
	}
}
