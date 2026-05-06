package tui

import (
	"fmt"
	"strings"

	"github.com/adwaiy/starblast/internal/assets"
	"github.com/charmbracelet/lipgloss"
)

func viewShipSelect(m Model) string {
	var sb strings.Builder
	sb.WriteString("\n  SHIP SELECT\n\n")

	maxPlayers := 1
	if m.pendingCoop {
		maxPlayers = 2
	}

	for p := 0; p < maxPlayers; p++ {
		designIdx := m.shipSel.DesignIdx[p]
		colorIdx  := m.shipSel.ColorIdx[p]
		hull      := assets.Ships[designIdx]
		color     := assets.ShipColors[colorIdx]

		previewStyle := lipgloss.NewStyle().Foreground(color.Color)
		sb.WriteString(fmt.Sprintf("  Player %d  Hull: %d/5  Color: %s\n", p+1, designIdx+1, color.Name))
		for _, line := range hull {
			sb.WriteString("    " + previewStyle.Render(line) + "\n")
		}
		if m.shipSel.Done[p] {
			sb.WriteString("    [confirmed]\n")
		} else if m.shipSel.Player == p {
			sb.WriteString("    [</>] hull  [^/v] color  [Enter] confirm  [Q] back\n")
		}
		sb.WriteByte('\n')
	}

	return sb.String()
}
