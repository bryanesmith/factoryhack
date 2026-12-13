# factoryhack

A small roguelike dungeon crawler for the terminal, written in Go.

## Play

```sh
go run .            # random dungeon
go run . -seed 42   # the same dungeon every time
```

| Key | Action |
|---|---|
| Arrows or `h` `j` `k` `l` | Move west, south, north, east |
| `y` `u` `b` `n` | Move diagonally (NW, NE, SW, SE) |
| `.` | Wait a turn |
| `q` or Esc | Quit |

## Develop

```sh
gofmt -l .
go vet ./...
go test -race ./...
```

Rules:
- Game logic lives in `game/` and has no terminal code. `main.go` only
  draws and reads keys.
- All randomness comes from the game's seeded `rng`, never from the global
  source, so a seed always gives the same game.
- Every change comes with tests that drive the game through `Step`.
