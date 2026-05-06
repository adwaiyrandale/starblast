package tui

import (
	"fmt"
	"strings"

	"github.com/adwaiy/starblast/internal/assets"
	"github.com/charmbracelet/lipgloss"
)

func viewShipSelect(m Model) string {
	traitStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Bold(true)
	descStyle  := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	hintStyle  := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	dimStyle   := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))

	var sb strings.Builder
	sb.WriteString("SHIP SELECT\n\n")

	maxPlayers := 1
	if m.pendingCoop {
		maxPlayers = 2
	}

	for p := 0; p < maxPlayers; p++ {
		designIdx := m.shipSel.DesignIdx[p]
		colorIdx  := m.shipSel.ColorIdx[p]
		hull      := assets.Ships[designIdx]
		color     := assets.ShipColors[colorIdx]
		meta      := assets.ShipMetas[designIdx]

		previewStyle := lipgloss.NewStyle().Foreground(color.Color)

		sb.WriteString(fmt.Sprintf("Player %d\n", p+1))
		for _, line := range hull {
			sb.WriteString("  " + previewStyle.Render(line) + "\n")
		}
		sb.WriteString("  " + traitStyle.Render(meta.Name) + "  " + descStyle.Render(meta.Desc) + "\n")
		sb.WriteString(fmt.Sprintf("  Color: %s\n", previewStyle.Render(color.Name)))

		if m.shipSel.Done[p] {
			sb.WriteString("  " + dimStyle.Render("[confirmed]") + "\n")
		} else if m.shipSel.Player == p {
			sb.WriteString("  " + hintStyle.Render("[</>] hull   [^/v] color   [Enter] confirm   [Q] back") + "\n")
		}
		sb.WriteByte('\n')
	}
	return sb.String()
}
