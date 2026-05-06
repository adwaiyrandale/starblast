package assets

import "testing"

func TestShipsCount(t *testing.T) {
	if len(Ships) != 5 {
		t.Fatalf("expected 5 ship designs, got %d", len(Ships))
	}
}

func TestShipsHaveThreeRows(t *testing.T) {
	for i, s := range Ships {
		if len(s) != 3 {
			t.Fatalf("ship %d: expected 3 rows, got %d", i, len(s))
		}
	}
}

func TestColorsCount(t *testing.T) {
	if len(ShipColors) != 6 {
		t.Fatalf("expected 6 colors, got %d", len(ShipColors))
	}
}
