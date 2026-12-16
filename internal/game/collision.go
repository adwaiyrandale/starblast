package game

import "math/rand"

func overlaps(a, b Entity) bool {
	ax1, ay1, ax2, ay2 := a.Bounds()
	bx1, by1, bx2, by2 := b.Bounds()
	return ax1 < bx2 && ax2 > bx1 && ay1 < by2 && ay2 > by1
}

// ResolveCollisions checks bullet-enemy, bullet-player, and enemy-player hits.
func ResolveCollisions(s *State) {
	for bi := range s.Bullets {
		b := &s.Bullets[bi]
		if !b.Active || b.Kind != KindBulletPlayer {
			continue
		}
		for ei := range s.Enemies {
			e := &s.Enemies[ei]
			if !e.Active {
				continue
			}
			if overlaps(*b, *e) {
				b.Active = false
				e.HP--
				if e.HP <= 0 {
					s.Score += e.Points
					spawnParticles(s, e.Pos)
					maybeSplitAsteroid(s, e)
					maybeDropPowerup(s, e.Pos)
					e.Active = false
					s.Events.EnemyKilled = true
				}
				break
			}
		}
	}

	for ei := range s.Enemies {
		e := &s.Enemies[ei]
		if !e.Active {
			continue
		}
		for pi := range s.Players {
			p := &s.Players[pi]
			if !p.Active || p.InvFrames > 0 {
				continue
			}
			shielded := (pi == 0 && s.P1Powerup.ShieldActive) ||
				(pi == 1 && s.P2Powerup.ShieldActive)
			if overlaps(*e, *p) {
				if shielded {
					if pi == 0 {
						s.P1Powerup.ShieldActive = false
					} else {
						s.P2Powerup.ShieldActive = false
					}
					p.InvFrames = 60
				} else {
					p.HP--
					p.InvFrames = 90
					s.Events.PlayerHit[pi] = true
					if p.HP <= 0 {
						s.Lives--
						p.HP = p.MaxHP
						if s.Lives <= 0 {
							s.GameOver = true
						}
					}
				}
			}
		}
	}
}

// ResolvePlayerPowerups checks if any player walked over a power-up.
func ResolvePlayerPowerups(s *State) {
	for pui := range s.Powerups {
		pu := &s.Powerups[pui]
		if !pu.Active {
			continue
		}
		for pi := range s.Players {
			p := &s.Players[pi]
			if !p.Active {
				continue
			}
			if overlaps(*pu, *p) {
				pu.Active = false
				applyPowerup(s, pi, pu.Timer)
			}
		}
	}
}

func applyPowerup(s *State, playerIdx, kind int) {
	const (
		puDoubleShot = 0
		puSpeedBoost = 1
		puShield     = 2
	)
	target := &s.P1Powerup
	if playerIdx == 1 {
		target = &s.P2Powerup
	}
	switch kind % 3 {
	case puDoubleShot:
		target.DoubleShot = 160
	case puSpeedBoost:
		target.SpeedBoost = 130
	case puShield:
		target.ShieldActive = true
	}
}

func spawnParticles(s *State, pos Vec2) {
	for i := 0; i < 4; i++ {
		s.Particles = append(s.Particles, Entity{
			Pos:    Vec2{pos.X + float32(i-1), pos.Y},
			Kind:   KindParticle,
			Active: true,
			Timer:  8,
		})
	}
}

func maybeSplitAsteroid(s *State, e *Entity) {
	if e.Kind != KindAsteroidLarge {
		return
	}
	for i := 0; i < 2; i++ {
		small := Entity{
			Pos:    Vec2{e.Pos.X + float32(i*2), e.Pos.Y},
			Vel:    Vec2{(rand.Float32() - 0.5) * 0.05, rand.Float32() * 0.03},
			Glyph:  []string{"@@@", "@@@"},
			Color:  e.Color,
			HP:     1,
			Kind:   KindAsteroidSmall,
			Active: true,
			Points: 50,
		}
		s.Enemies = append(s.Enemies, small)
	}
}

func maybeDropPowerup(s *State, pos Vec2) {
	if rand.Intn(10) != 0 {
		return
	}
	kinds := []struct {
		glyph string
		color string
		kind  int
	}{
		{"*", "11", 0}, // double shot (★ can be wide; use * for AABB safety)
		{"!", "14", 1}, // speed boost
		{"O", "10", 2}, // shield
	}
	k := kinds[rand.Intn(len(kinds))]
	s.Powerups = append(s.Powerups, Entity{
		Pos:    pos,
		Vel:    Vec2{0, 0.02},
		Glyph:  []string{k.glyph},
		Color:  lipglossColor(k.color),
		Kind:   KindPowerup,
		Active: true,
		Timer:  k.kind,
	})
}
