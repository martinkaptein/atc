package main

import (
	"time"
	"unicode"

	termbox "github.com/nsf/termbox-go"
)

const tickInterval = SECONDS_PER_TICK * time.Second

type gameControls struct {
	paused, confirming bool
	help, planes       bool
	page               uint
	nextTick, frozenAt time.Time
}

type gameAction int

const (
	keepPlaying gameAction = iota
	restartGame
	leaveGame
)

func (c *gameControls) frozen() bool { return c.paused || c.confirming }

// Pausing and asking to quit share one freeze interval. Cancelling a quit
// while paused must neither resume the game nor restart the tick countdown.
func (c *gameControls) key(g *GameState, ev termbox.Event, now time.Time) gameAction {
	wasFrozen := c.frozen()
	switch {
	case c.confirming:
		switch ev.Ch {
		case 'y', 'Y':
			return leaveGame
		case 'n', 'N':
			c.confirming = false
		default:
			if ev.Key == termbox.KeyEsc {
				c.confirming = false
			}
		}
	case ev.Ch == '/' && g.end_reason == nil:
		c.paused = !c.paused
		c.help, c.planes = false, false
	case c.help:
		DialogKeys(ev, &c.help, &c.page)
	case c.planes:
		DialogKeys(ev, &c.planes, nil)
	case ev.Key == termbox.KeyEsc:
		if g.end_reason != nil {
			return leaveGame
		}
		c.confirming = true
	case ev.Ch == '?':
		c.help = true
	case ev.Key == termbox.KeyTab:
		c.planes = true
	case g.end_reason != nil:
		if ev.Ch == 'R' || ev.Ch == 'r' {
			return restartGame
		}
	case c.paused:
		// Keep any partially entered command intact.
	case ev.Ch == ',':
		g.Tick()
		if g.rules.skip_to_next_tick {
			c.nextTick = now.Add(tickInterval)
		}
	case ev.Ch != 0:
		g.KeyPressed(unicode.ToUpper(ev.Ch))
	case ev.Key == termbox.KeySpace || ev.Key == termbox.KeyEnter ||
		ev.Key == termbox.KeyBackspace || ev.Key == termbox.KeyBackspace2:
		g.ci.Clear()
	}

	if !wasFrozen && c.frozen() {
		c.frozenAt = now
	} else if wasFrozen && !c.frozen() {
		c.nextTick = c.nextTick.Add(now.Sub(c.frozenAt))
	}
	return keepPlaying
}
