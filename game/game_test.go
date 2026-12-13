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
	), Player: Point{1, 1}}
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
	), Player: Point{1, 1}}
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
	), Player: Point{1, 1}}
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
	), Player: Point{1, 1}}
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
	), Player: Point{1, 2}}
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
	), Player: Point{1, 2}}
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
		path, ok := pathTo(a.Map, a.Player, a.Map.Rooms[len(a.Map.Rooms)-1].Center())
		if !ok {
			t.Fatalf("depth %d: no path to the stairs", a.Depth)
		}
		for _, act := range path {
			a.Step(act)
			b.Step(act)
		}
		if a.Depth != depth || b.Depth != depth {
			t.Fatalf("depths %d and %d, want %d", a.Depth, b.Depth, depth)
		}
		if !slices.Equal(a.Map.tiles, b.Map.tiles) || a.Player != b.Player || a.Turn != b.Turn {
			t.Fatalf("depth %d: two games with seed 7 differ", depth)
		}
	}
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
