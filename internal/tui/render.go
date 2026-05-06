package tui

import (
	"fmt"
	"strings"

	"github.com/adwaiy/starblast/internal/game"
	"github.com/charmbracelet/lipgloss"
)

var starPositions = generateStars(42)

func generateStars(seed int) [][2]int {
	stars := make([][2]int, 20)
	x := seed
	for i := range stars {
		x = (x*1664525 + 1013904223) & 0x7fffffff
		stars[i] = [2]int{x % canvasW, 2 + (x/canvasW)%(canvasH-4)}
	}
	return stars
}

func renderGame(s *game.State, tick int) string {
	c := newCanvas()

	// 1. Background stars
	for _, pos := range starPositions {
		ch := '.'
		if (tick/30+pos[0])%3 == 0 {
			ch = '*'
		}
		c.set(pos[0], pos[1], ch, "")
	}

	// 2. Asteroids
	for _, e := range s.Enemies {
		if !e.Active {
			continue
		}
		if e.Kind == game.KindAsteroidSmall || e.Kind == game.KindAsteroidLarge {
			c.writeGlyph(int(e.Pos.X), int(e.Pos.Y), e.Glyph, string(e.Color))
		}
	}

	// 3. Enemies
	for _, e := range s.Enemies {
		if !e.Active {
			continue
		}
		if e.Kind == game.KindDrone || e.Kind == game.KindCommander || e.Kind == game.KindBoss {
			c.writeGlyph(int(e.Pos.X), int(e.Pos.Y), e.Glyph, string(e.Color))
		}
	}

	// 4. Power-ups
	for _, pu := range s.Powerups {
		if pu.Active {
			c.writeGlyph(int(pu.Pos.X), int(pu.Pos.Y), pu.Glyph, string(pu.Color))
		}
	}

	// 5. Players
	for i, p := range s.Players {
		if !p.Active {
			continue
		}
		color := string(p.Color)
		if p.InvFrames > 0 && (p.InvFrames/3)%2 == 0 {
			color = "9"
		}
		_ = i
		c.writeGlyph(int(p.Pos.X), int(p.Pos.Y), p.Glyph, color)
	}

	// 6. Bullets
	for _, b := range s.Bullets {
		if !b.Active {
			continue
		}
		color := "15"
		if b.Kind == game.KindBulletEnemy {
			color = "9"
		}
		c.set(int(b.Pos.X), int(b.Pos.Y), '|', color)
	}

	// 7. Particles / explosions
	frames := []rune{'.', '+', '*', '+'}
	for _, p := range s.Particles {
		if !p.Active {
			continue
		}
		f := p.AnimFrame % len(frames)
		c.set(int(p.Pos.X), int(p.Pos.Y), frames[f], "11")
	}

	return renderHUD(s) + c.render()
}

func renderHUD(s *game.State) string {
	lives := strings.Repeat("v", s.Lives) + strings.Repeat("o", clamp(3-s.Lives, 0, 3))

	var pu1, pu2 string
	if s.P1Powerup.DoubleShot > 0 {
		pu1 += "2x"
	}
	if s.P1Powerup.SpeedBoost > 0 {
		pu1 += "spd"
	}
	if s.P1Powerup.ShieldActive {
		pu1 += "shld"
	}
	if s.Config.Mode == game.ModeCoop {
		if s.P2Powerup.DoubleShot > 0 {
			pu2 += " P2:2x"
		}
		if s.P2Powerup.SpeedBoost > 0 {
			pu2 += "spd"
		}
		if s.P2Powerup.ShieldActive {
			pu2 += "shld"
		}
	}

	p1info := ""
	if pu1 != "" {
		p1info = " [" + pu1 + "]"
	}

	header := lipgloss.NewStyle().Bold(true).Render(
		fmt.Sprintf(" STARBLAST  SCORE:%6d  WAVE:%02d  %s%s%s ",
			s.Score, s.Wave, lives, p1info, pu2),
	)
	sep := strings.Repeat("=", canvasW)
	return header + "\n" + sep + "\n"
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
