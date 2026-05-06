package tui

import (
	"fmt"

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
	return boxStyle.Render(content)
}
