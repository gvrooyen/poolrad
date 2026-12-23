package engine

import (
	"path/filepath"
	"testing"

	"pool/internal/model"
)

func TestCreateParty(t *testing.T) {
	// Reroll, name and customize a half-elf, then add a dwarf thief.
	keys := "c4264nylyra.hbkhwcpskkc1121ybran.kkb"
	g := newGame(42, func(g *game) string {
		if keys == "" {
			t.Fatal("unexpected prompt", g.text)
		}
		k := keys[:1]
		keys = keys[1:]
		if k == "." {
			return "enter"
		}
		return k
	})
	if !g.createParty() || len(g.Party) != 2 || keys != "" {
		t.Fatal("creation did not finish")
	}
	a, b := g.Party[0], g.Party[1]
	if a.Name != "LYRA" || a.Levels != [8]int{0: 1, 2: 1, 5: 1} || a.ClassMask != 11 || a.Age != 48 || a.Stats[2] < 13 || !a.Known[3] || !a.Known[21] || a.Slots[3] != 1 || a.Look.Head != 2 || a.Look.Body != 2 || a.Look.Colors[0] != 0xa2 {
		t.Fatal("cleric/fighter/mage", a.Stats, a.Levels, a.Look)
	}
	if b.Name != "BRAN" || b.Alignment != 1 || b.Skills[1] == 0 || b.Look.Size != 1 || b.Class != 6 {
		t.Fatal("dwarf thief", b.Name, b.Skills, b.Alignment)
	}
	if g.Money[3] < 53 || g.Money[3] > 306 || g.Money[4] != 0 || a.Money[3] != 0 {
		t.Fatal("initial funds", g.Money)
	}
	g.show = func(*game) string { return "enter" }
	g.enter(0)
	g.arrival()
	file := filepath.Join(t.TempDir(), "party.gob")
	if err := g.save(file); err != nil {
		t.Fatal(err)
	}
	loaded := newGame(1, nil)
	if err := loaded.restore(file); err != nil {
		t.Fatal(err)
	}
	if len(loaded.Party) != 2 || loaded.Party[0].Look != a.Look || loaded.Party[0].Levels != a.Levels || loaded.Money != g.Money {
		t.Fatal("custom roster changed after load")
	}
}

func TestPlayableClasses(t *testing.T) {
	g := newGame(52, nil)
	count := 0
	for race, options := range classes {
		for _, class := range options {
			for gender := range 2 {
				a := g.newHero(race, gender, class, 4)
				g.rollHero(a)
				if a.HP < 1 || a.HP != a.MaxHP || a.Level != 1 || a.XP != 0 || a.ClassMask == 0 || combatIcon(a.Look, true) == nil || a.Money[3] == 0 || a.Attacks[0] != 2 {
					t.Fatal("invalid start", race, class, gender)
				}
				if a.Race == 5 && gender == 1 && a.Stats[0] > 14 {
					t.Fatal("halfling STR limit")
				}
				count++
			}
		}
	}
	if count != 62 {
		t.Fatal("class and gender combinations", count)
	}
}

func TestCancelPartyAndStats(t *testing.T) {
	g := newGame(8, campKeys(t, "c42ee"))
	funds, hero := g.Money, g.Party[0]
	if g.createParty() || g.sheet != nil || g.Party[0] != hero || g.Money != funds {
		t.Fatal("cancel altered slot B")
	}
	a := g.newHero(7, 0, 2, 0)
	g.rollHero(a)
	before := *a
	g.show = campKeys(t, "pddne")
	g.editStats(a)
	if a.Stats != before.Stats || a.HP != before.HP {
		t.Fatal("cancel changed abilities")
	}
	g.show = campKeys(t, "nnniiiiiiiiiiiiiiiiinnniiiiiiiiiik")
	g.editStats(a)
	if a.Dex != 18 || a.AC != 6 || a.HP != 10+a.conBonus() {
		t.Fatal("modified DEX, AC, HP", a.Dex, a.AC, a.HP)
	}
}

func TestVictoryExperience(t *testing.T) {
	g := newGame(12, nil)
	f := g.newHero(7, 0, 2, 0)
	f.HP = 5
	f.Stats[0] = 16
	m := g.newHero(4, 0, 9, 0)
	m.HP = 3
	enemy := &Actor{Character: model.Character{Enemy: true, Reward: 30, Money: [7]int{3: 10}, Items: []model.Item{{0x32: 1, 0x34: 1, 0x3a: 1}}}}
	b := Battle{Actors: []*Actor{f, m, enemy, {Character: model.Character{HP: 0}}, {Character: model.Character{Enemy: true, Reward: 500}, ran: true}}, coins: [7]int{4: 2}}
	b.next()
	// 450 XP divided by two conscious heroes, then +10% or /3.
	if f.XP != 247 || m.XP != 75 || len(b.loot) != 1 || b.loot[0][0x34] != 0 {
		t.Fatal("victory shares", f.XP, m.XP, b.loot)
	}
}
