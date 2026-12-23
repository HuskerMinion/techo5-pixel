package core

import (
	"errors"
	"image/color"
	"time"
)

// MaxCustomScreens is how many pushed screens can be in the rotation at once.
const MaxCustomScreens = 8

// ErrScreensFull is returned when a ninth distinct custom screen is pushed.
var ErrScreensFull = errors.New("eight custom screens are in use already")

// Custom is one pushed screen that takes part in the rotation.
type Custom struct {
	Name        string
	Text        string
	Icon        IconChoice
	Color       color.RGBA
	Color2      color.RGBA
	Effect      string
	Progress    float64
	HasProgress bool
	Duration    time.Duration // 0 uses the rotate_seconds setting
	TTL         time.Duration // 0 stays until removed or restart
	Updated     time.Time
}

// ScreenStore keeps custom screens in the order they were first added.
type ScreenStore struct {
	items []Custom
}

// Len is how many custom screens are stored right now.
func (s *ScreenStore) Len() int { return len(s.items) }

// Set adds, updates in place, or (when c.Text is empty) removes a custom screen. It reports whether
// the screen's text changed (always true for a new screen, false when removed).
func (s *ScreenStore) Set(c Custom, now time.Time) (textChanged bool, err error) {
	s.Prune(now)
	c.Name = NormalizeName(c.Name)
	if c.Name == "" {
		return false, errors.New("a screen needs a name")
	}
	c.Text = CapText(c.Text, MaxTextLen)
	if c.Text == "" {
		s.Remove(c.Name)
		return false, nil
	}
	c.Updated = now
	for i := range s.items {
		if s.items[i].Name == c.Name {
			changed := s.items[i].Text != c.Text
			s.items[i] = c
			return changed, nil
		}
	}
	if len(s.items) >= MaxCustomScreens {
		return false, ErrScreensFull
	}
	s.items = append(s.items, c)
	return true, nil
}

// Remove drops the named screen, keeping the order of the rest.
func (s *ScreenStore) Remove(name string) bool {
	name = NormalizeName(name)
	for i := range s.items {
		if s.items[i].Name == name {
			s.items = append(s.items[:i], s.items[i+1:]...)
			if len(s.items) == 0 {
				s.items = nil
			}
			return true
		}
	}
	return false
}

// Clear drops every custom screen.
func (s *ScreenStore) Clear() { s.items = nil }

// Prune removes any custom screen that has not been updated within its TTL.
func (s *ScreenStore) Prune(now time.Time) {
	n := 0
	for _, c := range s.items {
		if c.TTL > 0 && now.Sub(c.Updated) >= c.TTL {
			continue
		}
		s.items[n] = c
		n++
	}
	clear(s.items[n:])
	if n == 0 {
		s.items = nil
		return
	}
	s.items = s.items[:n]
}

// Active prunes expired screens and returns the remaining ones in insertion order.
func (s *ScreenStore) Active(now time.Time) []Custom {
	s.Prune(now)
	return s.items
}

// Get looks up a custom screen by name (trimmed and case-insensitive).
func (s *ScreenStore) Get(name string) (Custom, bool) {
	name = NormalizeName(name)
	for _, c := range s.items {
		if c.Name == name {
			return c, true
		}
	}
	return Custom{}, false
}

// NextExpiry returns the earliest expiration time among active screens that have a TTL.
func (s *ScreenStore) NextExpiry() (time.Time, bool) {
	var earliest time.Time
	ok := false
	for _, c := range s.items {
		if c.TTL <= 0 {
			continue
		}
		exp := c.Updated.Add(c.TTL)
		if !ok || exp.Before(earliest) {
			earliest, ok = exp, true
		}
	}
	return earliest, ok
}
