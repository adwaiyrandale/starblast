package game

import "testing"

func TestVec2Add(t *testing.T) {
	a := Vec2{1, 2}
	b := Vec2{3, 4}
	got := a.Add(b)
	if got.X != 4 || got.Y != 6 {
		t.Fatalf("Add: want {4,6}, got {%v,%v}", got.X, got.Y)
	}
}

func TestVec2Scale(t *testing.T) {
	v := Vec2{2, 3}
	got := v.Scale(2)
	if got.X != 4 || got.Y != 6 {
		t.Fatalf("Scale: want {4,6}, got {%v,%v}", got.X, got.Y)
	}
}

func TestEntityBounds(t *testing.T) {
	e := Entity{
		Pos:   Vec2{10, 5},
		Glyph: []string{"abc", "def"},
	}
	minX, minY, maxX, maxY := e.Bounds()
	if minX != 10 || minY != 5 || maxX != 13 || maxY != 7 {
		t.Fatalf("Bounds: want 10,5,13,7 got %v,%v,%v,%v", minX, minY, maxX, maxY)
	}
}
