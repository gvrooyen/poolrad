// Package combat builds tactical terrain and resolves movement and sight on it.
package combat

import (
	"image"

	"pool/internal/world"
)

type Dice interface{ Intn(int) int }

func InBounds(x, y int) bool { return x >= 0 && y >= 0 && x < Width && y < Height }

const Width, Height = 50, 25
const Floor = 0x17

type Field [Height][Width]byte

func Cells(r image.Rectangle) func(func(image.Point) bool) {
	return func(yield func(image.Point) bool) {
		for y := r.Min.Y; y < r.Max.Y; y++ {
			for x := r.Min.X; x < r.Max.X; x++ {
				if !yield(image.Pt(x, y)) {
					return
				}
			}
		}
	}
}

// DS:2744: a wall face can be walkable even when its top blocks movement.
func (f *Field) Open(x, y int) bool {
	if !InBounds(x, y) {
		return false
	}
	switch f[y][x] {
	case 5, 9, 11, 13, 15, 17, 23, 24, 26, 27, 28, 29, 30, 31, 36, 37, 38, 39, 42, 43, 44, 45, 46, 47, 48, 49, 52, 53, 54, 57, 58, 59, 64:
		return true
	}
	return false
}

func (f *Field) Visible(a, t image.Rectangle) bool {
	for p := range Cells(a) {
		for q := range Cells(t) {
			if f.ClearLine(p, q) {
				return true
			}
		}
	}
	return false
}

func (f *Field) ClearLine(a, t image.Point) bool {
	x, y := a.X, a.Y
	dx, dy := max(t.X-x, x-t.X), max(t.Y-y, y-t.Y)
	sx, sy := 1, 1
	if x > t.X {
		sx = -1
	}
	if y > t.Y {
		sy = -1
	}
	err := dx - dy
	for x != t.X || y != t.Y {
		e := 2 * err
		if e >= -dy {
			err -= dy
			x += sx
		}
		if e <= dx {
			err += dx
			y += sy
		}
		v := f[y][x]
		if !f.Open(x, y) && (v < 40 || v >= 61) {
			return false
		}
	}
	return true
}

// Dress scatters debris after terrain generation. Column order determines subsequent rolls.
func (f *Field) Dress(area int, rng Dice) {
	for x := range Width {
		for y := range Height {
			if f[y][x] != Floor {
				continue
			}
			switch rng.Intn(100) + 1 {
			case 98:
				f[y][x] = 26
			case 99:
				f[y][x] = 27
			case 100:
				if area != 10 && rng.Intn(100) == 0 {
					f[y][x] = 28
					if rng.Intn(10) >= 6 {
						f[y][x] = 29
					}
				}
			}
		}
	}
}

// Site anchors the tactical grid at the party's exploration coordinates.
type Site struct {
	Geo     []byte
	X, Y    int
	Outside bool
}

// Blocked stops the initial encounter distance at the first wall or door.
func (s Site) Blocked(dx, dy, facing int) bool {
	return !s.Outside && s.edge(s.X+dx, s.Y+dy, facing) != 0
}

// edge classifies a GEO face for deployment and drawing: open (0), wall (1) or door (3).
func (s Site) edge(x, y, d int) int {
	if x < 0 || x > 15 || y < 0 || y > 15 {
		if y == s.Y && d%2 == 1 {
			return 0
		}
		return 1
	}
	w, p := world.Wall(s.Geo, x, y, d)
	if p == 0 {
		return 1
	}
	if w != 0 {
		return 3
	}
	return 0
}

// FUN_34c7_0810: north stays up. Each GEO square contributes a 6x5
// block, sheared five columns east for every square south.
func (f *Field) Dungeon(s Site) {
	kind := func(x, y, d int) int {
		u, v := world.Ahead(x, y, d)
		return s.edge(x, y, d) | s.edge(u, v, d^2)
	}
	for dy := -2; dy <= 2; dy++ {
		for dx := -6; dx <= 6; dx++ {
			x, y := s.X+dx, s.Y+dy
			west, north, east := kind(x, y, 3), kind(x, y, 0), kind(x, y, 1)
			put := func(c, r int, id byte) {
				u, v := 21+6*dx+5*dy+c, 10+5*dy+r
				if InBounds(u, v) {
					f[v][u] = id
				}
			}
			for r := 2; r <= 4; r++ {
				for c := range 6 {
					put(c, r, Floor)
				}
				if west == 1 {
					put(r-1, r, 5)
					put(r, r, 4)
					put(r+1, r, 14)
				}
			}
			if west == 3 {
				put(1, 2, 9)
				put(5, 4, 1)
			}
			for _, c := range []int{3, 4} {
				if north == 1 {
					put(c, 0, 6)
					put(c, 1, 11)
				} else {
					put(c, 0, Floor)
					put(c, 1, Floor)
				}
			}
			for i, id := range northwest(west, north, kind(x, y-1, 3) == 0 && kind(x-1, y, 0) == 0) {
				put(1+i%2, i/2, id)
			}
			for i, id := range northeast(north, east, kind(x, y-1, 1), kind(x+1, y, 0)) {
				put(5+i%2, i/2, id)
			}
		}
	}
}

// Corner tiles in reading order. The other two arms of a junction
// distinguish a free-standing wall end from a continuous wall or door.
func northwest(w, n int, end bool) [4]byte {
	t := [4]byte{Floor, Floor, Floor, Floor}
	if n == 1 {
		t = [4]byte{6, 6, 11, 11}
	} else if n == 3 {
		t = [4]byte{6, 18, 11, 24}
	}
	if w == 0 {
		if n != 0 && end {
			t[0], t[2] = 16, 17
		}
		return t
	}
	t[0], t[2] = 14, 8
	if end {
		t[2] = 21
	}
	if w == 1 {
		t[2] = 4
		if end {
			t[0], t[2] = 1, 2
		}
		t[3] = [4]byte{14, 7, 0, 22}[n]
	}
	if n != 0 {
		t[0] = 3
		if end {
			t[0] = 19
		}
	}
	return t
}

func northeast(n, e, above, right int) [4]byte {
	t := [4]byte{Floor, Floor, Floor, Floor}
	if n == 0 {
		if above == 0 {
			return t
		}
		t[1], t[3] = 2, 5
		if above == 1 {
			t[0], t[1] = 5, 4
		}
		if e == 0 {
			t[3] = 9
			if right != 0 {
				t[1], t[3] = 25, 13
				if above == 1 {
					t[1] = 12
				}
			}
		}
		return t
	}
	t = [4]byte{6, 10, 11, 15}
	if n == 3 {
		t[0], t[2] = 16, 17
	}
	if e == 0 {
		t[1], t[3] = 6, 11
		if right == 0 {
			t[1], t[3] = 18, 24
			if above != 0 {
				t[1] = 20
			}
		}
	}
	return t
}
