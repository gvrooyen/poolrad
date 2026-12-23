// Package ai reproduces the decision rules shared by monsters and Quick turns.
package ai

import (
	"image"

	"pool/internal/combat"
)

// DS:2736/273F, clockwise from north. The manual pathfinder has a
// different order and is not used for computer-controlled movement.
var Compass = [...]image.Point{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}

// FUN_56c1_057b tests overlapping cones from the neighbouring square.
// In particular (-3,+1) points southwest, not west.
func inCone(a, t image.Point, d int) bool {
	v := Compass[d]
	x, y := a.X+v.X, a.Y+v.Y
	if !combat.InBounds(x, y) {
		return false
	}
	dx, dy := t.X-x, t.Y-y
	if d&1 != 0 {
		return dx*v.X >= 0 && dy*v.Y >= 0
	}
	return dx*v.X+dy*v.Y >= absInt(dx*v.Y-dy*v.X)
}

func Direction(a, t image.Point) int {
	for d := range Compass {
		if inCone(a, t, d) {
			return d
		}
	}
	return 0
}

var ProbeOffsets = [6][5]int{
	{0, -1, -2, 1, 2}, {0, 1, 2, -1, -2}, {-1, 1, 0, -2, 2},
	{1, -1, 0, 2, -2}, {0, -1, -2, -3, 4}, {0, 1, 2, 3, 4},
}

func absInt(i int) int { return max(i, -i) }

// Sight records the nearest visible part of one combatant, in half-squares.
type Sight struct {
	Index     int
	cost, dir int
}

func Scan(field *combat.Field, from, to image.Rectangle, index, reach int, ignoreTerrain bool) (Sight, bool) {
	// A wall can hide the nearest cell of an otherwise visible giant.
	best := Sight{Index: index, cost: 2*reach + 2}
	for q := range combat.Cells(to) {
		for p := range combat.Cells(from) {
			dx, dy := absInt(p.X-q.X), absInt(p.Y-q.Y)
			d := 2*max(dx, dy) + min(dx, dy)
			if d < best.cost && (ignoreTerrain || field.ClearLine(p, q)) {
				best.cost = d
				best.dir = Direction(p, q)
			}
		}
	}
	return best, best.cost/2 <= reach
}

// FUN_56c1_002e uses exchange sort before FUN_10ba_2433 filters by
// side. Equal-cost entries can change places even when their own
// comparison is a tie, which matters when the AI rolls an index.
func Rank(scan []Sight) {
	for i := range scan {
		for j := i + 1; j < len(scan); j++ {
			x, y := scan[i], scan[j]
			if y.cost < x.cost || y.cost == x.cost && y.dir < x.dir && y.dir%2 <= x.dir%2 {
				scan[i], scan[j] = y, x
			}
		}
	}
}
