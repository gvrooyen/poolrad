package engine

import (
	"strings"
	"testing"

	"pool/internal/model"
)

func TestPartyGear(t *testing.T) {
	p := party()
	if len(p[0].Items) != 10 || p[0].Items[3].Name() != "Shield +1" || p[0].Items[3][0x34] != 1 || p[0].Stats[6] != 100 || p[0].Money != [7]int{0, 0, 0, 1, 132, 11, 1} {
		t.Fatal("fighter inventory or stats")
	}
	if p[2].Money[4] != 333 || p[2].Slots[0] != 5 || p[4].Slots[3] != 3 {
		t.Fatal("money or spell counts")
	}
	a := p[3]
	if a.Class != 6 || a.Alignment != 1 || a.Saves != [5]int{12, 11, 12, 15, 13} || a.Skills != [8]int{60, 57, 45, 50, 41, 20, 90, 25} {
		t.Fatal("thief fields")
	}
	if err := a.Ready(3); err != nil || a.AC != 0 || a.Items[0][0x34] != 0 {
		t.Fatalf("armor swap: %v AC %d", err, a.AC)
	}
	if err := a.Ready(4); err != nil || a.THAC0 != 16 || a.Sides[0] != 6 || a.Dice[0] != 1 || a.Bonus[0] != 4 {
		t.Fatalf("weapon swap: %v %+v", err, a)
	}
}

func TestLoadedMove(t *testing.T) {
	a := &Actor{Character: model.Character{Move: 12, Stats: [7]int{18, 0, 0, 0, 0, 0, 100}}}
	// STR 18/00 allows 3000 coins, and the stack weighs another 160.
	a.Items = []model.Item{{0x37: 4, 0x39: 40}}
	for coins, want := range map[int]int{3352: 12, 3353: 9, 3608: 9, 3609: 6, 3864: 6, 3865: 3} {
		if got := a.loadedMove(coins); got != want {
			t.Errorf("%d coins: move %d, want %d", coins, got, want)
		}
	}
	a.Items = append(a.Items, model.Item{0x2f: 0xba, 0x34: 1})
	if a.loadedMove(8000) != 12 {
		t.Fatal("readied bag should absorb 5000 coins")
	}
}

func TestItemShop(t *testing.T) {
	for _, id := range []int{52, 53, 54, 55} {
		stock := model.DecodeItems(library.Record("item", 3, id))
		if len(stock) == 0 {
			t.Fatalf("missing shop %d", id)
		}
		for _, it := range stock {
			it[0] = 0
			if strings.HasPrefix(it.Name(), "Item ") || it.Price() < 1 {
				t.Fatalf("missing shop name or price: %d %+v", id, it)
			}
		}
	}
	for _, tc := range []struct {
		id, index, price int
		name             string
	}{
		{52, 10, 50000, "Diamond Necklace"}, {53, 1, 400, "Plate Mail"}, {53, 10, 1, "10 Arrows"}, {54, 1, 50, "Silver Holy Symbol of Sune"}, {55, 0, 25000, "Fine Composite Long Bow"}, {55, 5, 20, "20 Silver Arrows"},
	} {
		it := model.DecodeItems(library.Record("item", 3, tc.id))[tc.index]
		it[0] = 0
		if !strings.Contains(it.Name(), tc.name) || it.Price() != tc.price {
			t.Errorf("%+v: got %q %d", tc, it.Name(), it.Price())
		}
	}
}

func TestGearRoundTrip(t *testing.T) {
	a := party()[0]
	for _, i := range []int{1, 0} {
		if err := a.Ready(i); err != nil {
			t.Fatal(err)
		}
	}
	if a.AC != 0 || a.Items[3][0x34] != 0 || a.Items[4][0x34] != 0 || a.THAC0 != 11 || a.Bonus[0] != 2 || a.Sides[0] != 6 {
		t.Fatalf("bow and arrows: %+v", a)
	}
	for _, i := range []int{0, 4, 3} {
		if err := a.Ready(i); err != nil {
			t.Fatal(err)
		}
	}
	if a.AC != -2 || a.THAC0 != 12 || a.Sides[0] != 8 || a.Bonus[0] != 7 {
		t.Fatal("returning to original equipment changed saved stats")
	}
	a.Items[3][0x36] = 1
	if a.Ready(5) == nil || a.Items[4][0x34] != 1 || a.AC != -2 {
		t.Fatal("cursed shield should block two-handed swap atomically")
	}
	mage := party()[4]
	mage.Items = append(mage.Items, a.Items[5])
	if mage.Ready(len(mage.Items)-1) == nil {
		t.Fatal("mage equipped a two-handed sword")
	}
}
