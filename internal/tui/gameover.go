package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func viewGameOver(m Model) string {
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.DoubleBorder()).
		Padding(1, 4).
		BorderForeground(lipgloss.Color("9"))

	wave := 0
	if m.gameState != nil {
		wave = m.gameState.Wave
	}

	content := fmt.Sprintf(
		"GAME OVER\n\nScore: %d   Wave: %d\n\nEnter your name:\n%s\n\n[Enter] save  [Q] quit",
		m.pendingScore,
		wave,
		m.nameInput.View(),
	)
	box := boxStyle.Render(content)

	lines := strings.Split(box, "\n")
	topPad := (24 - len(lines)) / 2
	if topPad < 0 {
		topPad = 0
	}
	var sb strings.Builder
	for i := 0; i < topPad; i++ {
		sb.WriteByte('\n')
	}
	for _, line := range lines {
		// strip ANSI for width measurement is tricky; just left-pad a fixed amount
		sb.WriteString("          ")
		sb.WriteString(line)
		sb.WriteByte('\n')
	}
	return sb.String()
}
