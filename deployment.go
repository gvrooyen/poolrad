package main

import "image"

// DS:0306, inclusive column limits for each local row. The rear square
// uses the whole parallelogram; the other three use the side's own half.
var placeAllow = [5][6][2]int{
	{{1, 0}, {1, 0}, {1, 0}, {2, 9}, {3, 10}, {4, 10}},
	{{0, 2}, {0, 3}, {1, 4}, {2, 5}, {3, 6}, {4, 7}},
	{{0, 6}, {0, 7}, {1, 8}, {1, 0}, {1, 0}, {1, 0}},
	{{3, 6}, {4, 7}, {5, 8}, {6, 9}, {7, 10}, {8, 10}},
	{{0, 6}, {0, 7}, {1, 8}, {2, 9}, {3, 10}, {4, 10}},
}

func squareOrigin(x, y int) image.Point { return image.Pt(22+6*x+5*y, 10+5*y) }

var frontOrigin = [4]image.Point{{5, 3}, {4, 2}, {5, 2}, {6, 3}}

// FUN_34c7_1577. Restart this scan for each actor: a smaller creature
// can still fit in a gap that a larger one skipped.
func (g *game) placement(bx, by, facing, limit int, enemy bool) []image.Point {
	px, py, _ := g.position()
	ringDir := [4][3]int{{2, 3, 1}, {3, 2, 0}, {0, 3, 1}, {1, 0, 2}}[facing]
	orient := [4][4]int{{0, 0, 1, 3}, {1, 1, 0, 2}, {2, 2, 1, 3}, {3, 3, 2, 0}}[facing]
	vec := [4]image.Point{{-1, -1}, {1, 0}, {1, 1}, {-1, 0}}
	var blocked [4]bool
	if !g.outside() {
		for i, d := range ringDir {
			blocked[i+1] = g.battleEdge(px+bx, py+by, d) == 1
		}
	}
	skip := !enemy && facing%2 == 1 && !(blocked[1] && blocked[2] && blocked[3])
	var cells []image.Point
rings:
	for ring, d := range orient {
		if blocked[ring] {
			continue
		}
		x, y, table := bx, by, facing
		origin := frontOrigin[d]
		if ring != 0 {
			x, y = ahead(bx, by, ringDir[ring-1])
			origin = [4]image.Point{{3, 0}, {8, 2}, {7, 5}, {2, 3}}[d]
			if ring == 1 {
				table = 4
			}
		}
		// After 11 retreats even an east/west line is wholly past the square.
		for step := 0; step <= 10; step++ {
			if ring == 0 && step == 1 && skip {
				continue
			}
			center := origin.Sub(vec[d].Mul(step))
			for count := 1; count <= limit; count++ {
				// Center, right one, left one, right two, left two, ...
				p := center.Add(vec[(d+1+2*(count%2))%4].Mul(count / 2))
				outX, outY := p.X < 0 || p.X > 10, p.Y < 0 || p.Y > 5
				if outX && outY {
					continue rings
				}
				if outX || outY {
					break
				}
				if span := placeAllow[table][p.Y]; span[0] <= p.X && p.X <= span[1] {
					cells = append(cells, squareOrigin(x, y).Add(p))
				}
			}
			limit = 12
		}
	}
	return cells
}

func (g *game) deploy(b *Battle) {
	x, y, facing := g.position()
	bx, by := 0, 0
	for range min(2, int(g.Mem[0x6dc1])) {
		if !g.outside() && g.battleEdge(x+bx, y+by, facing) != 0 {
			break
		}
		bx, by = ahead(bx, by, facing)
	}
	g.Mem[0x6dc1] = uint16(absInt(bx) + absInt(by))
	floorCells := b.field.deploymentFloor(len(g.Party) + len(g.enemies))
	free := make(map[image.Point]bool, len(floorCells))
	for _, p := range floorCells {
		free[p] = true
	}
	for side, group := range [][]*Actor{g.Party, g.enemies} {
		active := 0
		for _, a := range group {
			if a != nil && a.HP > 0 {
				active++
			}
		}
		d := (facing + 2*side) % 4
		cells := g.placement(side*bx, side*by, d, max(1, (active+1)/2), side == 1)
		front := squareOrigin(side*bx, side*by).Add(frontOrigin[d])
		for _, a := range group {
			if a == nil || len(free) == 0 {
				continue
			}
			shape := image.Rectangle{Max: a.footprint().Size()}
			fits := func(p image.Point) bool {
				for q := range cellsOf(shape.Add(p)) {
					if !free[q] {
						return false
					}
				}
				return true
			}
			pos := image.Pt(-1, -1)
			for _, p := range cells {
				if fits(p) {
					pos = p
					break
				}
			}
			if pos.X < 0 {
				// Exhausted the four squares: keep overflow on connected
				// ground nearest the front, breaking ties in flood order.
				best := BattleWidth*BattleWidth + BattleHeight*BattleHeight
				for _, p := range floorCells {
					v := p.Sub(front)
					if dist := v.X*v.X + v.Y*v.Y; dist < best && fits(p) {
						best, pos = dist, p
					}
				}
			}
			if pos.X < 0 {
				continue
			}
			for p := range cellsOf(shape.Add(pos)) {
				delete(free, p)
			}
			a.X, a.Y = pos.X, pos.Y
			a.Enemy, a.Guarding = side == 1, false
			a.Sleeping, a.initiative = 0, 0
			a.facing = [4]int{7, 2, 3, 6}[d]
			b.Actors = append(b.Actors, a)
		}
	}
}
