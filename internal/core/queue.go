package core

import (
	"errors"
	"image/color"
	"time"
)

// MaxQueue is how many messages wait, the one on the screen included.
const MaxQueue = 10

// ErrFull is a message that finds the queue full.
var ErrFull = errors.New("ten messages are waiting already")

// Message is one notification from Home Assistant.
type Message struct {
	Text     string
	Icon     string
	Color    color.RGBA
	Flash    bool
	Duration time.Duration // each time it shows
	Repeat   int           // how many times it shows
}

// Normalize holds a message to its limits, with def for no duration.
func (m Message) Normalize(def time.Duration) Message {
	if m.Duration <= 0 {
		m.Duration = def
	}
	m.Duration = clampDur(m.Duration, MinMessage, MaxMessage)
	m.Repeat = min(max(m.Repeat, 1), MaxRepeat)
	return m
}

// Queue is the messages in order. The first is on the screen once Current says so.
type Queue struct {
	items  []Message
	shown  int // times the first has finished
	start  time.Time
	active bool
}

// Len is how many messages are waiting, the one on the screen included.
func (q *Queue) Len() int { return len(q.items) }

// Push adds a message at the end, or says the queue is full.
func (q *Queue) Push(m Message) error {
	if len(q.items) >= MaxQueue {
		return ErrFull
	}
	q.items = append(q.items, m)
	return nil
}

// Current is the message on the screen at now, moving on past the ones whose time is up.
func (q *Queue) Current(now time.Time) (Message, bool) {
	for len(q.items) > 0 {
		if !q.active {
			q.active, q.start, q.shown = true, now, 0
		}
		m := q.items[0]
		if now.Sub(q.start) < m.Duration {
			return m, true
		}
		q.shown++
		if q.shown < m.Repeat {
			q.start = q.start.Add(m.Duration)
			continue
		}
		q.pop()
	}
	return Message{}, false
}

// Started is when the message on the screen began its present showing, for the renderer's clock.
func (q *Queue) Started() time.Time { return q.start }

// Deadline is when the present showing ends, if a message is on the screen.
func (q *Queue) Deadline() (time.Time, bool) {
	if len(q.items) == 0 || !q.active {
		return time.Time{}, false
	}
	return q.start.Add(q.items[0].Duration), true
}

// Dismiss drops the message on the screen, whatever its repeats. It reports whether there was one.
func (q *Queue) Dismiss() bool {
	if len(q.items) == 0 {
		return false
	}
	q.pop()
	return true
}

// Clear drops every message.
func (q *Queue) Clear() { q.items, q.active, q.shown = nil, false, 0 }

func (q *Queue) pop() {
	q.items = q.items[1:]
	q.active, q.shown = false, 0
	if len(q.items) == 0 {
		q.items = nil
	}
}
