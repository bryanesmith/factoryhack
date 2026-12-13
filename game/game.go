// Package game holds the game state and rules. It has no terminal code, so
// tests can drive it with Step and check the result.
package game

import (
	"fmt"
	"math/rand/v2"
)

// Map size, in tiles.
const (
	MapWidth  = 80
	MapHeight = 21
)

// Action is one player command.
type Action int

const (
	None Action = iota
	MoveN
	MoveS
	MoveE
	MoveW
	MoveNE
	MoveNW
	MoveSE
	MoveSW
	Wait
)

var moves = map[Action]Point{
	MoveN:  {0, -1},
	MoveS:  {0, 1},
	MoveE:  {1, 0},
	MoveW:  {-1, 0},
	MoveNE: {1, -1},
	MoveNW: {-1, -1},
	MoveSE: {1, 1},
	MoveSW: {-1, 1},
}

// Game is the whole game state.
type Game struct {
	Seed    uint64
	Map     *Map
	Player  Point
	Turn    int
	Depth   int
	Message string

	// rng is the only source of randomness. The same seed and the same
	// actions always give the same game.
	rng *rand.Rand
}

// New starts a game. The same seed always gives the same dungeon.
func New(seed uint64) *Game {
	rng := rand.New(rand.NewPCG(seed, seed))
	m := Generate(MapWidth, MapHeight, rng)
	return &Game{
		Seed:    seed,
		Map:     m,
		Player:  m.Rooms[0].Center(),
		Depth:   1,
		Message: "Welcome to factoryhack, adventurer!",
		rng:     rng,
	}
}

// Step applies one action. A move into a wall doesn't take a turn. A move
// onto the stairs takes the player down to a new level.
func (g *Game) Step(a Action) {
	if a == Wait {
		g.Turn++
		g.Message = "You wait."
		return
	}
	d, ok := moves[a]
	if !ok {
		return
	}
	next := g.Player.Add(d)
	if g.Map.At(next) == Wall || cutsCorner(g.Map, g.Player, d) {
		g.Message = "You bump into a wall."
		return
	}
	g.Player = next
	g.Turn++
	g.Message = ""
	if g.Map.At(next) == Stairs {
		g.descend()
	}
}

// descend builds the next level from the game's rng and puts the player in
// its first room.
func (g *Game) descend() {
	g.Map = Generate(MapWidth, MapHeight, g.rng)
	g.Player = g.Map.Rooms[0].Center()
	g.Depth++
	g.Message = fmt.Sprintf("You descend to depth %d.", g.Depth)
}

// cutsCorner reports whether a diagonal step from p by d would squeeze
// between two walls.
func cutsCorner(m *Map, p, d Point) bool {
	return d.X != 0 && d.Y != 0 &&
		m.At(p.Add(Point{d.X, 0})) == Wall &&
		m.At(p.Add(Point{0, d.Y})) == Wall
}
