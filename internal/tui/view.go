package tui

import (
	"fmt"

	"github.com/adwaiy/starblast/internal/menu"
	"github.com/adwaiy/starblast/internal/scores"
	"github.com/charmbracelet/lipgloss"
)

func (m Model) View() string {
	if m.width > 0 && m.height > 0 && (m.width < canvasW || m.height < canvasH+3) {
		return fmt.Sprintf(
			"\n  Terminal too small: need %dx%d, have %dx%d\n  Please resize.\n",
			canvasW, canvasH+3, m.width, m.height,
		)
	}

	switch m.screen {
	case ScreenMenu:
		return m.centered(menu.Render(m.menu))
	case ScreenShipSelect:
		return m.centered(viewShipSelect(m))
	case ScreenGame:
		if m.gameState != nil {
			return renderGame(m.gameState, m.gameState.TickCount, m.width, m.height)
		}
	case ScreenPause:
		return m.centered(viewPause(m))
	case ScreenGameOver:
		return m.centered(viewGameOver(m))
	case ScreenLeaderboard:
		return m.centered(viewLeaderboard(m))
	}
	return "STARBLAST — loading...\n"
}

// centered places content in the center of the terminal.
func (m Model) centered(content string) string {
	if m.width == 0 || m.height == 0 {
		return content
	}
	return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
}

func viewLeaderboard(m Model) string {
	entries, _ := m.scoreStore.Load()
	board := scores.RenderLeaderboard(entries)
	return "LEADERBOARD\n\n" + board + "\n[N] Menu  [Q] Quit"
}

func viewPause(m Model) string {
	return "PAUSED\n\n[P] Resume  [Q] Quit to Menu"
}
