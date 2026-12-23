package engine

import (
	"image"

	"pool/internal/world"
)

func (g *game) deploy(b *Battle) {
	_, _, facing := g.position()
	site := g.battleSite()
	bx, by := 0, 0
	for range min(2, int(g.Mem[0x6dc1])) {
		if site.Blocked(bx, by, facing) {
			break
		}
		bx, by = world.Ahead(bx, by, facing)
	}
	g.Mem[0x6dc1] = uint16(absInt(bx) + absInt(by))
	for side, group := range [][]*Actor{g.Party, g.enemies} {
		active := 0
		for i, a := range group {
			if a != nil && a.HP > 0 && (!b.duel || side == 1 || i == g.Selected) {
				active++
			}
		}
		d := (facing + 2*side) % 4
		cells := site.Placement(side*bx, side*by, d, max(1, (active+1)/2), side == 1)
		// The allow bit belongs to a ring-local candidate, not the map cell.
		// Overlapping rings can reuse a fallen member's unoccupied square.
		for index, a := range group {
			if a == nil {
				continue
			}
			// Bystanders still participate in the initiative tie rolls.
			if b.duel && side == 0 && index != g.Selected {
				a.X, a.Y = -1, -1
				b.Actors = append(b.Actors, a)
				continue
			}
			pos := image.Pt(-1, -1)
			for i, p := range cells {
				if b.fits(a, p) {
					cells = append(cells[:i], cells[i+1:]...)
					pos = p
					break
				}
			}
			// DOS drops monsters that do not fit in the four deployment
			// squares. Party members always retain their roster index.
			if pos.X < 0 && side == 1 {
				continue
			}
			a.X, a.Y = pos.X, pos.Y
			a.Enemy, a.Guarding = side == 1, false
			a.Sleeping, a.initiative, a.engaged = 0, 0, 0
			a.facing = [4]int{7, 2, 3, 6}[d]
			b.Actors = append(b.Actors, a)
		}
	}
}
