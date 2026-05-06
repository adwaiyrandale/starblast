package game

import "testing"

func TestAABBOverlap(t *testing.T) {
	a := Entity{Pos: Vec2{5, 5}, Glyph: []string{"AB"}}
	b := Entity{Pos: Vec2{6, 5}, Glyph: []string{"X"}}
	if !overlaps(a, b) {
		t.Fatal("expected overlap")
	}
}

func TestAABBNoOverlap(t *testing.T) {
	a := Entity{Pos: Vec2{5, 5}, Glyph: []string{"AB"}}
	b := Entity{Pos: Vec2{10, 5}, Glyph: []string{"X"}}
	if overlaps(a, b) {
		t.Fatal("expected no overlap")
	}
}
