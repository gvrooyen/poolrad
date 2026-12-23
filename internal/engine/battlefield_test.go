package engine

import (
	"crypto/sha256"
	"fmt"
	"math/rand"
	"testing"

	"pool/internal/combat"
)

func TestMapFields(t *testing.T) {
	// Reference: GoldBox Rerolled tools/battlefield.py, before random dressing.
	for _, test := range []struct {
		disk, area, x, y int
		digest           string
	}{
		{2, 20, 12, 7, "e9191d79ada95651aa33425e9476af021789fc95b5f1d4f678d3fb4d484f21b6"},
		{4, 21, 8, 12, "f886c57034a472b5a3c5f0ccaa1c96d2f0ee1d486017c7538bbf84a16714c800"},
		{3, 0, 15, 1, "f952019ebc7495a751988ce5b63df947e23c96eadea41d552cb12492141d41fe"},
	} {
		var g game
		g.Area = test.area
		g.Geo = library.Record("geo", test.disk, test.area)
		g.Mem[posX], g.Mem[posY] = uint16(test.x), uint16(test.y)
		var f combat.Field
		f.Dungeon(g.battleSite())
		h := sha256.New()
		for _, row := range f {
			h.Write(row[:])
		}
		if fmt.Sprintf("%x", h.Sum(nil)) != test.digest {
			t.Errorf("wrong layout for area %d at %d,%d", test.area, test.x, test.y)
		}
	}
}

func TestBattleWall(t *testing.T) {
	a, m := party()[0], monster(1, 2)
	a.Dex = 23
	b := battle([]*Actor{a}, []*Actor{m}, rand.New(rand.NewSource(2)))
	a.X, a.Y, m.X, m.Y = 10, 10, 12, 10
	for y := range combat.Height {
		b.field[y][11] = 6
	}
	b.field[13][11] = combat.Floor
	b.Act("right")
	if b.Moves != 24 || a.X != 10 || b.field.Visible(a.footprint(), m.footprint()) {
		t.Fatal("wall failed to block movement or sight")
	}
	b.Moves = 7 // two straight steps and one diagonal
	b.Act("attack")
	if a.X != 11 || a.Y != 13 {
		t.Fatalf("pursuit missed doorway: %d,%d", a.X, a.Y)
	}
	// Across the doorway rather than along the solid wall.
	a.X, m.Y = 10, 13
	if !b.field.Visible(a.footprint(), m.footprint()) {
		t.Fatal("doorway blocked sight")
	}
}
