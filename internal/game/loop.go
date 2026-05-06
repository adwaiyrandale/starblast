package game

const (
	playerSpeed  float32 = 0.5  // cells per tick (~30 cells/sec at 60fps baseline)
	bulletSpeed  float32 = 0.4  // cells per tick
	fireCooldown         = 5    // minimum ticks between shots (~165ms at 33ms tick)
)


// Tick advances game state by one step.
// dt is normalised to a 60ms baseline: pass tickMs/60.0 so physics stay
// consistent regardless of tick rate (e.g. 33ms → dt=0.55).
func Tick(s *State, dt float32) {
	if s.Paused || s.GameOver {
		return
	}
	s.TickCount++

	tickPlayers(s, dt)
	tickBullets(s, dt)
	tickEnemies(s, dt)
	tickParticles(s)
	tickPowerupEntities(s, dt)
	ResolveCollisions(s)
	ResolvePlayerPowerups(s)
	checkWaveClear(s)
}

func tickPlayers(s *State, dt float32) {
	for i := range s.Players {
		p := &s.Players[i]
		if !p.Active {
			continue
		}
		if p.Pos.Y < float32(CanvasH-4) {
			p.Pos.Y = float32(CanvasH - 4)
		}
		if p.InvFrames > 0 {
			p.InvFrames--
		}
		if s.FireCooldown[i] > 0 {
			s.FireCooldown[i]--
		}
	}
}

// FirePlayer immediately spawns a bullet for the given player if their cooldown allows.
func FirePlayer(s *State, playerIdx int) {
	if s == nil || playerIdx >= len(s.Players) {
		return
	}
	p := &s.Players[playerIdx]
	if !p.Active || s.FireCooldown[playerIdx] > 0 || s.GameOver || s.Paused {
		return
	}
	cx := int(p.Pos.X) + glyphWidth(p.Glyph)/2
	b := Entity{
		Pos:    Vec2{float32(cx), p.Pos.Y - 1},
		Vel:    Vec2{0, -bulletSpeed},
		Glyph:  []string{"|"},
		Kind:   KindBulletPlayer,
		Active: true,
		HP:     1,
	}
	s.Bullets = append(s.Bullets, b)

	double := (playerIdx == 0 && s.P1Powerup.DoubleShot > 0) ||
		(playerIdx == 1 && s.P2Powerup.DoubleShot > 0)
	if double {
		b2 := b
		b2.Pos.X += 2
		s.Bullets = append(s.Bullets, b2)
	}
	s.FireCooldown[playerIdx] = fireCooldown
}

func tickBullets(s *State, dt float32) {
	for i := range s.Bullets {
		b := &s.Bullets[i]
		if !b.Active {
			continue
		}
		b.Pos = b.Pos.Add(b.Vel.Scale(dt))
		if b.Pos.Y < 2 || b.Pos.Y >= float32(CanvasH) {
			b.Active = false
		}
	}
}

func tickEnemies(s *State, dt float32) {
	for i := range s.Enemies {
		e := &s.Enemies[i]
		if !e.Active {
			continue
		}
		e.Pos = e.Pos.Add(e.Vel.Scale(dt))

		// Bounce drones off walls
		if e.Kind == KindDrone || e.Kind == KindCommander || e.Kind == KindBoss {
			w := float32(glyphWidth(e.Glyph))
			if e.Pos.X < 0 || e.Pos.X+w > float32(CanvasW) {
				e.Vel.X = -e.Vel.X
			}
		}

		// Wrap asteroids
		if e.Kind == KindAsteroidSmall || e.Kind == KindAsteroidLarge {
			w := float32(glyphWidth(e.Glyph))
			if e.Pos.X < -w {
				e.Pos.X = float32(CanvasW)
			}
			if e.Pos.X > float32(CanvasW) {
				e.Pos.X = -w
			}
			if e.Pos.Y < 2 {
				e.Pos.Y = float32(CanvasH - 2)
			}
			if e.Pos.Y > float32(CanvasH) {
				e.Pos.Y = 2
			}
		}
	}
}

func tickParticles(s *State) {
	for i := range s.Particles {
		p := &s.Particles[i]
		if !p.Active {
			continue
		}
		p.Timer--
		p.AnimFrame++
		if p.Timer <= 0 {
			p.Active = false
		}
	}
}

func tickPowerupEntities(s *State, dt float32) {
	for i := range s.Powerups {
		pu := &s.Powerups[i]
		if !pu.Active {
			continue
		}
		pu.Pos = pu.Pos.Add(pu.Vel.Scale(dt))
		if pu.Pos.Y > float32(CanvasH) {
			pu.Active = false
		}
	}

	if s.P1Powerup.DoubleShot > 0 {
		s.P1Powerup.DoubleShot--
	}
	if s.P1Powerup.SpeedBoost > 0 {
		s.P1Powerup.SpeedBoost--
	}
	if s.P2Powerup.DoubleShot > 0 {
		s.P2Powerup.DoubleShot--
	}
	if s.P2Powerup.SpeedBoost > 0 {
		s.P2Powerup.SpeedBoost--
	}
}

func checkWaveClear(s *State) {
	for _, e := range s.Enemies {
		if e.Active {
			return
		}
	}
	s.Wave++
	s.Enemies = SpawnWave(s.Wave)
}

func glyphWidth(g []string) int {
	w := 0
	for _, line := range g {
		if len(line) > w {
			w = len(line)
		}
	}
	return w
}

// GlyphWidth is the exported version for use outside the game package.
func GlyphWidth(g []string) int { return glyphWidth(g) }

// MovePlayer shifts player i by dx cells, clamped to canvas bounds.
func MovePlayer(s *State, playerIdx int, dx float32) {
	if s == nil || playerIdx >= len(s.Players) {
		return
	}
	p := &s.Players[playerIdx]
	p.Pos.X += dx
	if p.Pos.X < 0 {
		p.Pos.X = 0
	}
	maxX := float32(CanvasW - glyphWidth(p.Glyph))
	if p.Pos.X > maxX {
		p.Pos.X = maxX
	}
}
