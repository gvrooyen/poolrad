package engine

import (
	"math/rand"
	"os"
	"testing"

	"pool/internal/ai"
	"pool/internal/magic"
	"pool/internal/model"
)

func TestAIMagicTable(t *testing.T) {
	d, err := library.ReadFile("start.exe")
	if os.IsNotExist(err) {
		t.Skip("optional DOS reference binary not installed")
	}
	if err != nil {
		t.Fatal(err)
	}
	for id := 1; id < len(ai.Spells); id++ {
		r := d[0xa954+16*(id-1):][:16]
		s := ai.Spells[id]
		if s.Priority != int(r[13]) || s.Hostile != int(r[14]) || s.Radius != int(r[15]) {
			t.Errorf("spell %d: got %+v, want %v", id, s, r[13:])
		}
		if s.Priority > 0 && r[11] == 0 {
			t.Errorf("camp-only spell %d can be picked", id)
		}
	}
}

func TestAIMagicPasses(t *testing.T) {
	for seed := int64(1); seed <= 32; seed++ {
		a := &Actor{Character: model.Character{HP: 10, Mage: 3, Morale: 128, Spells: [21]byte{0x80 + 47, 0, 42, 42, 5}}, priority: 8}
		b, _ := missileBattle(a)
		b.noMagic = true // suppresses items, not spells
		rng := rand.New(rand.NewSource(seed))
		b.rng = rng
		r := rand.New(rand.NewSource(seed))
		r.Intn(7)
		passes := 1 + r.Intn(7)
		want := false
		for p := 0; p < passes && !want; p++ {
			for range 3 {
				i := r.Intn(4)
				if p > 0 && (i == 1 || i == 2) {
					want = true
					break
				}
			}
		}
		if b.autoMagic(a) != want || rng.Int63() != r.Int63() {
			t.Fatalf("seed %d: expected %d passes, cast=%v; got %s", seed, passes, want, b.Log)
		}
		if want && (a.casting != 42 || a.initiative != 6 || a.castTarget != nil || magic.CountSpell(&a.Character, 42) != 2) {
			t.Fatal("Prayer must wait two initiative steps without picking or forgetting")
		}
	}
}

func TestAIMagicGates(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 10, Spells: [21]byte{21}}}
	b, target := missileBattle(a)
	rng := rand.New(rand.NewSource(1))
	b.rng = rng
	if b.autoMagic(a) {
		t.Fatal("PC cast with Magic Off")
	}
	r := rand.New(rand.NewSource(1))
	r.Intn(7)
	r.Intn(7)
	if rng.Int63() != r.Int63() {
		t.Fatal("empty item list and Magic Off must still consume both d7 rolls")
	}
	b.quickMagic, a.hitThisRound = true, true
	if b.autoMagic(a) {
		t.Fatal("cast after taking damage")
	}
	a.hitThisRound = false
	if !b.autoMagic(a) || magic.CountSpell(&a.Character, 21) != 0 || target.Sleeping == 0 {
		t.Fatal("Magic On should allow immediate Sleep")
	}
}

func TestAIMagicPatient(t *testing.T) {
	a := &Actor{Character: model.Character{X: 3, Y: 3, HP: 20, MaxHP: 20}}
	n, e := &Actor{Character: model.Character{X: 3, Y: 2, HP: 7, MaxHP: 10}}, &Actor{Character: model.Character{X: 4, Y: 3, HP: 7, MaxHP: 30}}
	body := &Actor{Character: model.Character{X: 3, Y: 4, Enemy: true}}
	b := &Battle{Actors: []*Actor{a, e, n, body}}
	b.field[4][3] = 31
	if b.aiPatient(a) != n {
		t.Fatal("first neighbour wins ties below 8 HP")
	}
	a.HP = 9
	if b.aiPatient(a) != body {
		t.Fatal("under-half caster overrides lower HP, then body beats 9 HP")
	}
	body.Dead = true
	if b.aiPatient(a) != a {
		t.Fatal("dead body selected instead of caster")
	}
}

func TestAIMagicCureAbort(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 12, MaxHP: 12, Spells: [21]byte{3}}}
	b, target := missileBattle(a)
	if b.aiAccept(a, 3, 1) {
		t.Fatal("no patient or adjacent enemy")
	}
	target.X = 1
	if !b.aiAccept(a, 3, 1) {
		t.Fatal("DOS falls through to hostile check")
	}
	b.autoResolve(a, 3)
	if b.Log != "Spell Aborted" || magic.CountSpell(&a.Character, 3) != 0 {
		t.Fatal("failed Cure should be forgotten")
	}
}

func TestAIMagicArea(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 10, Mage: 6, Morale: 255, Spells: [21]byte{47}}}
	b, target := missileBattle(a)
	b.outdoors = true
	target.X = 10
	if !b.aiAccept(a, 47, 7) {
		t.Fatal("a single safe target suffices")
	}
	other := &Actor{Character: model.Character{X: 3, HP: 10, Enemy: true}}
	b.Actors = append(b.Actors, other)
	if b.aiAccept(a, 47, 7) || !b.aiAccept(a, 51, 7) {
		t.Fatal("one unsafe centre rejects Fireball (radius 3 even outdoors), not Bolt")
	}
	other.ran = true
	if !b.autoMagic(a) || a.casting != 47 {
		t.Fatal("expected queued Fireball")
	}
	a.autoCast = true
	target.X = 3
	if !b.autoMagic(a) || b.Log != "Spell Aborted" || magic.CountSpell(&a.Character, 47) != 0 || target.HP != 100 {
		t.Fatal("must check safety again at release")
	}
}

func TestAIMagicItemThenTurn(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 10, Cleric: 4, Items: []model.Item{
		{0x2e: 61, 0x34: 1, 0x3d: 21},
		{0x2e: 78, 0x34: 1, 0x3d: 21, 0x3e: 128},
		{0x2e: 78, 0x3d: 21},
		{0x2e: 78, 0x34: 1, 0x3c: 2, 0x3d: 84},
		{0x2e: 78, 0x34: 1, 0x3c: 2, 0x3d: 84},
	}}, hitThisRound: true,
	}
	b, target := missileBattle(a)
	target.Undead, target.Saves[0] = 1, 21
	if !b.autoMagic(a) || a.usedTurn || !magic.Helpless(&target.Character) || a.Items[3][0x3c] != 1 || a.Items[4][0x3c] != 2 {
		t.Fatal("first eligible wand should precede turning even after damage")
	}
	b.noMagic = true
	if !b.autoMagic(a) || !a.usedTurn || !target.turned || a.Items[3][0x3c] != 1 {
		t.Fatal("no-magic area suppresses item use, not turning")
	}
	if b.autoMagic(a) {
		t.Fatal("turned twice")
	}
}

func TestAIMagicItemPreemptsQueue(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 10, Spells: [21]byte{47},
		Items: []model.Item{{0x2e: 78, 0x34: 1, 0x3c: 1, 0x3d: 47}}}, casting: 47, autoCast: true,
	}
	b, target := missileBattle(a)
	target.X = 5
	if !b.autoMagic(a) || len(a.Items) != 0 || target.HP == 100 || a.casting != 0 || magic.CountSpell(&a.Character, 47) != 1 {
		t.Fatal("last wand charge must go off immediately instead of releasing or spending the queued spell")
	}
}

func TestAIMagicHoldPicks(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 10, Cleric: 4, Spells: [21]byte{23}}}
	b, first := missileBattle(a)
	first.Saves[4] = 21
	second := *first
	second.X++
	b.Actors = append(b.Actors, &second)
	for seed := int64(1); seed <= 8; seed++ {
		first.removeMagic(23)
		second.removeMagic(23)
		a.Spells[0] = 23
		rng := rand.New(rand.NewSource(seed))
		b.rng = rng
		b.autoResolve(a, 23)
		r := rand.New(rand.NewSource(seed))
		var picked [2]bool
		for range 3 {
			picked[r.Intn(2)] = true
		}
		for i, target := range []*Actor{first, &second} {
			if target.Active(23) != picked[i] {
				t.Fatalf("seed %d: expected Hold Person picks %v", seed, picked)
			}
			if picked[i] {
				r.Intn(20)
			}
		}
		if rng.Int63() != r.Int63() {
			t.Fatal("duplicate should consume the pick without another save")
		}
	}
}
