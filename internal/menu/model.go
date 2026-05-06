package menu

type Item int

const (
	ItemNewGame Item = iota
	ItemCoop
	ItemShipSelect
	ItemLeaderboard
	ItemQuit
	itemCount
)

var Labels = [itemCount]string{
	"New Game",
	"2-Player Co-op",
	"Ship Select",
	"Leaderboard",
	"Quit",
}

type Model struct {
	Cursor int
}

func (m *Model) Up() {
	if m.Cursor > 0 {
		m.Cursor--
	}
}

func (m *Model) Down() {
	if m.Cursor < int(itemCount)-1 {
		m.Cursor++
	}
}

func (m Model) Selected() Item { return Item(m.Cursor) }
