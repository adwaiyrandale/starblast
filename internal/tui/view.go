package tui

import (
	"fmt"

	"github.com/adwaiy/starblast/internal/menu"
	"github.com/adwaiy/starblast/internal/scores"
)

func (m Model) View() string {
	if m.width > 0 && m.height > 0 && (m.width < canvasW || m.height < canvasH+2) {
		return fmt.Sprintf(
			"\n  Terminal too small: need %dx%d, have %dx%d\n  Please resize and try again.\n",
			canvasW, canvasH+2, m.width, m.height,
		)
	}

	switch m.screen {
	case ScreenMenu:
		return menu.Render(m.menu)
	case ScreenShipSelect:
		return viewShipSelect(m)
	case ScreenGame:
		if m.gameState != nil {
			return renderGame(m.gameState, m.gameState.TickCount)
		}
	case ScreenPause:
		return viewPause(m)
	case ScreenGameOver:
		return viewGameOver(m)
	case ScreenLeaderboard:
		return viewLeaderboard(m)
	}
	return "STARBLAST — loading...\n"
}

func viewLeaderboard(m Model) string {
	entries, _ := m.scoreStore.Load()
	board := scores.RenderLeaderboard(entries)
	return "\n  LEADERBOARD\n\n" + board + "\n  [N] Menu  [Q] Quit\n"
}

func viewPause(m Model) string {
	return "\n\n         PAUSED\n\n  [P] Resume  [Q] Quit to Menu\n"
}
