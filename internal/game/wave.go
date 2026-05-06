package game

import (
	"math/rand"

	"github.com/charmbracelet/lipgloss"
)

// SpawnWave returns all enemies for the given wave number.
func SpawnWave(wave int) []Entity {
	enemies := make([]Entity, 0)
	enemies = append(enemies, spawnDroneFormation(wave)...)
	if wave >= 2 {
		enemies = append(enemies, spawnAsteroids(wave)...)
	}
	if wave%5 == 0 {
		enemies = append(enemies, spawnBoss(wave))
	}
	return enemies
}

func spawnDroneFormation(wave int) []Entity {
	cols := 8 + wave
	if cols > 14 {
		cols = 14
	}
	rows := 1 + wave/3
	if rows > 4 {
		rows = 4
	}
	speed := float32(0.02) + float32(wave)*0.005

	enemies := make([]Entity, 0, cols*rows)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			kind := KindDrone
			points := 100
			glyph := []string{"▽"}
			color := lipgloss.Color("13")
			if r == 0 && c == cols/2 {
				kind = KindCommander
				points = 300
				glyph = []string{"◈"}
				color = lipgloss.Color("11")
			}
			enemies = append(enemies, Entity{
				Pos:    Vec2{float32(3 + c*6), float32(3 + r*2)},
				Vel:    Vec2{speed, 0},
				Glyph:  glyph,
				Color:  color,
				HP:     1 + r,
				Kind:   kind,
				Active: true,
				Points: points,
			})
		}
	}
	return enemies
}

func spawnAsteroids(wave int) []Entity {
	count := 2 + wave/2
	if count > 8 {
		count = 8
	}
	asteroids := make([]Entity, 0, count)
	for i := 0; i < count; i++ {
		vx := (rand.Float32() - 0.5) * 0.04
		vy := rand.Float32() * 0.03
		asteroids = append(asteroids, Entity{
			Pos:    Vec2{rand.Float32() * float32(CanvasW), 2 + rand.Float32()*8},
			Vel:    Vec2{vx, vy},
			Glyph:  []string{"@@@@@", "@@@@@@@", "@@@@@"},
			Color:  lipgloss.Color("8"),
			HP:     1,
			Kind:   KindAsteroidLarge,
			Active: true,
			Points: 150,
		})
	}
	return asteroids
}

func spawnBoss(wave int) Entity {
	return Entity{
		Pos:    Vec2{float32(CanvasW/2 - 6), 2},
		Vel:    Vec2{0.05, 0},
		Glyph:  []string{"[==========]", "|  BOSS    |", "[==========]"},
		Color:  lipgloss.Color("9"),
		HP:     10 + wave,
		Kind:   KindBoss,
		Active: true,
		Points: 2000,
	}
}
