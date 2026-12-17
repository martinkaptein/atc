package main

import (
	"reflect"
	"testing"
)

func TestPresetSchedules(t *testing.T) {
	for _, board := range BOARDS {
		for _, preset := range RULES {
			for _, diff := range DIFFICULTIES {
				t.Run(board.name+"/"+preset.name+"/"+diff.name, func(t *testing.T) {
					for seed := int64(1); seed <= 100; seed++ {
						checkGame(t, board, preset, diff, seed)
					}
				})
			}
		}
	}
}

func checkGame(t *testing.T, board *Board, preset *GameRules, diff *Difficulty, seed int64) {
	t.Helper()
	rules := *preset
	g, err := NewGame(&rules, board, diff, seed)
	if err != nil {
		t.Fatalf("seed %d: %v", seed, err)
	}
	if rules != *preset {
		t.Fatal("starting a game modified the rules")
	}
	if len(g.planes) != diff.num_planes {
		t.Fatalf("seed %d: generated %d flights", seed, len(g.planes))
	}
	seen := map[rune]bool{}
	for i, p := range g.planes {
		if p.callsign < 'A' || p.callsign > 'Z' || seen[p.callsign] {
			t.Fatalf("seed %d: invalid or duplicate callsign %q", seed, p.callsign)
		}
		seen[p.callsign] = true
		if p.start > diff.duration || p.start < Ticks(board.width)*p.typ.ticks_per_move {
			t.Fatalf("seed %d: invalid start time %v for %s", seed, p.start, p.typ.name)
		}
		for _, prev := range g.planes[:i] {
			if prev.start < p.start {
				t.Fatal("flights out of order")
			}
			if !p.entry.is_airport && p.entry == prev.entry && p.initial_height == prev.initial_height && prev.start-p.start < REUSE_ENTRYPOINT_TIME {
				t.Fatalf("seed %d: flight %c too close to %c", seed, p.callsign, prev.callsign)
			}
		}
	}

	// No player input. A conflict or boundary error is an expected end.
	for tick := Ticks(0); tick < diff.duration && g.end_reason == nil; tick++ {
		g.Tick()
	}
	if g.end_reason == nil {
		t.Fatalf("seed %d: game did not end", seed)
	}
}

func TestRestartSchedule(t *testing.T) {
	rules := DEFAULT_RULES
	diff := DIFFICULTIES[len(DIFFICULTIES)-1]
	start := func(board *Board) *GameState {
		g, err := NewGame(&rules, board, diff, 42)
		if err != nil {
			t.Fatal(err)
		}
		return g
	}
	first := start(NOFLY_BOARD)
	start(CROSSWAYS_BOARD)
	if !reflect.DeepEqual(first.planes, start(NOFLY_BOARD).planes) {
		t.Fatal("replaying the same seed changed the flights")
	}
}

func TestInvalidGameSettings(t *testing.T) {
	for _, rules := range []GameRules{
		{},
		{have_heli: true}, // NoFly Zone has no airports.
		{have_prop: true, last_plane_start: 15 * Minutes}, // too few slots for slow planes
	} {
		if _, err := NewGame(&rules, NOFLY_BOARD, &Difficulty{duration: 16 * Minutes, num_planes: 26}, 1); err == nil {
			t.Errorf("expected error for %+v", rules)
		}
	}
}

func TestAltitudeCrossing(t *testing.T) {
	prop := &Plane{typ: &PLANE_TYPE_PROP, state: StateFlying, height: 5, last_height: 4, wait_ticks: 1, fuel_left: 10}
	jet := &Plane{height: 4, last_height: 5}
	if !prop.Collides(jet) {
		t.Fatal("missed simultaneous altitude swap")
	}
	if err := prop.Tick(&GameState{}); err != nil {
		t.Fatal(err)
	}
	if prop.Collides(jet) {
		t.Fatal("previous climb counted again while the prop held altitude")
	}
}

func TestHelicopterTakeoffAndHover(t *testing.T) {
	board := DEFAULT_BOARD
	p := newPlane(&PLANE_TYPE_HELI, board, Route{entry: '=', exit: '0', Direction: DIR_W}, 5*Minutes, 0)
	p.callsign = 'A'
	g := &GameState{board: board, rules: &DEFAULT_RULES, planes: []*Plane{p}, clock: 5 * Minutes}
	send := func(command string) {
		t.Helper()
		for _, k := range command {
			g.KeyPressed(k)
		}
		if g.ci.reply != "Roger" {
			t.Fatalf("%s: %s", command, g.ci.reply)
		}
	}

	g.Tick()
	origin := p.Position
	send("AA2")
	g.Tick()
	if !p.IsFlying() || p.Position != origin.Move(DIR_W, 1) || p.height != 1 {
		t.Fatalf("helicopter failed to take off and move: %s", p)
	}
	send("AK")
	hover, fuel := p.Position, p.fuel_left
	g.Tick()
	g.Tick()
	if p.Position != hover || p.height != 2 || p.fuel_left != fuel-2 {
		t.Fatal("hover must stop forward movement while climbing and using fuel")
	}
	send("AK")
	g.Tick()
	if p.Position != hover.Move(DIR_W, 1) {
		t.Fatal("second K did not release hover")
	}
}
