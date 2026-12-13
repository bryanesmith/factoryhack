package game

import (
	"slices"
	"strings"
	"testing"
)

// mapFrom builds a map from rows of '#' (wall), '.' (floor) and '>'
// (stairs).
func mapFrom(rows ...string) *Map {
	m := NewMap(len(rows[0]), len(rows))
	for y, row := range rows {
		for x, c := range row {
			switch c {
			case '.':
				m.Set(Point{x, y}, Floor)
			case '>':
				m.Set(Point{x, y}, Stairs)
			}
		}
	}
	return m
}

func TestSameSeedSameDungeon(t *testing.T) {
	a, b := New(42), New(42)
	if !slices.Equal(a.Map.tiles, b.Map.tiles) || a.Player != b.Player {
		t.Fatal("two games with seed 42 differ")
	}
}

func TestDifferentSeedsDiffer(t *testing.T) {
	if slices.Equal(New(1).Map.tiles, New(2).Map.tiles) {
		t.Fatal("seeds 1 and 2 gave the same map")
	}
}

func TestGreeting(t *testing.T) {
	if got, want := New(1).Message, "Welcome to factoryhack, adventurer!"; got != want {
		t.Fatalf("greeting %q, want %q", got, want)
	}
}

func TestGeneratedDungeons(t *testing.T) {
	for seed := range uint64(200) {
		g := New(seed)
		m := g.Map
		if len(m.Rooms) < 2 {
			t.Errorf("seed %d: %d rooms, want at least 2", seed, len(m.Rooms))
		}
		if m.At(g.Player) != Floor {
			t.Errorf("seed %d: player starts on a wall", seed)
		}
		for x := range m.W {
			if m.At(Point{x, 0}) != Wall || m.At(Point{x, m.H - 1}) != Wall {
				t.Fatalf("seed %d: top or bottom border has floor", seed)
			}
		}
		for y := range m.H {
			if m.At(Point{0, y}) != Wall || m.At(Point{m.W - 1, y}) != Wall {
				t.Fatalf("seed %d: left or right border has floor", seed)
			}
		}
		if n, total := reachable(m, g.Player), count(m, Floor)+count(m, Stairs); n != total {
			t.Errorf("seed %d: %d of %d open tiles reachable", seed, n, total)
		}
	}
}

func TestMoveOntoFloor(t *testing.T) {
	g := &Game{Map: mapFrom(
		"#####",
		"#...#",
		"#####",
	), Player: Point{1, 1}, HP: StartHP}
	g.Step(MoveE)
	if g.Player != (Point{2, 1}) || g.Turn != 1 {
		t.Fatalf("player %v turn %d, want {2 1} turn 1", g.Player, g.Turn)
	}
}

func TestMoveIntoWall(t *testing.T) {
	g := &Game{Map: mapFrom(
		"###",
		"#.#",
		"###",
	), Player: Point{1, 1}, HP: StartHP}
	for a := range moves {
		g.Step(a)
	}
	if g.Player != (Point{1, 1}) || g.Turn != 0 {
		t.Fatalf("player %v turn %d, want {1 1} turn 0", g.Player, g.Turn)
	}
	if !strings.Contains(g.Message, "wall") {
		t.Fatalf("message %q, want a wall bump", g.Message)
	}
}

func TestWait(t *testing.T) {
	g := &Game{Map: mapFrom(
		"#####",
		"#...#",
		"#####",
	), Player: Point{1, 1}, HP: StartHP}
	g.Step(Wait)
	if g.Player != (Point{1, 1}) || g.Turn != 1 {
		t.Fatalf("player %v turn %d, want {1 1} turn 1", g.Player, g.Turn)
	}
	if g.Message != "You wait." {
		t.Fatalf("message %q, want %q", g.Message, "You wait.")
	}
}

func TestDiagonalMove(t *testing.T) {
	g := &Game{Map: mapFrom(
		"####",
		"#..#",
		"#..#",
		"####",
	), Player: Point{1, 1}, HP: StartHP}
	g.Step(MoveSE)
	if g.Player != (Point{2, 2}) {
		t.Fatalf("player %v, want {2 2}", g.Player)
	}
}

func TestDiagonalCutsCornerBlocked(t *testing.T) {
	g := &Game{Map: mapFrom(
		"#####",
		"##.##",
		"#.###",
		"#####",
	), Player: Point{1, 2}, HP: StartHP}
	g.Step(MoveNE)
	if g.Player != (Point{1, 2}) || g.Turn != 0 {
		t.Fatalf("player %v turn %d, want {1 2} turn 0", g.Player, g.Turn)
	}
	if g.Message != "You bump into a wall." {
		t.Fatalf("message %q, want a wall bump", g.Message)
	}
}

func TestDiagonalPastOneFloorAllowed(t *testing.T) {
	g := &Game{Map: mapFrom(
		"#####",
		"##.##",
		"#..##",
		"#####",
	), Player: Point{1, 2}, HP: StartHP}
	g.Step(MoveNE)
	if g.Player != (Point{2, 1}) || g.Turn != 1 {
		t.Fatalf("player %v turn %d, want {2 1} turn 1", g.Player, g.Turn)
	}
}

func TestStairsInLastRoom(t *testing.T) {
	for seed := range uint64(200) {
		g := New(seed)
		m := g.Map
		stairs := m.Rooms[len(m.Rooms)-1].Center()
		if m.At(stairs) != Stairs || count(m, Stairs) != 1 {
			t.Errorf("seed %d: want one stairs tile at %v", seed, stairs)
		}
		if _, ok := pathTo(m, g.Player, stairs); !ok {
			t.Errorf("seed %d: stairs at %v not reachable from %v", seed, stairs, g.Player)
		}
	}
}

func TestNewGameStartsAtDepthOne(t *testing.T) {
	if d := New(1).Depth; d != 1 {
		t.Fatalf("depth %d, want 1", d)
	}
}

func TestDescend(t *testing.T) {
	g := New(1)
	g.Map = mapFrom(
		"#####",
		"#.>.#",
		"#####",
	)
	g.Player = Point{1, 1}
	g.Rat = nil
	g.Step(MoveE)
	if g.Depth != 2 || g.Turn != 1 {
		t.Fatalf("depth %d turn %d, want depth 2 turn 1", g.Depth, g.Turn)
	}
	if g.Map.W != MapWidth || g.Map.H != MapHeight {
		t.Fatalf("map is %dx%d, want a new %dx%d level", g.Map.W, g.Map.H, MapWidth, MapHeight)
	}
	if want := g.Map.Rooms[0].Center(); g.Player != want {
		t.Fatalf("player %v, want %v in the first room", g.Player, want)
	}
	if want := "You descend to depth 2."; g.Message != want {
		t.Fatalf("message %q, want %q", g.Message, want)
	}
}

func TestSameSeedSameLevels(t *testing.T) {
	a, b := New(7), New(7)
	for depth := 2; depth <= 4; depth++ {
		// Hunt down the rat, then take the stairs. Replan every step
		// because the rat moves.
		for steps := 0; a.Depth < depth; steps++ {
			if steps > 1000 || a.HP <= 0 {
				t.Fatalf("depth %d: stuck after %d steps with %d HP", a.Depth, steps, a.HP)
			}
			goal := a.Map.Rooms[len(a.Map.Rooms)-1].Center()
			if a.Rat != nil {
				goal = *a.Rat
			}
			path, ok := pathTo(a.Map, a.Player, goal)
			if !ok {
				t.Fatalf("depth %d: no path to %v", a.Depth, goal)
			}
			a.Step(path[0])
			b.Step(path[0])
		}
		if a.Depth != depth || b.Depth != depth {
			t.Fatalf("depths %d and %d, want %d", a.Depth, b.Depth, depth)
		}
		if !slices.Equal(a.Map.tiles, b.Map.tiles) || a.Player != b.Player || a.Turn != b.Turn ||
			a.HP != b.HP || *a.Rat != *b.Rat {
			t.Fatalf("depth %d: two games with seed 7 differ", depth)
		}
	}
}

func TestNewGameStartsWithFullHP(t *testing.T) {
	if hp := New(1).HP; hp != 10 {
		t.Fatalf("HP %d, want 10", hp)
	}
}

func TestRatPlacedOutsideFirstRoom(t *testing.T) {
	for seed := range uint64(200) {
		g := New(seed)
		m := g.Map
		if g.Rat == nil {
			t.Fatalf("seed %d: no rat", seed)
		}
		if m.At(*g.Rat) != Floor {
			t.Errorf("seed %d: rat at %v is not on floor", seed, *g.Rat)
		}
		if inRect(m.Rooms[0], *g.Rat) {
			t.Errorf("seed %d: rat at %v is in the first room", seed, *g.Rat)
		}
		if !slices.ContainsFunc(m.Rooms[1:], func(r Rect) bool { return inRect(r, *g.Rat) }) {
			t.Errorf("seed %d: rat at %v is not in a room", seed, *g.Rat)
		}
	}
}

func TestSameSeedSameRat(t *testing.T) {
	a, b := New(42), New(42)
	if *a.Rat != *b.Rat {
		t.Fatalf("rats at %v and %v, want the same", *a.Rat, *b.Rat)
	}
}

func TestRatMovesTowardPlayer(t *testing.T) {
	g := &Game{Map: mapFrom(
		"#######",
		"#.....#",
		"#.....#",
		"#######",
	), Player: Point{1, 1}, HP: StartHP, Rat: &Point{5, 2}}
	g.Step(Wait)
	if *g.Rat != (Point{4, 1}) {
		t.Fatalf("rat %v after wait, want {4 1}", *g.Rat)
	}
	g.Step(MoveS)
	if *g.Rat != (Point{3, 2}) {
		t.Fatalf("rat %v after move, want {3 2}", *g.Rat)
	}
	if g.HP != StartHP {
		t.Fatalf("HP %d, want %d", g.HP, StartHP)
	}
}

func TestRatStaysOffWalls(t *testing.T) {
	g := &Game{Map: mapFrom(
		"#####",
		"#.#.#",
		"#####",
	), Player: Point{1, 1}, HP: StartHP, Rat: &Point{3, 1}}
	g.Step(Wait)
	if *g.Rat != (Point{3, 1}) {
		t.Fatalf("rat %v, want it to stay at {3 1}", *g.Rat)
	}
}

func TestBumpIntoWallRatWaits(t *testing.T) {
	g := &Game{Map: mapFrom(
		"#######",
		"#.....#",
		"#######",
	), Player: Point{1, 1}, HP: StartHP, Rat: &Point{5, 1}}
	g.Step(MoveN)
	if *g.Rat != (Point{5, 1}) {
		t.Fatalf("rat %v, want it to stay at {5 1}", *g.Rat)
	}
}

func TestKillRat(t *testing.T) {
	g := &Game{Map: mapFrom(
		"#####",
		"#...#",
		"#####",
	), Player: Point{1, 1}, HP: StartHP, Rat: &Point{2, 1}}
	g.Step(MoveE)
	if g.Rat != nil {
		t.Fatalf("rat at %v, want it dead", *g.Rat)
	}
	if g.Player != (Point{1, 1}) || g.Turn != 1 || g.HP != StartHP {
		t.Fatalf("player %v turn %d HP %d, want {1 1} turn 1 HP %d", g.Player, g.Turn, g.HP, StartHP)
	}
	if want := "You kill the rat."; g.Message != want {
		t.Fatalf("message %q, want %q", g.Message, want)
	}
	g.Step(MoveE)
	if g.Player != (Point{2, 1}) {
		t.Fatalf("player %v, want {2 1}", g.Player)
	}
}

func TestRatBites(t *testing.T) {
	g := &Game{Map: mapFrom(
		"#####",
		"#...#",
		"#####",
	), Player: Point{1, 1}, HP: StartHP, Rat: &Point{2, 1}}
	g.Step(Wait)
	if g.HP != StartHP-1 {
		t.Fatalf("HP %d, want %d", g.HP, StartHP-1)
	}
	if *g.Rat != (Point{2, 1}) {
		t.Fatalf("rat %v, want it to stay at {2 1}", *g.Rat)
	}
	if want := "The rat bites you."; g.Message != want {
		t.Fatalf("message %q, want %q", g.Message, want)
	}
}

func TestDeath(t *testing.T) {
	g := &Game{Map: mapFrom(
		"#####",
		"#...#",
		"#####",
	), Player: Point{2, 1}, HP: 1, Rat: &Point{3, 1}}
	g.Step(Wait)
	if g.HP != 0 || g.Message != "You die." {
		t.Fatalf("HP %d message %q, want 0 and %q", g.HP, g.Message, "You die.")
	}
	for _, a := range []Action{MoveW, MoveE, Wait} {
		g.Step(a)
	}
	if g.Player != (Point{2, 1}) || g.Turn != 1 || g.Rat == nil || g.Message != "You die." {
		t.Fatalf("player %v turn %d rat %v message %q, want nothing to change after death",
			g.Player, g.Turn, g.Rat, g.Message)
	}
}

func inRect(r Rect, p Point) bool {
	return p.X >= r.X && p.X < r.X+r.W && p.Y >= r.Y && p.Y < r.Y+r.H
}

// pathTo finds the actions that walk from start to goal, or reports false
// if there is no way there.
func pathTo(m *Map, start, goal Point) ([]Action, bool) {
	type step struct {
		from Point
		a    Action
	}
	prev := map[Point]step{start: {}}
	queue := []Point{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if p == goal {
			var path []Action
			for p != start {
				s := prev[p]
				path = append(path, s.a)
				p = s.from
			}
			slices.Reverse(path)
			return path, true
		}
		for a := MoveN; a <= MoveSW; a++ {
			d := moves[a]
			n := p.Add(d)
			if _, seen := prev[n]; seen || m.At(n) == Wall || cutsCorner(m, p, d) {
				continue
			}
			prev[n] = step{p, a}
			queue = append(queue, n)
		}
	}
	return nil, false
}

// reachable counts the open tiles the player can walk to from start.
func reachable(m *Map, start Point) int {
	seen := map[Point]bool{start: true}
	queue := []Point{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range moves {
			n := p.Add(d)
			if m.At(n) != Wall && !seen[n] {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	return len(seen)
}

func count(m *Map, t Tile) int {
	n := 0
	for _, c := range m.tiles {
		if c == t {
			n++
		}
	}
	return n
}
