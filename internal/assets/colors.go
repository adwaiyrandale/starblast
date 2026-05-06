package assets

import "github.com/charmbracelet/lipgloss"

type NamedColor struct {
	Name  string
	Color lipgloss.Color
}

var ShipColors = []NamedColor{
	{"Red",     lipgloss.Color("9")},
	{"Green",   lipgloss.Color("10")},
	{"Cyan",    lipgloss.Color("14")},
	{"Yellow",  lipgloss.Color("11")},
	{"Magenta", lipgloss.Color("13")},
	{"White",   lipgloss.Color("15")},
}
