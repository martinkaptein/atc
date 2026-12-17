package main

import "testing"

func TestDefaultBoardLoaded(t *testing.T) {
	if DEFAULT_BOARD == nil {
		t.Fatal("DEFAULT_BOARD is nil")
	}
	if DEFAULT_BOARD.width == 0 || DEFAULT_BOARD.height == 0 {
		t.Fatalf("invalid board size: %dx%d", DEFAULT_BOARD.width, DEFAULT_BOARD.height)
	}
	if len(DEFAULT_BOARD.entrypoints) == 0 {
		t.Fatal("expected entrypoints on default board")
	}
	if len(DEFAULT_BOARD.routes) == 0 {
		t.Fatal("expected routes on default board")
	}
}

func TestInvalidBoard(t *testing.T) {
	for _, tc := range []struct{ grid, routes string }{
		{"01", "1: -1-E"},
		{"01", "1: 0--E"},
		{"01", "1: 00-1-E"},
		{"01", "0: 0-1-E"},
		{"01", "-1: 0-1-E"},
		{"01", ""},
		{"001", "1: 0-1-E"},
		{"=1", "1: =-1-E"},
		{"+=+1", "1: =-1-E"},
	} {
		if _, err := ParseBoard("invalid", tc.grid, tc.routes); err == nil {
			t.Errorf("accepted grid %q, routes %q", tc.grid, tc.routes)
		}
	}
}

func TestEdgeAirport(t *testing.T) {
	b, err := ParseBoard("edge", "=+1", "1: =-1-E")
	if err != nil {
		t.Fatal(err)
	}
	if b.entrypoints['='].Direction != DIR_E {
		t.Error("airport should face east")
	}
}
