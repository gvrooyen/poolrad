package engine

import (
	"testing"

	"pool/internal/model"
)

func TestAIWeaponSwap(t *testing.T) {
	a, foe := party()[0], monster(1, 2)
	b := Battle{Actors: []*Actor{a, foe}}
	foe.X = 5
	b.chooseWeapons(a)
	if a.Items[4][0x34] != 1 || a.Items[0][0x34] != 0 {
		t.Fatal("loose arrows shouldn't enable the bow")
	}
	if err := a.Ready(0); err != nil {
		t.Fatal(err)
	}
	b.chooseWeapons(a)
	if a.Items[1][0x34] != 1 || a.Items[3][0x34] != 0 || a.AC != 0 || a.THAC0 != 11 {
		t.Fatalf("bow swap: %s AC %d THAC0 %d", a.weaponName(), a.AC, a.THAC0)
	}
	foe.X, foe.Y = 1, 1
	b.chooseWeapons(a)
	if a.Items[4][0x34] != 1 || a.Items[3][0x34] != 1 || a.AC != -2 || a.THAC0 != 12 {
		t.Fatalf("melee swap: %s AC %d THAC0 %d", a.weaponName(), a.AC, a.THAC0)
	}
	foe.ran = true
	a.Items[4][0x36] = 1
	b.chooseWeapons(a)
	if a.Items[4][0x34] != 1 {
		t.Fatal("removed cursed sword")
	}
	a.Items[4][0x36], a.Items[3][0x36] = 0, 1
	b.chooseWeapons(a)
	if i, _ := a.readyWeapon(); i != -1 || a.Items[3][0x34] != 1 {
		t.Fatal("cursed shield should force the new bow off without restoring the sword")
	}
}

func TestAIWeaponRecords(t *testing.T) {
	var b Battle
	for _, tc := range []struct{ block, id, want int }{
		{1, 3, 1},   // goblin leader: bow with arrows
		{6, 96, 3},  // guard: crossbow with a single quarrel
		{6, 100, 0}, // fighter: quarrels don't fit a bow
		{6, 102, 1}, // captain: +4 sword beats twice the crossbow score
	} {
		a := monster(tc.block, tc.id)
		b.chooseWeapons(a)
		if i, _ := a.readyWeapon(); i != tc.want {
			t.Errorf("%s readied %d, want %d", a.Name, i, tc.want)
		}
	}
	skeleton := monster(1, 22)
	skeleton.Items = append(skeleton.Items, monster(1, 3).Items[0])
	b.chooseWeapons(skeleton)
	if i, _ := skeleton.readyWeapon(); i != -1 {
		t.Fatal("bow score 12 must strictly exceed half the 4d6 natural attack")
	}
}

func TestAIWeaponThrowers(t *testing.T) {
	stock := model.DecodeItems(library.Record("item", 3, 53))
	a, foe := party()[0], monster(1, 2)
	foe.X = 1
	b := Battle{Actors: []*Actor{a, foe}}
	a.Items = []model.Item{stock[21], stock[55], stock[0], a.Items[3]} // sword, hand axe, two shields
	a.Items[3][0x34] = 0
	b.chooseWeapons(a)
	if a.Items[1][0x34] != 1 || a.Items[3][0x34] != 1 {
		t.Fatal("throwable hand axe should beat half the sword even in melee, with best shield")
	}
	a.Items = []model.Item{stock[21], stock[12]} // sword and sling
	b.chooseWeapons(a)
	if a.Items[0][0x34] != 1 {
		t.Fatal("adjacent enemy should prevent sling choice")
	}
	foe.X = 5
	b.chooseWeapons(a)
	if a.Items[1][0x34] != 1 {
		t.Fatal("sling needs no ammunition")
	}
	a.Items = append(a.Items, model.DecodeItems(library.Record("item", 3, 54))[0])
	a.aiTarget = monster(1, 22)
	b.chooseWeapons(a)
	if a.Items[2][0x34] != 1 {
		t.Fatal("holy water should outscore sling against undead")
	}
}
