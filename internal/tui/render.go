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

func renderGame(s *game.State, tick, termW, termH int) string {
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
	for _, p := range s.Players {
		if !p.Active {
			continue
		}
		color := string(p.Color)
		if p.InvFrames > 0 && (p.InvFrames/3)%2 == 0 {
			color = "9" // flash red on damage
		}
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

	hud := renderHUD(s)
	field := c.render()
	bar := renderStatusBar(s)

	// Center each line horizontally
	leftPad := ""
	if termW > canvasW {
		leftPad = strings.Repeat(" ", (termW-canvasW)/2)
	}

	// Center the block vertically
	totalLines := 2 + canvasH + 1 // hud(2) + field(24) + bar(1) = 27
	topPad := 0
	if termH > totalLines {
		topPad = (termH - totalLines) / 2
	}

	var sb strings.Builder
	for i := 0; i < topPad; i++ {
		sb.WriteByte('\n')
	}

	for _, line := range strings.Split(hud+field+"\n"+bar, "\n") {
		sb.WriteString(leftPad)
		sb.WriteString(line)
		sb.WriteByte('\n')
	}
	return sb.String()
}

func renderHUD(s *game.State) string {
	lives := strings.Repeat("v", s.Lives) + strings.Repeat("o", clamp(3-s.Lives, 0, 3))

	// show tank HP buffer as [HP] alongside lives
	tankHP := ""
	if len(s.Players) > 0 && s.Players[0].MaxHP > 1 {
		tankHP = fmt.Sprintf("[%s]", strings.Repeat("*", s.Players[0].HP)+strings.Repeat(".", s.Players[0].MaxHP-s.Players[0].HP))
	}

	var pu string
	if s.P1Powerup.DoubleShot > 0 {
		pu += " 2x"
	}
	if s.P1Powerup.SpeedBoost > 0 {
		pu += " spd"
	}
	if s.P1Powerup.ShieldActive {
		pu += " shld"
	}
	if s.Config.Mode == game.ModeCoop {
		if s.P2Powerup.DoubleShot > 0 {
			pu += " P2:2x"
		}
		if s.P2Powerup.SpeedBoost > 0 {
			pu += " P2:spd"
		}
		if s.P2Powerup.ShieldActive {
			pu += " P2:shld"
		}
	}

	header := lipgloss.NewStyle().Bold(true).Render(
		fmt.Sprintf(" STARBLAST  SCORE:%6d  WAVE:%02d  LIVES:%s%s%s ",
			s.Score, s.Wave, lives, tankHP, pu),
	)
	sep := strings.Repeat("=", canvasW)
	return header + "\n" + sep + "\n"
}

func renderStatusBar(s *game.State) string {
	var hint string
	if s.Config.Mode == game.ModeCoop {
		hint = " P1: </>  move   Space  fire  |  P2: A/D  move   F  fire  |  P: pause  Q: quit"
	} else {
		hint = " Arrow keys: move   Space: fire   P: pause   Q: quit to menu"
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Render(hint)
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
