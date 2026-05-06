package game

import "testing"

func TestWave1HasEnemies(t *testing.T) {
	enemies := SpawnWave(1)
	if len(enemies) == 0 {
		t.Fatal("wave 1 should spawn enemies")
	}
}

func TestWave3HasMoreEnemies(t *testing.T) {
	w1 := SpawnWave(1)
	w3 := SpawnWave(3)
	if len(w3) <= len(w1) {
		t.Fatalf("wave 3 (%d) should have more enemies than wave 1 (%d)", len(w3), len(w1))
	}
}

func TestWave2HasAsteroids(t *testing.T) {
	enemies := SpawnWave(2)
	hasAsteroid := false
	for _, e := range enemies {
		if e.Kind == KindAsteroidLarge || e.Kind == KindAsteroidSmall {
			hasAsteroid = true
			break
		}
	}
	if !hasAsteroid {
		t.Fatal("wave 2+ should include asteroids")
	}
}
