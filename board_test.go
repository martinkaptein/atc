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
