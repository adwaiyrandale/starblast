# Starblast

Terminal space shooter — Galaga meets Asteroids, two players, one keyboard.

## Requirements

- Go 1.24.4 or later (see `go.mod`)
- Terminal: 80×26 minimum, 256-color recommended

## Build & Run

```bash
git clone https://github.com/adwaiyrandale/starblast.git
cd starblast
go run .
```

Or install from the checkout. The module path in `go.mod`
(`github.com/adwaiy/starblast`) differs from the GitHub clone URL.

```bash
go install .
```

## Controls

| Action | Player 1 | Player 2 |
|--------|----------|----------|
| Move left | ← | A |
| Move right | → | D |
| Fire | Space | F |
| Pause | P | P |
| Quit | Q | Q |

## Scores

Saved to `~/.local/share/starblast/scores.json`.
