package game

import "testing"

func TestSetMoveHoldMovesOnTick(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	startX := s.Players[0].Pos.X
	SetMoveHold(&s, 0, 1) // hold right
	Tick(&s, 1.0)
	if s.Players[0].Pos.X <= startX {
		t.Fatal("player should have moved right after SetMoveHold+Tick")
	}
}

func TestSetMoveHoldDecays(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	SetMoveHold(&s, 0, 1)
	for i := 0; i < moveHoldTicks+1; i++ {
		Tick(&s, 1.0)
	}
	posAfterDecay := s.Players[0].Pos.X
	Tick(&s, 1.0) // one more tick — no more held input, should not move
	if s.Players[0].Pos.X != posAfterDecay {
		t.Fatal("player should stop moving after MoveHold decays")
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
	FirePlayer(&s, 0)
	before := len(s.Bullets)
	FirePlayer(&s, 0)
	if len(s.Bullets) != before {
		t.Fatal("second shot should be blocked by cooldown")
	}
}

func TestGunnerFiresThreeBullets(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo, P1Design: int(TraitGunner)})
	FirePlayer(&s, 0)
	active := 0
	for _, b := range s.Bullets {
		if b.Active && b.Kind == KindBulletPlayer {
			active++
		}
	}
	if active != 3 {
		t.Fatalf("Gunner: want 3 bullets, got %d", active)
	}
}

func TestTwinBlastFiresTwoBullets(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo, P1Design: int(TraitTwinBlast)})
	FirePlayer(&s, 0)
	active := 0
	for _, b := range s.Bullets {
		if b.Active && b.Kind == KindBulletPlayer {
			active++
		}
	}
	if active != 2 {
		t.Fatalf("TwinBlast: want 2 bullets, got %d", active)
	}
}

func TestTankAbsorbsHit(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo, P1Design: int(TraitTank)})
	if s.Players[0].MaxHP != 2 {
		t.Fatalf("Tank: want MaxHP=2, got %d", s.Players[0].MaxHP)
	}
	// simulate collision: place enemy on player
	e := Entity{
		Pos:    s.Players[0].Pos,
		Glyph:  []string{"X"},
		Kind:   KindDrone,
		Active: true,
		HP:     99,
		Points: 0,
	}
	s.Enemies = append(s.Enemies, e)
	ResolveCollisions(&s)
	if s.Lives != InitLives {
		t.Fatalf("Tank: first hit should not cost a life, got lives=%d", s.Lives)
	}
	if s.Players[0].HP != 1 {
		t.Fatalf("Tank: HP should drop to 1, got %d", s.Players[0].HP)
	}
}

func TestTickCountIncreases(t *testing.T) {
	s := NewState(Config{Mode: ModeSolo})
	Tick(&s, 1.0)
	if s.TickCount != 1 {
		t.Fatalf("tick count: want 1, got %d", s.TickCount)
	}
}
