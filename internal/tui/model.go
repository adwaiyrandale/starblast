package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/adwaiy/starblast/internal/game"
	"github.com/adwaiy/starblast/internal/menu"
	"github.com/adwaiy/starblast/internal/scores"
	"time"
)

type Screen int

const (
	ScreenMenu Screen = iota
	ScreenShipSelect
	ScreenGame
	ScreenPause
	ScreenGameOver
	ScreenLeaderboard
)

type ShipSelectState struct {
	Player    int
	DesignIdx [2]int
	ColorIdx  [2]int
	Done      [2]bool
}

type Model struct {
	screen       Screen
	width        int
	height       int
	gameState    *game.State
	heldKeys     map[game.Input]bool
	nameInput    textinput.Model
	pendingScore int
	scoreStore   *scores.Store
	menu         menu.Model
	shipSel      ShipSelectState
	pendingCoop  bool
}

func NewModel() Model {
	ti := textinput.New()
	ti.Placeholder = "Enter name"
	ti.CharLimit = 10
	ti.Width = 12

	return Model{
		screen:     ScreenMenu,
		heldKeys:   make(map[game.Input]bool),
		nameInput:  ti,
		scoreStore: scores.DefaultStore(),
	}
}

func (m Model) Init() tea.Cmd { return tickCmd() }

func (m *Model) handleMenuSelect() {
	switch m.menu.Selected() {
	case menu.ItemNewGame:
		m.pendingCoop = false
		m.shipSel = ShipSelectState{}
		m.screen = ScreenShipSelect
	case menu.ItemCoop:
		m.pendingCoop = true
		m.shipSel = ShipSelectState{}
		m.screen = ScreenShipSelect
	case menu.ItemLeaderboard:
		m.screen = ScreenLeaderboard
	}
}

func (m *Model) launchFromShipSelect() {
	cfg := game.Config{
		Mode:     game.ModeSolo,
		P1Design: m.shipSel.DesignIdx[0],
		P1Color:  m.shipSel.ColorIdx[0],
	}
	if m.pendingCoop {
		cfg.Mode     = game.ModeCoop
		cfg.P2Design = m.shipSel.DesignIdx[1]
		cfg.P2Color  = m.shipSel.ColorIdx[1]
	}
	gs := game.NewState(cfg)
	m.gameState = &gs
	m.screen = ScreenGame
}

func (m *Model) saveScore() {
	if m.gameState == nil {
		return
	}
	mode := "solo"
	if m.gameState.Config.Mode == game.ModeCoop {
		mode = "coop"
	}
	name := m.nameInput.Value()
	if name == "" {
		name = "ANON"
	}
	entry := scores.ScoreEntry{
		Name:       name,
		Score:      m.pendingScore,
		Wave:       m.gameState.Wave,
		Mode:       mode,
		ShipDesign: m.gameState.Config.P1Design,
		Timestamp:  time.Now(),
	}
	_ = m.scoreStore.Save(entry)
}
