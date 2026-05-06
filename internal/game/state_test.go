package game

import "testing"

func TestNewSoloState(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo, P1Design: 0, P1Color: 0})
	if len(s.Players) != 1 {
		t.Fatalf("solo: want 1 player, got %d", len(s.Players))
	}
	if s.Players[0].Kind != KindPlayer {
		t.Fatal("player entity has wrong kind")
	}
}

func TestNewCoopState(t *testing.T) {
	s := NewState(Config{Mode: ModeCoop, P1Design: 0, P1Color: 0, P2Design: 1, P2Color: 1})
	if len(s.Players) != 2 {
		t.Fatalf("coop: want 2 players, got %d", len(s.Players))
	}
}

func TestInitialLives(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	if s.Lives != 3 {
		t.Fatalf("want 3 lives, got %d", s.Lives)
	}
}
