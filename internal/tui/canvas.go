package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const (
	canvasW = 80
	canvasH = 24
)

type cell struct {
	ch    rune
	color string
}

type canvas struct {
	cells [canvasH][canvasW]cell
}

func newCanvas() *canvas {
	c := &canvas{}
	c.clear()
	return c
}

func (c *canvas) clear() {
	for r := range c.cells {
		for col := range c.cells[r] {
			c.cells[r][col] = cell{ch: ' '}
		}
	}
}

func (c *canvas) set(col, row int, ch rune, color string) {
	if row < 0 || row >= canvasH || col < 0 || col >= canvasW {
		return
	}
	c.cells[row][col] = cell{ch: ch, color: color}
}

func (c *canvas) writeGlyph(col, row int, glyph []string, color string) {
	for dr, line := range glyph {
		for dc, ch := range line {
			c.set(col+dc, row+dr, ch, color)
		}
	}
}

func (c *canvas) render() string {
	var sb strings.Builder
	for r := 0; r < canvasH; r++ {
		for col := 0; col < canvasW; col++ {
			cel := c.cells[r][col]
			s := string(cel.ch)
			if cel.color != "" {
				s = lipgloss.NewStyle().Foreground(lipgloss.Color(cel.color)).Render(s)
			}
			sb.WriteString(s)
		}
		if r < canvasH-1 {
			sb.WriteByte('\n')
		}
	}
	return sb.String()
}
