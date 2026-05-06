package tui

import "testing"

func TestCanvasDimensions(t *testing.T) {
	c := newCanvas()
	if len(c.cells) != canvasH {
		t.Fatalf("rows: want %d, got %d", canvasH, len(c.cells))
	}
	if len(c.cells[0]) != canvasW {
		t.Fatalf("cols: want %d, got %d", canvasW, len(c.cells[0]))
	}
}

func TestCanvasSet(t *testing.T) {
	c := newCanvas()
	c.set(5, 3, '@', "9")
	if c.cells[3][5].ch != '@' {
		t.Fatalf("want '@', got '%c'", c.cells[3][5].ch)
	}
	if c.cells[3][5].color != "9" {
		t.Fatalf("want color '9', got '%s'", c.cells[3][5].color)
	}
}

func TestCanvasClear(t *testing.T) {
	c := newCanvas()
	c.set(0, 0, 'X', "9")
	c.clear()
	if c.cells[0][0].ch != ' ' {
		t.Fatalf("after clear, want ' ', got '%c'", c.cells[0][0].ch)
	}
}

func TestWriteGlyph(t *testing.T) {
	c := newCanvas()
	c.writeGlyph(2, 1, []string{"AB", "CD"}, "9")
	if c.cells[1][2].ch != 'A' {
		t.Fatalf("want 'A' at (2,1), got '%c'", c.cells[1][2].ch)
	}
	if c.cells[2][3].ch != 'D' {
		t.Fatalf("want 'D' at (3,2), got '%c'", c.cells[2][3].ch)
	}
}
