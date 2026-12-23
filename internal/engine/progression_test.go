package engine

import (
	"math/rand"
	"testing"

	"pool/internal/model"
)

func TestTrainingHalls(t *testing.T) {
	g := newGame(1, campKeys(t, "tce"))
	p := &Actor{Character: model.Character{Race: 4, Class: 8, ClassMask: 10, Levels: [8]int{0: 1, 2: 1}, HP: 6, MaxHP: 9, XP: 9000, THAC0: 17}}
	p.deriveLevels()
	g.Party = []*Actor{p}
	g.Money = [7]int{1, 0, 0, 0, 400, 3}
	funds := g.Money
	g.Mem[0x6da8] = 0x74 // wrong hall still caps excess XP
	g.training()
	if p.XP != 4000 || p.Level != 1 || g.Money != funds {
		t.Fatal("wrong hall", p.XP, p.Levels, g.Money)
	}
	g.Mem[0x6da8] = 0x78
	g.show = campKeys(t, "tyce")
	g.training()
	if p.Levels != [8]int{0: 1, 2: 2} || p.THAC0 != 16 || p.MaxHP-p.HP != 3 || g.Money != [7]int{1, 0, 0, 0, 200, 3} {
		t.Fatal("fighter training", p.Levels, p.THAC0, p.HP, p.MaxHP, g.Money)
	}
	g.Mem[0x6da8] = 0x72
	g.show = campKeys(t, "tyce")
	g.training()
	if p.XP != 3000 || p.Level != 2 || p.Cleric != 2 || p.THAC0 != 16 || g.Money != [7]int{1, 0, 0, 0, 0, 3} {
		t.Fatal("cleric training", p.XP, p.Levels, p.THAC0, g.Money)
	}
}

func TestTrainingLimits(t *testing.T) {
	for _, tc := range []struct{ race, str, level, want int }{
		{1, 16, 7, 0}, {1, 17, 7, 8}, {2, 17, 6, 0}, {2, 16, 6, 8}, {2, 19, 7, 0},
		{3, 17, 5, 0}, {3, 18, 5, 8}, {4, 17, 7, 0}, {5, 16, 4, 0}, {7, 18, 8, 0},
	} {
		p := Actor{Character: model.Character{Race: tc.race, Stats: [7]int{tc.str}, Levels: [8]int{2: tc.level}, XP: 125001}}
		if got := p.trainingMask(); got != tc.want {
			t.Errorf("fighter %+v: got mask %d", tc, got)
		}
	}
	p := Actor{Character: model.Character{Race: 4, Levels: [8]int{0: 5, 5: 6}, XP: 100000}}
	if p.trainingMask() != 0 {
		t.Fatal("half-elf cleric and capped mage eligible")
	}
}

func TestTrainingPreservesModifiers(t *testing.T) {
	g := newGame(1, nil)
	p := &Actor{Character: model.Character{Race: 7, Class: 2, Levels: [8]int{2: 6}, THAC0: 12, Drained: 2, LostHP: 9}}
	p.deriveLevels()
	p.Saves[0] -= 2
	g.promote(p, 8)
	if p.Attacks[0] != 3 || p.THAC0 != 11 || p.Saves != [5]int{8, 11, 12, 12, 13} || p.Drained != 1 || p.LostHP != 5 {
		t.Fatal(p.Attacks, p.THAC0, p.Saves, p.Drained, p.LostHP)
	}
}

func TestDeriveLevels(t *testing.T) {
	p := Actor{Character: model.Character{Race: 4, Levels: [8]int{0: 1, 5: 1}, Stats: [7]int{2: 17}}}
	p.deriveLevels()
	if p.Slots != [6]int{3, 0, 0, 1} || !p.Known[3] || !p.Known[11] || !p.Known[21] || p.Known[22] {
		t.Fatal("initial spellbook", p.Slots, p.Known)
	}
	p.Levels = [8]int{0: 4, 5: 6}
	p.deriveLevels()
	if p.Saves != [5]int{9, 11, 9, 13, 10} || p.Level != 6 || p.baseTHAC0() != 18 || !p.Known[22] || p.Slots != [6]int{5, 4, 0, 4, 2, 2} {
		t.Fatal("multiclass", p.Saves, p.Level, p.baseTHAC0(), p.Slots)
	}
	thief := Actor{Character: model.Character{Race: 1, Levels: [8]int{6: 1}, Stats: [7]int{3: 10}}}
	thief.deriveLevels()
	if thief.Skills != [8]int{11, 30, 25, 0, 5, 10, 75, 0} {
		t.Fatal(thief.Skills)
	}
	thief.Levels[6] = 9
	thief.deriveLevels()
	if thief.Saves != [5]int{11, 10, 10, 14, 11} || thief.Skills[7] != 40 || thief.baseTHAC0() != 16 {
		t.Fatal(thief.Saves, thief.Skills, thief.baseTHAC0())
	}
}

func TestGainHP(t *testing.T) {
	p := Actor{Character: model.Character{Class: 2, Levels: [8]int{2: 1}, Stats: [7]int{4: 18}}}
	g := game{rng: rand.New(rand.NewSource(1))}
	if got := g.gainHP(&p, 8); got != 10 || p.HP != 0 || p.MaxHP != 0 { // d10 rolls 2, raised to 6, plus 4
		t.Fatal(got, p.HP, p.MaxHP)
	}
	p.Class, p.Levels = 13, [8]int{2: 2, 5: 1}
	g.rng = rand.New(rand.NewSource(1))
	if got := g.gainHP(&p, 8); got != 3 { // fighter alone rolls 2, both contribute 2 CON, divide by 2
		t.Fatal(got)
	}
}
