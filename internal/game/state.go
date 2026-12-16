package game

import (
	"github.com/adwaiy/starblast/internal/assets"
	"github.com/charmbracelet/lipgloss"
)

type Mode int

const (
	ModeSolo Mode = iota
	ModeCoop
)

const (
	CanvasW   = 80
	CanvasH   = 24
	InitLives = 3
)

type Config struct {
	Mode     Mode
	P1Design int
	P1Color  int
	P2Design int
	P2Color  int
}

type PowerupStatus struct {
	DoubleShot   int
	SpeedBoost   int
	ShieldActive bool
}

// Events carries one-tick signals consumed by the TUI layer (sound, shake).
// Cleared at the start of every Tick.
type Events struct {
	PlayerHit   [2]bool
	EnemyKilled bool
	WaveCleared bool
	BulletFired [2]bool
}

type State struct {
	Config    Config
	Players   []Entity
	Enemies   []Entity
	Bullets   []Entity
	Particles []Entity
	Powerups  []Entity

	Score        int
	Wave         int
	Lives        int
	GameOver     bool
	Paused       bool
	TickCount    int
	FireCooldown [2]int    // ticks until each player can fire again
	MoveHold     [2][2]int // [player][0=left,1=right] ticks of held movement remaining

	Events    Events
	P1Powerup PowerupStatus
	P2Powerup PowerupStatus
}

func NewState(cfg Config) State {
	s := State{
		Config: cfg,
		Wave:   1,
		Lives:  InitLives,
	}

	p1 := makePlayer(cfg.P1Design, cfg.P1Color, CanvasW/4, CanvasH-4)
	s.Players = append(s.Players, p1)

	if cfg.Mode == ModeCoop {
		p2 := makePlayer(cfg.P2Design, cfg.P2Color, 3*CanvasW/4, CanvasH-4)
		s.Players = append(s.Players, p2)
	}

	s.Enemies = SpawnWave(1)
	return s
}

func makePlayer(design, colorIdx, col, row int) Entity {
	if colorIdx < 0 || colorIdx >= len(assets.ShipColors) {
		colorIdx = 0
	}
	color := assets.ShipColors[colorIdx].Color
	if design < 0 || design >= len(assets.Ships) {
		design = 0
	}
	hp := 1
	if Trait(design) == TraitTank {
		hp = 2
	}
	return Entity{
		Pos:        Vec2{float32(col), float32(row)},
		Glyph:      assets.Ships[design],
		Color:      lipgloss.Color(color),
		HP:         hp,
		MaxHP:      hp,
		Kind:       KindPlayer,
		Active:     true,
		ShipDesign: design,
		Trait:      Trait(design),
	}
}

func lipglossColor(s string) lipgloss.Color { return lipgloss.Color(s) }
