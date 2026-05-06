package game

import "testing"

func TestPlayerMovesRight(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	startX := s.Players[0].Pos.X
	MovePlayer(&s, 0, 2)
	if s.Players[0].Pos.X <= startX {
		t.Fatal("player should have moved right")
	}
}

func TestPlayerMovesLeft(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	s.Players[0].Pos.X = 20
	startX := s.Players[0].Pos.X
	MovePlayer(&s, 0, -2)
	if s.Players[0].Pos.X >= startX {
		t.Fatal("player should have moved left")
	}
}

func TestFirePlayerSpawnsBullet(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	FirePlayer(&s, 0)
	active := 0
	for _, b := range s.Bullets {
		if b.Active && b.Kind == KindBulletPlayer {
			active++
		}
	}
	if active == 0 {
		t.Fatal("expected at least one player bullet after FirePlayer")
	}
}

func TestFirePlayerCooldown(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	FirePlayer(&s, 0) // first shot
	before := len(s.Bullets)
	FirePlayer(&s, 0) // should be blocked by cooldown
	if len(s.Bullets) != before {
		t.Fatal("second shot should be blocked by cooldown")
	}
}

func TestTickCountIncreases(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	Tick(&s, 1.0)
	if s.TickCount != 1 {
		t.Fatalf("tick count: want 1, got %d", s.TickCount)
	}
}
