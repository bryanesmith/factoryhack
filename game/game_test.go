package game

import (
	"slices"
	"strings"
	"testing"
)

// mapFrom builds a map from rows of '#' (wall) and '.' (floor).
func mapFrom(rows ...string) *Map {
	m := NewMap(len(rows[0]), len(rows))
	for y, row := range rows {
		for x, c := range row {
			if c == '.' {
				m.Set(Point{x, y}, Floor)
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
		if n, total := reachable(m, g.Player), count(m, Floor); n != total {
			t.Errorf("seed %d: %d of %d floor tiles reachable", seed, n, total)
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

// reachable counts the floor tiles the player can walk to from start.
func reachable(m *Map, start Point) int {
	seen := map[Point]bool{start: true}
	queue := []Point{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range moves {
			n := p.Add(d)
			if m.At(n) == Floor && !seen[n] {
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
