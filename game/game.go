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

// StartHP is the player's hit points at the start of a game.
const StartHP = 10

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
	HP      int
	Turn    int
	Depth   int
	Message string

	// Rat is the level's one monster, or nil once it is dead.
	Rat *Point

	// rng is the only source of randomness. The same seed and the same
	// actions always give the same game.
	rng *rand.Rand
}

// New starts a game. The same seed always gives the same dungeon.
func New(seed uint64) *Game {
	rng := rand.New(rand.NewPCG(seed, seed))
	m := Generate(MapWidth, MapHeight, rng)
	g := &Game{
		Seed:    seed,
		Map:     m,
		Player:  m.Rooms[0].Center(),
		HP:      StartHP,
		Depth:   1,
		Message: "Welcome to factoryhack, adventurer!",
		rng:     rng,
	}
	g.placeRat()
	return g
}

// Step applies one action. A move into a wall doesn't take a turn. A move
// onto the stairs takes the player down to a new level. A move into the rat
// attacks it. After any other turn the rat moves. Once the player is
// dead, actions do nothing.
func (g *Game) Step(a Action) {
	if g.HP <= 0 {
		return
	}
	if a == Wait {
		g.Turn++
		g.Message = "You wait."
		g.moveRat()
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
	g.Turn++
	if g.Rat != nil && next == *g.Rat {
		g.Rat = nil
		g.Message = "You kill the rat."
		return
	}
	g.Player = next
	g.Message = ""
	if g.Map.At(next) == Stairs {
		g.descend()
		return
	}
	g.moveRat()
}

// descend builds the next level from the game's rng and puts the player in
// its first room.
func (g *Game) descend() {
	g.Map = Generate(MapWidth, MapHeight, g.rng)
	g.Player = g.Map.Rooms[0].Center()
	g.Depth++
	g.Message = fmt.Sprintf("You descend to depth %d.", g.Depth)
	g.placeRat()
}

// placeRat puts a rat on a random floor tile of a random room other than
// the first, using the game's rng.
func (g *Game) placeRat() {
	rooms := g.Map.Rooms[1:]
	r := rooms[g.rng.IntN(len(rooms))]
	for {
		p := Point{r.X + g.rng.IntN(r.W), r.Y + g.rng.IntN(r.H)}
		if g.Map.At(p) == Floor {
			g.Rat = &p
			return
		}
	}
}

// moveRat takes the rat one step toward the player: diagonally if it can,
// otherwise along the longer axis, then the shorter. It only walks on
// floor, and a step onto the player bites instead.
func (g *Game) moveRat() {
	if g.Rat == nil {
		return
	}
	dx, dy := g.Player.X-g.Rat.X, g.Player.Y-g.Rat.Y
	steps := []Point{{sign(dx), sign(dy)}, {sign(dx), 0}, {0, sign(dy)}}
	if abs(dy) > abs(dx) {
		steps[1], steps[2] = steps[2], steps[1]
	}
	for _, d := range steps {
		if d == (Point{}) || cutsCorner(g.Map, *g.Rat, d) {
			continue
		}
		next := g.Rat.Add(d)
		if next == g.Player {
			g.bite()
			return
		}
		if g.Map.At(next) == Floor {
			*g.Rat = next
			return
		}
	}
}

// bite deals the player 1 damage.
func (g *Game) bite() {
	g.HP--
	if g.HP <= 0 {
		g.HP = 0
		g.Message = "You die."
		return
	}
	g.Message = "The rat bites you."
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// cutsCorner reports whether a diagonal step from p by d would squeeze
// between two walls.
func cutsCorner(m *Map, p, d Point) bool {
	return d.X != 0 && d.Y != 0 &&
		m.At(p.Add(Point{d.X, 0})) == Wall &&
		m.At(p.Add(Point{0, d.Y})) == Wall
}
