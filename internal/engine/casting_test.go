package engine

import (
	"testing"

	"pool/internal/magic"
	"pool/internal/model"
)

func TestFireballSavesAndImmunity(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 100, Mage: 6}}
	b, center := missileBattle(a)
	center.X, center.Saves[4] = 5, 21
	ally, saved, immune := *center, *center, *center
	ally.X, ally.Enemy = 4, false
	saved.X, saved.Saves[4] = 6, 1
	immune.Y, immune.Traits[112] = 1, true
	b.Actors = append(b.Actors, &ally, &saved, &immune)
	b.resolve(a, center, 47)
	d := 100 - center.HP
	if d < 6 || d > 36 || ally.HP != center.HP || saved.HP != 100-d/2 || immune.HP != 100 || a.HP != 100 {
		t.Fatal("fireball HP:", center.HP, ally.HP, saved.HP, immune.HP, a.HP)
	}
}

func TestInterruptCast(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 20, Mage: 6, Spells: [21]byte{47}}, priority: 7}
	b, target := missileBattle(a)
	b.spellID, b.target = 47, target
	if !b.cast(a) || a.initiative != 6 || a.casting != 47 || target.HP != 100 {
		t.Fatal("expected pending fireball")
	}
	b.hurt(target, a, 1)
	if a.casting != 0 || a.castTarget != nil || a.initiative != 0 || magic.CountSpell(&a.Character, 47) != 0 {
		t.Fatal("interruption must cost the spell and turn")
	}
}

func TestCloudExposure(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 20, Mage: 2}}
	b, target := missileBattle(a)
	undead := &Actor{Character: model.Character{X: 4, Y: 1, HP: 20, Undead: 1}}
	b.Actors = append(b.Actors, undead)
	b.resolve(a, target, 34)
	if !target.Active(34) || undead.Active(34) || !b.inCloud(4, 1) || b.inCloud(5, 1) {
		t.Fatal("incorrect cloud footprint or immunity")
	}
	a.X = 4
	b.advanceMagic()
	if b.canCast(a) {
		t.Fatal("entering cloud must prevent casting")
	}
	b.advanceMagic()
	if b.inCloud(4, 0) || !b.canCast(a) {
		t.Fatal("cloud or coughing outlasted duration")
	}
}

func TestScrollRestoration(t *testing.T) {
	g := newGame(1, campKeys(t, "1e1c"))
	p := g.Party[2]
	g.Selected = 2
	p.Spells = [21]byte{}
	p.Items = []model.Item{{0x2e: 62, 0x34: 1, 0x3c: 56}}
	p.Drained, p.LostHP = 1, 7
	hp, level := p.HP, p.Level
	g.campCast()
	if len(p.Items) != 1 || p.Drained != 1 {
		t.Fatal("cancel consumed scroll")
	}
	g.campCast()
	if len(p.Items) != 0 || p.Drained != 0 || p.HP != hp+7 || p.Level != level+1 || p.Cleric != level+1 {
		t.Fatal("restoration failed", p.Level, p.Cleric, p.HP, p.Drained)
	}
}

func TestShieldDuration(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 50, Mage: 4}}
	b, enemy := missileBattle(a)
	b.resolve(a, a, 19)
	a.tickMagic(19)
	b.spellDamage(enemy, a, 15, 7)
	if a.HP != 50 {
		t.Fatal("shield expired early")
	}
	b.advanceMagic()
	b.spellDamage(enemy, a, 15, 7)
	if a.HP != 43 {
		t.Fatal("shield did not expire")
	}
}
