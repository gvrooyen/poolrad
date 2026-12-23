package engine

import (
	"slices"
	"testing"

	"pool/internal/magic"
	"pool/internal/model"
)

func campKeys(t *testing.T, keys string) func(*game) string {
	return func(g *game) string {
		t.Helper()
		if keys == "" {
			t.Fatal("unexpected prompt:", g.text, g.options)
		}
		k := keys[:1]
		keys = keys[1:]
		return k
	}
}

func TestCampMemorize(t *testing.T) {
	g := newGame(1, campKeys(t, "nnmm1enmem1eyrree"))
	p := g.Party[2]
	magic.SpendSpell(&p.Character, 3)
	if g.campMenu() || g.Selected != 2 || magic.CountSpell(&p.Character, 1) != 1 || magic.CountSpell(&p.Character, 3) != 4 {
		t.Fatal("expected one Bless and four ready cures", p.Spells)
	}
	if g.Mem[0x49c9] != 4 || g.Mem[0x49c8] != 1 || g.Mem[0x49c7] != 5 {
		t.Fatal("incorrect default duration", g.Mem[0x49c7:0x49ca])
	}
}

func TestMemorizeLimitsAndPartialRest(t *testing.T) {
	g := newGame(1, nil)
	p := g.Party[4]
	if magic.Memorize(&p.Character, 21) || magic.Memorize(&p.Character, 56) {
		t.Fatal("accepted a spell with no available slot")
	}
	if !magic.SpendSpell(&p.Character, 21) || !magic.Memorize(&p.Character, 21) {
		t.Fatal("could not replace a spent spell")
	}
	if magic.Memorize(&p.Character, 21) || magic.CountSpell(&p.Character, 21) != 2 {
		t.Fatal("ready and pending must both use slots", p.Spells)
	}
	if !magic.Memorize(&p.Character, 31) || !slices.Equal(magic.Pending(&p.Character, false), []int{21, 31}) {
		t.Fatal("wrong preparation order", p.Spells)
	}
	healing := 0
	g.rest(255, &healing)
	if magic.CountSpell(&p.Character, 21) != 3 || magic.CountSpell(&p.Character, 31) != 0 {
		t.Fatal("first spell should be ready", p.Spells)
	}
	g.rest(30, &healing)
	if magic.CountSpell(&p.Character, 31) != 0 {
		t.Fatal("second rest skipped base time")
	}
	g.clearPending()
	if len(magic.Pending(&p.Character, false)) != 0 || magic.CountSpell(&p.Character, 21) != 3 {
		t.Fatal("camp exit removed wrong spells")
	}
}

func TestScribeBeforeMemorization(t *testing.T) {
	g := newGame(1, nil)
	p := g.Party[4]
	p.Slots[5] = 1
	p.Items = []model.Item{{0x2e: 61, 0x30: 211, 0x35: 1, 0x3c: 47, 0x3d: 48}, {0x2e: 61, 0x3c: 47}, {0x3c: 200}}
	if !slices.Equal(magic.Copyable(&p.Character), []int{47}) {
		t.Fatal("hidden scroll was readable")
	}
	p.Effects[18].Minutes = 2
	if !slices.Equal(magic.Copyable(&p.Character), []int{47, 48}) {
		t.Fatal("Read Magic failed")
	}
	magic.MarkScroll(&p.Character, 47)
	if !slices.Equal(magic.Copyable(&p.Character), []int{48}) || !magic.Memorize(&p.Character, 31) {
		t.Fatal("duplicate scribe or no slot for Knock")
	}
	if _, need := magic.Preparation(&p.Character); need != 435 {
		t.Fatal(need)
	}
	healing := 0
	g.rest(405, &healing)
	if !p.Known[47] || magic.CountSpell(&p.Character, 31) != 0 || p.Items[0][0x30] != 210 || p.Items[0][0x35] != 0 || p.Active(18) {
		t.Fatal("scribe did not finish first")
	}
	magic.MarkScroll(&p.Character, 48)
	g.rest(435, &healing)
	g.clearPending()
	if len(p.Items) != 2 || p.Items[1][0x3c] != 200 || !p.Known[48] || magic.CountSpell(&p.Character, 31) != 1 {
		t.Fatal("scroll consumption or charge corruption", p.Items)
	}
}

func TestCampHealingInterruption(t *testing.T) {
	g := newGame(1, nil)
	p := g.Party[0]
	p.HP = p.MaxHP - 2
	healing := 0
	g.rest(1430, &healing)
	g.Mem[0x6dd2], g.Mem[0x6dd3] = 2, 100
	if g.rest(5, &healing) || p.HP != p.MaxHP-2 || !g.rest(60, &healing) || p.HP != p.MaxHP-1 || healing != 0 || g.Mem[0x49ca] != 1 {
		t.Fatal("healing or encounter did not carry across rests")
	}
}

func TestCampKnock(t *testing.T) {
	g := newGame(1, campKeys(t, "k"))
	g.Geo = make([]byte, 1026)
	g.Geo[2], g.Geo[770] = 16, 2
	p := g.Party[4]
	p.Spells[0] = 31
	p.Effects[18].Minutes = 2
	g.advance(false)
	if g.Mem[posY] != 15 || g.Geo[770] != 2 || magic.CountSpell(&p.Character, 31) != 0 || p.Effects[18].Minutes != 1 {
		t.Fatal("Knock should spend one spell, move and leave the lock intact")
	}
}

func TestTrainingSpells(t *testing.T) {
	g := newGame(1, campKeys(t, "tne"))
	g.Mem[0x6da8] = 0x71
	g.Selected = 4
	p := g.Party[4]
	p.XP = thresholds[5][5]
	g.Money[3] = 2000
	funds := g.Money
	g.training()
	if g.Money != funds || p.Level != 4 || p.Mage != 4 {
		t.Fatal("cancelling training charged funds or changed level")
	}
	g.show = campKeys(t, "tye1ce") // once confirmed, Exit repeats the spell pick
	g.training()
	if p.Mage != 5 || !p.Known[10] || p.Slots != [6]int{0, 0, 0, 4, 2, 1} {
		t.Fatal("mage progression", p.Mage, p.Slots)
	}
	c := g.Party[2]
	g.Mem[0x6da8] = 0x72
	g.Selected = 2
	c.XP = thresholds[0][6]
	g.show = campKeys(t, "tyce")
	g.training()
	if c.Cleric != 6 || c.Slots != [6]int{5, 5, 3} || !c.Known[42] || c.Known[56] {
		t.Fatal("cleric progression", c.Cleric, c.Slots)
	}
}
