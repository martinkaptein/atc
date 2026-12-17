package main

import (
	"testing"
	"testing/synctest"
	"time"

	termbox "github.com/nsf/termbox-go"
)

func TestPauseAndQuit(t *testing.T) {
	g := &GameState{rules: &DEFAULT_RULES, clock: 10 * Minutes}
	now := time.Unix(0, 0)
	ui := gameControls{nextTick: now.Add(3 * time.Second)}
	key := func(ch rune) gameAction {
		return ui.key(g, termbox.Event{Ch: ch}, now)
	}
	esc := func() gameAction {
		return ui.key(g, termbox.Event{Key: termbox.KeyEsc}, now)
	}

	key('a')
	key('r')
	key('/')
	if !ui.paused || !ui.frozen() {
		t.Fatal("slash should pause")
	}
	now = now.Add(time.Hour)
	key(',')
	key('2')
	ui.key(g, termbox.Event{Key: termbox.KeyBackspace}, now)
	if g.clock != 10*Minutes || g.ci.buf != "AR" {
		t.Fatal("paused input changed the clock or pending command")
	}
	key('?')
	if !ui.help || esc() != keepPlaying || ui.help || ui.confirming {
		t.Fatal("Esc should only close help")
	}
	if esc() != keepPlaying || !ui.confirming {
		t.Fatal("Esc should ask before quitting a paused game")
	}
	now = now.Add(time.Minute)
	if esc() != keepPlaying || ui.confirming || !ui.paused {
		t.Fatal("cancelling should return to pause")
	}
	key('/')
	if ui.frozen() || ui.nextTick.Sub(now) != 3*time.Second {
		t.Fatal("resuming should preserve the remainder of the tick")
	}

	esc()
	now = now.Add(time.Minute)
	key(',')
	key('/')
	ui.key(g, termbox.Event{Key: termbox.KeyEnter}, now)
	if !ui.confirming || !ui.frozen() || g.clock != 10*Minutes {
		t.Fatal("quit prompt should freeze play until an explicit answer")
	}
	key('N')
	if ui.frozen() || ui.nextTick.Sub(now) != 3*time.Second {
		t.Fatal("N should restore play without skipping time")
	}
	key('2')
	if g.ci.last != "AR2" {
		t.Fatal("could not finish the pending command")
	}
	esc()
	if key('y') != leaveGame {
		t.Fatal("Y should confirm quit")
	}
}

func TestGameOverKeys(t *testing.T) {
	g := &GameState{end_reason: &EndReason{message: "Success"}}
	var ui gameControls
	now := time.Now()
	ui.key(g, termbox.Event{Ch: '/'}, now)
	if ui.frozen() || ui.key(g, termbox.Event{Ch: 'r'}, now) != restartGame {
		t.Fatal("R should restart a finished game")
	}
	if ui.key(g, termbox.Event{Key: termbox.KeyEsc}, now) != leaveGame {
		t.Fatal("a finished game has no progress to lose")
	}
}

// Exercise the event loop with a virtual clock and no terminal.
func TestPausedTimer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g, err := NewGame(&DEFAULT_RULES, DEFAULT_BOARD, DIFFICULTIES[0], 42)
		if err != nil {
			t.Fatal(err)
		}
		input := make(chan termbox.Event)
		start, lastClock := time.Now(), g.clock
		var ticks []time.Duration
		draw := func(game *GameState, _ *gameControls) error {
			if game.clock != lastClock {
				ticks = append(ticks, time.Since(start))
				lastClock = game.clock
			}
			return nil
		}
		go func() {
			if restart, err := playGame(g, input, draw); err != nil || restart {
				t.Errorf("unexpected exit: restart=%t err=%v", restart, err)
			}
		}()
		synctest.Wait()
		send := func(ch rune, key termbox.Key) {
			input <- termbox.Event{Type: termbox.EventKey, Ch: ch, Key: key}
			synctest.Wait()
		}
		time.Sleep(tickInterval - time.Second)
		send('/', 0)
		time.Sleep(time.Hour)
		send(0, termbox.KeyEsc)
		time.Sleep(time.Hour)
		send('n', 0)
		time.Sleep(time.Hour)
		send('/', 0)
		time.Sleep(2 * time.Second)
		send(0, termbox.KeyEsc)
		time.Sleep(time.Minute)
		send('Y', 0)
		if len(ticks) != 1 || ticks[0] != 3*time.Hour+tickInterval {
			t.Errorf("expected a single tick after three hours plus one interval, got %v", ticks)
		}
	})
}
