package main

import "testing"

func TestParseCommandWithArg(t *testing.T) {
	ci := CommandInterpreter{}
	cmd := ci.parse_command("AL4")
	if cmd == nil || !cmd.valid {
		t.Fatal("expected valid command")
	}
	if cmd.callsign != 'A' || cmd.command != 'L' || cmd.arg != 4 {
		t.Fatalf("unexpected command: %+v", cmd)
	}
}

func TestParseCommandNoArg(t *testing.T) {
	ci := CommandInterpreter{}
	cmd := ci.parse_command("AS")
	if cmd == nil || !cmd.valid {
		t.Fatal("expected valid command")
	}
	if cmd.callsign != 'A' || cmd.command != 'S' {
		t.Fatalf("unexpected command: %+v", cmd)
	}
}

func TestDelayedCommands(t *testing.T) {
	p := &Plane{callsign: 'A', state: StateFlying, typ: &PLANE_TYPE_JET}
	g := &GameState{rules: &DEFAULT_RULES, planes: []*Plane{p}}
	for _, k := range "..AL2.AR1.AA4" {
		g.KeyPressed(k)
	}
	g.ci.Tick(g)
	if p.want_turn != 1 || p.want_height != 4 || len(g.ci.delayed_commands) != 1 {
		t.Fatal("expected only the two-tick command to remain queued")
	}
	g.ci.Tick(g)
	if p.want_turn != -2 || len(g.ci.delayed_commands) != 0 {
		t.Fatal("delayed turn did not run and leave the queue")
	}
}

func TestDelaysDisabled(t *testing.T) {
	p := &Plane{callsign: 'A', state: StateFlying, typ: &PLANE_TYPE_JET}
	g := &GameState{rules: &ATC_ORIGINAL_RULES, planes: []*Plane{p}}
	for _, k := range ".AR2" {
		g.KeyPressed(k)
	}
	if p.want_turn != 2 || len(g.ci.delayed_commands) != 0 {
		t.Fatal("delay prefix should be ignored when delays are disabled")
	}
}
