package game

import "github.com/charmbracelet/lipgloss"

type Vec2 struct{ X, Y float32 }

func (v Vec2) Add(o Vec2) Vec2       { return Vec2{v.X + o.X, v.Y + o.Y} }
func (v Vec2) Scale(f float32) Vec2  { return Vec2{v.X * f, v.Y * f} }

type EntityKind int

const (
	KindPlayer EntityKind = iota
	KindDrone
	KindCommander
	KindAsteroidSmall
	KindAsteroidLarge
	KindBoss
	KindBulletPlayer
	KindBulletEnemy
	KindParticle
	KindPowerup
)

type Trait int

const (
	TraitGunner    Trait = iota // Design A: 3-bullet spread
	TraitTwinBlast              // Design B: 2 parallel bullets
	TraitTank                   // Design C: absorbs 1 extra hit
	TraitAce                    // Design D: 2x move speed
	TraitRapidFire              // Design E: 2x fire rate
)

type Entity struct {
	Pos        Vec2
	Vel        Vec2
	Glyph      []string
	Color      lipgloss.Color
	HP         int
	MaxHP      int
	Kind       EntityKind
	Active     bool
	InvFrames  int
	Timer      int
	AnimFrame  int
	ShipDesign int
	Trait      Trait
	Points     int
}

// Bounds returns AABB as minCol, minRow, maxCol, maxRow (exclusive).
func (e Entity) Bounds() (int, int, int, int) {
	col := int(e.Pos.X + 0.5)
	row := int(e.Pos.Y + 0.5)
	w := 0
	for _, line := range e.Glyph {
		if len(line) > w {
			w = len(line)
		}
	}
	h := len(e.Glyph)
	return col, row, col + w, row + h
}
