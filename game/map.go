package game

import "math/rand/v2"

// Tile is one cell of the dungeon map.
type Tile uint8

const (
	Wall Tile = iota
	Floor
	Stairs
)

// Point is a position on the map. X grows right, Y grows down.
type Point struct{ X, Y int }

// Add returns p moved by d.
func (p Point) Add(d Point) Point { return Point{p.X + d.X, p.Y + d.Y} }

// Rect is a room: its floor covers X..X+W-1 and Y..Y+H-1.
type Rect struct{ X, Y, W, H int }

// Center returns the middle of the room.
func (r Rect) Center() Point { return Point{r.X + r.W/2, r.Y + r.H/2} }

// intersects reports whether r and o overlap or touch, so that rooms
// always keep at least one wall between them.
func (r Rect) intersects(o Rect) bool {
	return r.X <= o.X+o.W && r.X+r.W >= o.X && r.Y <= o.Y+o.H && r.Y+r.H >= o.Y
}

// Map is a grid of tiles. The outer border is always wall.
type Map struct {
	W, H  int
	Rooms []Rect
	tiles []Tile
}

// NewMap returns a w×h map filled with wall.
func NewMap(w, h int) *Map {
	return &Map{W: w, H: h, tiles: make([]Tile, w*h)}
}

// In reports whether p is on the map.
func (m *Map) In(p Point) bool {
	return p.X >= 0 && p.X < m.W && p.Y >= 0 && p.Y < m.H
}

// At returns the tile at p. Positions off the map are wall.
func (m *Map) At(p Point) Tile {
	if !m.In(p) {
		return Wall
	}
	return m.tiles[p.Y*m.W+p.X]
}

// Set changes the tile at p. Positions off the map are ignored.
func (m *Map) Set(p Point, t Tile) {
	if m.In(p) {
		m.tiles[p.Y*m.W+p.X] = t
	}
}

// Generate builds a map of rooms joined by corridors. The same rng state
// always gives the same map.
func Generate(w, h int, rng *rand.Rand) *Map {
	const (
		attempts   = 30
		maxRooms   = 9
		minW, maxW = 4, 12
		minH, maxH = 3, 6
	)
	m := NewMap(w, h)
	for range attempts {
		if len(m.Rooms) == maxRooms {
			break
		}
		rw := minW + rng.IntN(maxW-minW+1)
		rh := minH + rng.IntN(maxH-minH+1)
		r := Rect{X: 1 + rng.IntN(w-rw-1), Y: 1 + rng.IntN(h-rh-1), W: rw, H: rh}
		if overlapsAny(r, m.Rooms) {
			continue
		}
		m.carveRoom(r)
		if n := len(m.Rooms); n > 0 {
			m.carveCorridor(m.Rooms[n-1].Center(), r.Center(), rng.IntN(2) == 0)
		}
		m.Rooms = append(m.Rooms, r)
	}
	m.Set(m.Rooms[len(m.Rooms)-1].Center(), Stairs)
	return m
}

func overlapsAny(r Rect, rooms []Rect) bool {
	for _, o := range rooms {
		if r.intersects(o) {
			return true
		}
	}
	return false
}

func (m *Map) carveRoom(r Rect) {
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			m.Set(Point{x, y}, Floor)
		}
	}
}

// carveCorridor digs an L-shaped corridor from a to b.
func (m *Map) carveCorridor(a, b Point, horizontalFirst bool) {
	if horizontalFirst {
		m.carveLine(a, Point{b.X, a.Y})
		m.carveLine(Point{b.X, a.Y}, b)
	} else {
		m.carveLine(a, Point{a.X, b.Y})
		m.carveLine(Point{a.X, b.Y}, b)
	}
}

// carveLine digs a straight horizontal or vertical line from a to b.
func (m *Map) carveLine(a, b Point) {
	d := Point{sign(b.X - a.X), sign(b.Y - a.Y)}
	for p := a; ; p = p.Add(d) {
		m.Set(p, Floor)
		if p == b {
			return
		}
	}
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}
