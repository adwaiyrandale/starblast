package scores

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

func RenderLeaderboard(entries []ScoreEntry) string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11"))
	rowStyle   := lipgloss.NewStyle().Foreground(lipgloss.Color("15"))
	dimStyle   := lipgloss.NewStyle().Foreground(lipgloss.Color("8"))

	var sb strings.Builder
	sb.WriteString(titleStyle.Render("  # NAME        SCORE  WAVE  MODE"))
	sb.WriteByte('\n')
	sb.WriteString(strings.Repeat("-", 36))
	sb.WriteByte('\n')

	top := TopN(entries, 10)
	for i, e := range top {
		name := e.Name
		if len(name) > 10 {
			name = name[:10]
		}
		line := fmt.Sprintf("%3d %-10s %6d  %4d  %s",
			i+1, name, e.Score, e.Wave, e.Mode)
		if i < 3 {
			sb.WriteString(rowStyle.Render(line))
		} else {
			sb.WriteString(dimStyle.Render(line))
		}
		sb.WriteByte('\n')
	}

	if len(top) == 0 {
		sb.WriteString(dimStyle.Render("  No scores yet. Play a game!"))
		sb.WriteByte('\n')
	}
	return sb.String()
}
