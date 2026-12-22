package engine

import "slices"

// Zero means absent, -1 lasts until dispelled or broken. Save the original
// value for effects which change the character sheet rather than a roll.
type enchantment struct {
	Minutes, Power, Images int
	Old, Percent           int
	Enemy                  bool
}

func (a *Actor) active(id int) bool { return a.Effects[id].Minutes != 0 }

func (a *Actor) changeStrength(str, percent int) {
	table := itemTable(library.Items)
	old := a.gear(table, a.Items)
	a.Stats[0], a.Stats[6] = str, percent
	next := a.gear(table, a.Items)
	a.THAC0 += old.hit - next.hit
	a.Bonus[0] += next.bonus - old.bonus
}

func (a *Actor) removeMagic(id int) {
	if !a.active(id) {
		return
	}
	e := a.Effects[id]
	a.Effects[id] = enchantment{}
	switch id {
	case 10:
		a.Enemy = e.Enemy
	case 12, 35:
		a.changeStrength(e.Old, e.Percent)
	case 14:
		a.Stats[5] = e.Old
	case 21:
		a.Sleeping = 0
	case 28:
		for i, it := range a.Items {
			if it[0x3e] == 0x89 && it[0x2e] == 20 {
				if it[52] != 0 {
					_ = a.Ready(i)
				}
				a.Items = slices.Delete(a.Items, i, i+1)
				break
			}
		}
	case 36:
		a.HP, a.Dead, a.Enemy, a.Undead = 0, true, e.Enemy, e.Old
	}
}

func (a *Actor) tickMagic(minutes int) {
	for id := range a.Effects {
		e := &a.Effects[id]
		if e.Minutes <= 0 {
			continue
		}
		if e.Minutes <= minutes {
			a.removeMagic(id)
			if id == 26 && a.Poisoned {
				a.HP, a.Dead = 0, true
			}
		} else {
			e.Minutes -= minutes
		}
	}
	a.Sleeping = max(0, a.Sleeping-minutes)
}

func (a *Actor) helpless() bool {
	return a.Sleeping > 0 || a.active(23) || a.active(49) || a.active(27) || a.Effects[34].Power > 1
}

func (a *Actor) reveal() { a.removeMagic(30); a.removeMagic(50) }

func (a *Actor) hiddenFrom(attacker *Actor) bool {
	return attacker.Enemy != a.Enemy && (a.active(45) && a.initiative > 0 || (a.active(30) || a.active(50)) && !attacker.active(29))
}

func (a *Actor) speed(rate int) int {
	if a.active(48) {
		return rate * 2
	}
	if a.active(55) {
		return rate / 2
	}
	return rate
}

func (a *Actor) armorClass() int {
	ac := a.AC
	if a.active(19) {
		ac = min(ac, 3)
	}
	if a.active(38) {
		ac += 4
	}
	if a.active(34) {
		ac += 2
	}
	return ac
}

func (a *Actor) rollModifier() int {
	n := 0
	if a.active(38) {
		n -= 4
	}
	if a.active(44) {
		n -= 4
	}
	if a.active(42) {
		if a.Effects[42].Enemy == a.Enemy {
			n++
		} else {
			n--
		}
	}
	return n
}

func (a *Actor) toHit(t *Actor) int {
	need := a.THAC0 - t.armorClass() - a.hitBonus - a.rollModifier()
	if t.Kind == 1 && t.Size == 1 {
		if a.Traits[26] && slices.Contains([]string{"ORC", "ORC LEADER", "GOBLIN", "GOBLIN LEADER", "HOBGOBLIN", "HOBGOBLIN CHIEF", "GAGOOL", "MACE"}, t.Name) ||
			a.Traits[18] && slices.Contains([]string{"KOBOLD", "KOBOLD LEADER", "GOBLIN", "GOBLIN LEADER"}, t.Name) {
			need--
		}
	}
	if a.Kind == 1 && (t.Traits[47] && a.Size == 2 && slices.Contains([]string{"OGRE", "OGRE LEADER", "TROLL", "FIRE GIANT", "HILL GIANT", "FROST GIANT", "STONE GIANT", "CLOUD GIANT"}, a.Name) || t.Traits[48] && (a.Name == "BUGBEAR" || a.Name == "GNOLL")) {
		need += 4
	}
	if a.active(1) {
		need--
	}
	if a.active(2) {
		need++
	}
	return need
}

func (a *Actor) weaponDamage(n int) int {
	if a.active(33) {
		n -= n / 4
	}
	return n
}

func (b *Battle) saves(a, t *Actor, category, bonus int) bool {
	if category == 0 && (t.Traits[111] || t.Traits[125]) {
		return true
	}
	bonus += t.SaveBonus + t.rollModifier()
	if category == 0 && t.Traits[90] || (category == 2 || category == 4) && t.Traits[97] {
		for _, threshold := range []int{4, 7, 11, 14, 18} {
			if t.Stats[4] >= threshold {
				bonus++
			}
		}
	}
	if t.active(19) {
		bonus++
	}
	if a.Alignment%3 == 2 && (t.active(6) || t.active(16) || t.active(52)) || a.Alignment%3 == 0 && (t.active(7) || t.active(17) || t.active(53)) {
		bonus += 2
	}
	return b.roll(1, 20)+bonus >= t.Saves[category]
}

type cloud struct{ x, y, rounds int }

func (b *Battle) inCloud(x, y int) bool {
	for _, c := range b.clouds {
		if x >= c.x && x <= c.x+1 && y >= c.y && y <= c.y+1 {
			return true
		}
	}
	return false
}

func (b *Battle) breathe(a *Actor) {
	if a.HP <= 0 || a.ran || a.Undead != 0 || a.Traits[111] || a.Traits[125] || a.active(34) || !b.inCloud(a.X, a.Y) {
		return
	}
	e := enchantment{Minutes: 1, Power: 1}
	b.Log = a.Name + " coughs"
	if !b.saves(a, a, 0, 0) {
		e.Minutes, e.Power = b.roll(1, 4)+1, 2
		b.Log = a.Name + " chokes"
	}
	a.Effects[34] = e
}

func (b *Battle) advanceMagic() {
	for i := range b.clouds {
		b.clouds[i].rounds--
	}
	b.clouds = slices.DeleteFunc(b.clouds, func(c cloud) bool { return c.rounds <= 0 })
	for _, a := range b.Actors {
		a.tickMagic(1)
		b.breathe(a)
	}
}

func (b *Battle) canCast(a *Actor) bool {
	if b.noMagic || a.HP <= 0 || a.helpless() || a.active(34) || a.active(36) {
		return false
	}
	for _, t := range b.Actors {
		if t.active(25) && !t.ran && (a == t || !b.camp && missileDistance(a, t) <= 1) {
			return false
		}
	}
	return true
}
