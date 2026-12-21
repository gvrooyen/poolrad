package main

import "image"

const BattleWidth, BattleHeight = 50, 25
const floor = 0x17

type battlefield [BattleHeight][BattleWidth]byte

// MONCHA 0x6c stores the footprint in its low bits. The high bit can
// mark even a single-cell creature as large for weapon damage.
func (a *Actor) footprint() image.Rectangle {
	w, h := 1, 1
	switch a.Size & 7 {
	case 2:
		h = 2
	case 3:
		w = 2
	case 4:
		w, h = 2, 2
	}
	return image.Rect(a.X, a.Y, a.X+w, a.Y+h)
}

func cellsOf(r image.Rectangle) func(func(image.Point) bool) {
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

func (b *Battle) fits(a *Actor, pos image.Point) bool {
	r := a.footprint()
	for p := range cellsOf(r.Add(pos.Sub(r.Min))) {
		if !b.field.open(p.X, p.Y) {
			return false
		}
		if other := b.at(p.X, p.Y); other != nil && other != a {
			return false
		}
	}
	return true
}

// DS:2744: a wall face can be walkable even when its top blocks movement.
func (f *battlefield) open(x, y int) bool {
	if !inBattle(x, y) {
		return false
	}
	switch f[y][x] {
	case 5, 9, 11, 13, 15, 17, 23, 24, 26, 27, 28, 29, 30, 31, 36, 37, 38, 39, 42, 43, 44, 45, 46, 47, 48, 49, 52, 53, 54, 57, 58, 59, 64:
		return true
	}
	return false
}

func (f *battlefield) visible(a, t *Actor) bool {
	for p := range cellsOf(a.footprint()) {
		for q := range cellsOf(t.footprint()) {
			if f.clearLine(p, q) {
				return true
			}
		}
	}
	return false
}

func (f *battlefield) clearLine(a, t image.Point) bool {
	x, y := a.X, a.Y
	dx, dy := absInt(t.X-x), absInt(t.Y-y)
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
		if e > -dy {
			err -= dy
			x += sx
		}
		if e < dx {
			err += dx
			y += sy
		}
		v := f[y][x]
		if !f.open(x, y) && (v < 40 || v >= 61) {
			return false
		}
	}
	return true
}

func (g *game) buildField() battlefield {
	var f battlefield
	if g.outside() {
		g.wildField(&f)
	} else {
		g.mapField(&f)
	}
	for x := range BattleWidth {
		for y := range BattleHeight {
			if f[y][x] != floor {
				continue
			}
			switch g.rng.Intn(100) + 1 {
			case 98:
				f[y][x] = 26
			case 99:
				f[y][x] = 27
			case 100:
				if g.Area != 10 && g.rng.Intn(100) == 0 {
					f[y][x] = 28
					if g.rng.Intn(10) >= 6 {
						f[y][x] = 29
					}
				}
			}
		}
	}
	return f
}

func (g *game) battleEdge(x, y, d int) int {
	if x < 0 || x > 15 || y < 0 || y > 15 {
		if _, py, _ := g.position(); y == py && d%2 == 1 {
			return 0
		}
		return 1
	}
	w, p := g.wall(x, y, d)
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
func (g *game) mapField(f *battlefield) {
	px, py, _ := g.position()
	kind := func(x, y, d int) int {
		u, v := ahead(x, y, d)
		return g.battleEdge(x, y, d) | g.battleEdge(u, v, d^2)
	}
	for dy := -2; dy <= 2; dy++ {
		for dx := -6; dx <= 6; dx++ {
			x, y := px+dx, py+dy
			west, north, east := kind(x, y, 3), kind(x, y, 0), kind(x, y, 1)
			put := func(c, r int, id byte) {
				u, v := 21+6*dx+5*dy+c, 10+5*dy+r
				if inBattle(u, v) {
					f[v][u] = id
				}
			}
			for r := 2; r <= 4; r++ {
				for c := range 6 {
					put(c, r, floor)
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
					put(c, 0, floor)
					put(c, 1, floor)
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
	t := [4]byte{floor, floor, floor, floor}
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
	t := [4]byte{floor, floor, floor, floor}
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

var steps = [...]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

// Prefer the connected floor nearest the party square. If it is an isolated
// pocket, choose a component that fits everyone, or the largest available.
func (f *battlefield) deploymentFloor(need int) []image.Point {
	var seen [BattleHeight][BattleWidth]bool
	var best []image.Point
	bestDistance := BattleWidth + BattleHeight
	for y := range BattleHeight {
		for x := range BattleWidth {
			if seen[y][x] || !f.open(x, y) {
				continue
			}
			cells := []image.Point{{x, y}}
			seen[y][x] = true
			distance := BattleWidth + BattleHeight
			for i := 0; i < len(cells); i++ {
				c := cells[i]
				distance = min(distance, absInt(c.X-26)+absInt(c.Y-13))
				for _, d := range steps {
					p := c.Add(d)
					if f.open(p.X, p.Y) && !seen[p.Y][p.X] {
						seen[p.Y][p.X] = true
						cells = append(cells, p)
					}
				}
			}
			if (len(best) < need && len(cells) > len(best)) ||
				(len(cells) >= min(need, len(best)) && distance < bestDistance) {
				best, bestDistance = cells, distance
			}
		}
	}
	return best
}
