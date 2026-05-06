package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/adwaiy/starblast/internal/game"
	"github.com/adwaiy/starblast/internal/menu"
)

const (
	tickMs  = 33             // ~30 FPS
	tickDt  = tickMs / 60.0 // normalised dt for physics (baseline = 60ms)
	moveStep float32 = 2.0
)

type tickMsg struct{}

func tickCmd() tea.Cmd {
	return tea.Tick(tickMs*time.Millisecond, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height

	case tea.KeyMsg:
		key := msg.String()
		if key == "ctrl+c" {
			return m, tea.Quit
		}

		if m.screen == ScreenMenu {
			switch key {
			case "up":
				m.menu.Up()
			case "down":
				m.menu.Down()
			case "enter":
				if m.menu.Selected() == menu.ItemQuit {
					return m, tea.Quit
				}
				m.handleMenuSelect()
			case "q":
				return m, tea.Quit
			}
			return m, nil
		}

		if m.screen == ScreenShipSelect {
			p := m.shipSel.Player
			switch key {
			case "left":
				m.shipSel.DesignIdx[p] = (m.shipSel.DesignIdx[p] - 1 + 5) % 5
			case "right":
				m.shipSel.DesignIdx[p] = (m.shipSel.DesignIdx[p] + 1) % 5
			case "up":
				m.shipSel.ColorIdx[p] = (m.shipSel.ColorIdx[p] - 1 + 6) % 6
			case "down":
				m.shipSel.ColorIdx[p] = (m.shipSel.ColorIdx[p] + 1) % 6
			case "enter":
				m.shipSel.Done[p] = true
				if p == 0 && m.pendingCoop {
					m.shipSel.Player = 1
				} else {
					m.launchFromShipSelect()
				}
			case "q", "esc":
				m.screen = ScreenMenu
			}
			return m, nil
		}

		if m.screen == ScreenGame {
			switch key {
			case "left":
				game.MovePlayer(m.gameState, 0, -moveStep)
			case "right":
				game.MovePlayer(m.gameState, 0, moveStep)
			case " ":
				game.FirePlayer(m.gameState, 0)
			case "a":
				game.MovePlayer(m.gameState, 1, -moveStep)
			case "d":
				game.MovePlayer(m.gameState, 1, moveStep)
			case "f":
				game.FirePlayer(m.gameState, 1)
			case "p", "P":
				if m.gameState != nil {
					m.gameState.Paused = true
					m.screen = ScreenPause
				}
			case "q", "Q":
				m.screen = ScreenMenu
				m.gameState = nil
			}
			return m, nil
		}

		if m.screen == ScreenPause {
			switch key {
			case "p", "P":
				if m.gameState != nil {
					m.gameState.Paused = false
				}
				m.screen = ScreenGame
			case "q", "Q":
				m.screen = ScreenMenu
				m.gameState = nil
			}
			return m, nil
		}

		if m.screen == ScreenGameOver {
			switch key {
			case "enter":
				m.saveScore()
				m.screen = ScreenLeaderboard
			case "q", "Q":
				return m, tea.Quit
			default:
				var cmd tea.Cmd
				m.nameInput, cmd = m.nameInput.Update(msg)
				return m, cmd
			}
			return m, nil
		}

		if m.screen == ScreenLeaderboard {
			switch key {
			case "q", "Q":
				return m, tea.Quit
			case "n", "N":
				m.screen = ScreenMenu
			}
			return m, nil
		}

	case tickMsg:
		if m.screen == ScreenGame && m.gameState != nil {
			game.Tick(m.gameState, tickDt)

			if m.gameState.GameOver {
				m.screen = ScreenGameOver
				m.pendingScore = m.gameState.Score
				m.nameInput.SetValue("")
				m.nameInput.Focus()
			}
		}
		return m, tickCmd()
	}

	return m, nil
}
