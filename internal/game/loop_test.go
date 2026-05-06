package game

import "testing"

func TestPlayerMovesRight(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	startX := s.Players[0].Pos.X
	Tick(&s, map[Input]bool{P1Right: true}, 1.0)
	if s.Players[0].Pos.X <= startX {
		t.Fatal("player should have moved right")
	}
}

func TestPlayerMovesLeft(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	s.Players[0].Pos.X = 20
	startX := s.Players[0].Pos.X
	Tick(&s, map[Input]bool{P1Left: true}, 1.0)
	if s.Players[0].Pos.X >= startX {
		t.Fatal("player should have moved left")
	}
}

func TestPlayerBulletFired(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	// Force tick count to 0 so fireInterval check passes
	s.TickCount = fireInterval - 1
	Tick(&s, map[Input]bool{P1Fire: true}, 1.0)
	active := 0
	for _, b := range s.Bullets {
		if b.Active && b.Kind == KindBulletPlayer {
			active++
		}
	}
	if active == 0 {
		t.Fatal("expected at least one player bullet after firing")
	}
}

func TestTickCountIncreases(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	Tick(&s, nil, 1.0)
	if s.TickCount != 1 {
		t.Fatalf("tick count: want 1, got %d", s.TickCount)
	}
}
