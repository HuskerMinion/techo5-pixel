// Command gallery writes docs/icons.html, the page that shows every built-in icon. Run it after a change
// to the icons or to page.html: go generate ./render/cmd/gallery
package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/HuskerMinion/techo5-pixel/internal/core"
	"github.com/HuskerMinion/techo5-pixel/render"
)

//go:generate go run . -out ../../../docs/icons.html

//go:embed page.html
var template string

// icon is one icon as the page reads it. A picture is 64 letters, or 256 for a large one, row by row: one
// of Colors, or a dot for an LED that is off. With no Large the page doubles the small ones, as the
// display does.
type icon struct {
	Name     string            `json:"name"`
	Words    []string          `json:"words,omitempty"`
	Colors   map[string]string `json:"colors"`
	Pictures []string          `json:"pictures"`
	Large    []string          `json:"large,omitempty"`
}

func main() {
	out := flag.String("out", "docs/icons.html", "the page to write")
	flag.Parse()
	p, err := page()
	if err == nil {
		err = os.WriteFile(*out, []byte(p), 0o644)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gallery:", err)
		os.Exit(1)
	}
}

func page() (string, error) {
	var rows []string
	for _, ic := range gallery() {
		b, err := json.Marshal(ic)
		if err != nil {
			return "", err
		}
		rows = append(rows, string(b))
	}
	return strings.Replace(template, "/*ICONS*/", "\n"+strings.Join(rows, ",\n")+"\n", 1), nil
}

// gallery is the built-in icons by name.
func gallery() []icon {
	words := map[string][]string{}
	for w, name := range core.IconWords() {
		words[name] = append(words[name], w)
	}
	names := render.Icons()
	slices.Sort(names)
	var all []icon
	for _, name := range names {
		slices.Sort(words[name])
		ic := icon{Name: name, Words: words[name], Colors: map[string]string{}}
		letters := map[string]string{}
		pictures := func(art render.Art) (out []string) {
			for _, frame := range art.Frames {
				var p strings.Builder
				for _, c := range frame {
					if c.A == 0 {
						p.WriteByte('.')
						continue
					}
					hex := fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
					if letters[hex] == "" {
						letters[hex] = string(rune('a' + len(letters)))
						ic.Colors[letters[hex]] = hex
					}
					p.WriteString(letters[hex])
				}
				out = append(out, p.String())
			}
			return out
		}
		ic.Pictures = pictures(render.BuiltIn(name, false))
		ic.Large = pictures(render.BuiltIn(name, true))
		all = append(all, ic)
	}
	return all
}
