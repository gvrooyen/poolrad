package engine

import (
	"fmt"

	"pool/internal/magic"
)

func (g *game) campCast() {
	a := g.Party[g.Selected]
	b := Battle{Actors: g.Party, rng: g.rng, camp: true, noMagic: g.Mem[0x49e5] != 0}
	ids := magic.ReadySpells(&a.Character, false)
	if !b.canCast(a) || len(ids) == 0 {
		g.text = a.Name + " cannot cast here."
		return
	}
	id := g.bookPick(a.Name+": cast", ids)
	g.text = ""
	if id == 0 {
		return
	}
	var targets []*Actor
	for _, p := range g.Party {
		if b.validSpellTarget(a, p, id) {
			targets = append(targets, p)
		}
	}
	if len(targets) == 0 {
		g.text = "No valid target."
		return
	}
	for i := 0; ; {
		t := targets[i]
		g.text = fmt.Sprintf("%s: %s\nOn %s   HP %d/%d", a.Name, magic.Spells[id].Name, t.Name, t.HP, t.MaxHP)
		if magic.Spells[id].Target == magic.Group {
			g.text = a.Name + ": " + magic.Spells[id].Name + " on party"
		}
		if magic.CountSpell(&a.Character, id) == 0 {
			g.text += "\nUse scroll"
		}
		switch g.choose("Cast", "Next", "Prev", "Exit") {
		case 0:
			b.spellID, b.target = id, t
			b.cast(a)
			g.text = b.Log
			return
		case 1:
			i = (i + 1) % len(targets)
		case 2:
			i = (i + len(targets) - 1) % len(targets)
		case 3:
			g.text = ""
			return
		}
	}
}
