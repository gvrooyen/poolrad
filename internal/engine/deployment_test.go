package engine

import (
	"image"
	"testing"

	"pool/internal/combat"
	"pool/internal/model"
)

func TestDeployRanks(t *testing.T) {
	for facing, want := range [][]image.Point{
		{{27, 13}, {28, 13}, {26, 13}, {28, 14}, {29, 14}, {27, 14},
			{22, 7}, {21, 7}, {23, 7}, {20, 7}, {21, 6}, {20, 6}, {22, 6}, {19, 6}},
		{{26, 12}, {27, 13}, {25, 11}, {24, 12}, {25, 13}, {23, 11}},
		{{27, 12}, {26, 12}, {28, 12}, {26, 11}, {25, 11}, {27, 11}},
		{{28, 13}, {27, 12}, {29, 14}, {30, 13}, {29, 12}, {31, 14}},
	} {
		var g game
		g.Mem[posX], g.Mem[posY], g.Mem[direction], g.Mem[0x6dc1] = 8, 8, uint16(facing), 1
		var actors []*Actor
		for i := range 14 {
			actors = append(actors, &Actor{Character: model.Character{HP: 1, Enemy: i < 6, Guarding: true, Sleeping: 3}, initiative: 5})
		}
		g.Party, g.enemies = actors[:6], actors[6:]
		var b Battle
		b.field.Dungeon(g.battleSite())
		g.deploy(&b)
		if len(b.Actors) != len(actors) {
			t.Fatalf("facing %d: deployed %d actors", facing, len(b.Actors))
		}
		for i, a := range b.Actors {
			if i < len(want) && image.Pt(a.X, a.Y) != want[i] {
				t.Errorf("facing %d, actor %d at %d,%d, want %v", facing, i, a.X, a.Y, want[i])
			}
			d := [4]int{7, 2, 3, 6}[facing]
			if i >= 6 {
				d = (d + 4) % 8
			}
			if a != actors[i] || a.Enemy != (i >= 6) || a.facing != d || a.Guarding || a.Sleeping != 0 || a.initiative != 0 {
				t.Errorf("facing %d, incorrect setup for actor %d: %+v", facing, i, a)
			}
		}
	}
}

func TestDeployGEO(t *testing.T) {
	var g game
	g.Area, g.Geo = 20, library.Record("geo", 2, 20)
	g.Party = []*Actor{{Character: model.Character{HP: 1}}, {Character: model.Character{HP: 1}}}
	g.enemies = []*Actor{{Character: model.Character{HP: 1}}}

	// Dead end open only east: the party does not skip the second line.
	g.Mem[posX], g.Mem[posY], g.Mem[direction] = 1, 6, 1
	var b Battle
	b.field.Dungeon(g.battleSite())
	g.deploy(&b)
	if a := g.Party[1]; a.X != 25 || a.Y != 12 {
		t.Fatalf("second rank at %d,%d", a.X, a.Y)
	}
	// A solid southern wall overrides a scripted long encounter.
	g.Mem[posX], g.Mem[posY], g.Mem[direction], g.Mem[0x6dc1] = 12, 7, 2, 2
	b = Battle{}
	b.field.Dungeon(g.battleSite())
	g.deploy(&b)
	if a := g.enemies[0]; g.Mem[0x6dc1] != 0 || a.X != 27 || a.Y != 13 {
		t.Fatalf("distance %d, enemy at %d,%d", g.Mem[0x6dc1], a.X, a.Y)
	}
}

func TestDeployRingOrder(t *testing.T) {
	// Leave only rear and western candidates, connected outside the front.
	var f combat.Field
	for x := 19; x <= 31; x++ {
		f[16][x] = combat.Floor
		if x <= 25 {
			f[13][x] = combat.Floor
		}
	}
	f[14][19], f[15][19] = combat.Floor, combat.Floor
	var g game
	g.Mem[posX], g.Mem[posY] = 12, 7
	g.Party = []*Actor{{Character: model.Character{HP: 1}}}
	g.deploy(&Battle{field: f})
	if a := g.Party[0]; a.X != 31 || a.Y != 16 {
		t.Fatalf("expected rear ring, got %d,%d", a.X, a.Y)
	}
	// GEO20 blocks the rear but allows the western ring.
	g.Geo = library.Record("geo", 2, 20)
	g.deploy(&Battle{field: f})
	if a := g.Party[0]; a.X != 25 || a.Y != 13 {
		t.Fatalf("expected western ring, got %d,%d", a.X, a.Y)
	}
}

func TestDeployOverflow(t *testing.T) {
	// The Slums patrol at (9,2) requests 61 monsters, but the DOS
	// initiative scan only visits 45 actors including the six heroes.
	g := newGame(1, nil)
	g.Area, g.Geo = 20, library.Record("geo", 2, 20)
	g.Mem[posX], g.Mem[posY], g.Mem[direction] = 9, 2, 3
	for _, group := range [][2]int{{3, 4}, {63, 1}, {2, 56}} {
		for range group[1] {
			g.enemies = append(g.enemies, monster(2, group[0]))
		}
	}
	var b Battle
	b.field.Dungeon(g.battleSite())
	g.deploy(&b)
	if len(b.Actors) != 45 {
		t.Fatalf("deployed %d actors", len(b.Actors))
	}
	for _, a := range b.Actors {
		if !b.field.Open(a.X, a.Y) || b.at(a.X, a.Y) != a {
			t.Fatalf("blocked or occupied cell at %d,%d", a.X, a.Y)
		}
	}
}
