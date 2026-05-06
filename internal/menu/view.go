package menu

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func Render(m Model) string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11"))
	selStyle   := lipgloss.NewStyle().Foreground(lipgloss.Color("14")).Bold(true)
	normStyle  := lipgloss.NewStyle().Foreground(lipgloss.Color("15"))

	var sb strings.Builder
	sb.WriteString("\n\n")
	sb.WriteString("       " + titleStyle.Render("S T A R B L A S T") + "\n\n")
	for i, label := range Labels {
		if i == m.Cursor {
			sb.WriteString("   >  " + selStyle.Render(label) + "\n")
		} else {
			sb.WriteString("      " + normStyle.Render(label) + "\n")
		}
	}
	sb.WriteString("\n  up/down navigate  Enter select\n")
	return sb.String()
}
