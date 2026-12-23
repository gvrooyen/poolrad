package engine

import (
	"image"

	"pool/internal/combat"
	"pool/internal/world"
)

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

func (b *Battle) fits(a *Actor, pos image.Point) bool {
	r := a.footprint()
	for p := range combat.Cells(r.Add(pos.Sub(r.Min))) {
		if !b.field.Open(p.X, p.Y) {
			return false
		}
		if other := b.at(p.X, p.Y); other != nil && other != a {
			return false
		}
	}
	return true
}

func (g *game) buildField() combat.Field {
	var f combat.Field
	if g.outside() {
		g.wildField(&f)
	} else {
		f.Dungeon(g.battleSite())
	}
	f.Dress(g.Area, g.rng)
	return f
}

func (g *game) battleSite() combat.Site {
	x, y, _ := g.position()
	return combat.Site{Geo: g.Geo, X: x, Y: y, Outside: g.outside()}
}

func (g *game) wildField(f *combat.Field) {
	x, y, _ := g.position()
	f.Wilderness(world.Terrain(library.Terrain, g.Area, x, y), g.Mem[0x4ab3] == 0xff, g.rng)
}

var steps = [...]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
