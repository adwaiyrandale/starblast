package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/adwaiy/starblast/internal/game"
	"github.com/adwaiy/starblast/internal/menu"
)

type tickMsg struct{}

func tickCmd() tea.Cmd {
	return tea.Tick(60*time.Millisecond, func(time.Time) tea.Msg { return tickMsg{} })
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

		if m.screen == ScreenPause {
			switch key {
			case "p":
				m.gameState.Paused = false
				m.screen = ScreenGame
			case "q":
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
			case "q":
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
			case "q":
				return m, tea.Quit
			case "n":
				m.screen = ScreenMenu
			}
			return m, nil
		}

		if m.screen == ScreenGame {
			m.handleGameKey(key)
		}

	case tickMsg:
		if m.screen == ScreenGame && m.gameState != nil {
			game.Tick(m.gameState, m.heldKeys, 1.0)
			m.heldKeys[game.P1Fire] = false
			m.heldKeys[game.P2Fire] = false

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

const moveStep float32 = 2.0 // cells per key press

func (m *Model) handleGameKey(key string) {
	switch key {
	case "left":
		game.MovePlayer(m.gameState, 0, -moveStep)
	case "right":
		game.MovePlayer(m.gameState, 0, moveStep)
	case " ":
		m.heldKeys[game.P1Fire] = true
	case "a":
		game.MovePlayer(m.gameState, 1, -moveStep)
	case "d":
		game.MovePlayer(m.gameState, 1, moveStep)
	case "f":
		m.heldKeys[game.P2Fire] = true
	case "p":
		if m.gameState != nil {
			m.gameState.Paused = !m.gameState.Paused
			if m.gameState.Paused {
				m.screen = ScreenPause
			} else {
				m.screen = ScreenGame
			}
		}
	}
}
