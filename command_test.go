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
