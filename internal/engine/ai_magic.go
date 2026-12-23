package engine

import (
	"image"
	"slices"

	"pool/internal/model"
)

// START.EXE DS:31FA + 16*id, bytes 13..15. Hostility is independent of
// manual target restrictions (notably Dispel Magic), and the AI safety
// radius isn't necessarily the radius of the effect (Curse, Slow, Bolt).
var aiSpells = [68]struct{ priority, hostile, radius int }{
	1: {2, 0, 0}, 2: {3, 1, 0}, 3: {1, 0, 0}, 4: {2, 1, 0},
	6: {1, 0, 0}, 7: {2, 0, 0}, 9: {4, 1, 0}, 10: {6, 1, 0},
	13: {0, 1, 0}, 15: {6, 1, 0}, 16: {1, 0, 0}, 17: {2, 0, 0},
	19: {3, 0, 0}, 20: {4, 1, 0}, 21: {7, 1, 1}, 23: {7, 1, 0},
	24: {2, 0, 0}, 25: {4, 1, 1}, 27: {0, 1, 0}, 28: {1, 0, 0},
	29: {1, 0, 0}, 30: {2, 0, 0}, 32: {3, 0, 0}, 33: {2, 1, 0},
	34: {7, 1, 1}, 36: {2, 0, 0}, 38: {3, 1, 0}, 40: {4, 1, 0},
	41: {5, 1, 1}, 42: {6, 0, 0}, 44: {4, 1, 0}, 45: {2, 0, 0},
	46: {2, 1, 1}, 47: {7, 1, 3}, 48: {3, 0, 0}, 49: {6, 1, 0},
	50: {1, 0, 0}, 51: {7, 1, 0}, 52: {1, 0, 0}, 53: {2, 0, 0},
	54: {3, 0, 0}, 55: {5, 1, 0}, 57: {3, 0, 0}, 58: {1, 0, 0},
	59: {1, 0, 0}, 60: {7, 1, 0}, 61: {7, 1, 0}, 62: {1, 0, 0},
	63: {2, 0, 0}, 64: {7, 1, 3}, 65: {6, 1, 0},
}

func aiReach(a *Actor, id int) int {
	if id >= len(spells) {
		// Item-only records are class 2, level 12 for range calculations.
		return [68]int{60: 4 + 4*12, 61: 6, 64: 7, 65: 12}[id]
	}
	s := spells[id]
	return max(1, s.Range+s.ReachPerLevel*s.power(a))
}

// FUN_3aae_1bf8 scans clockwise from north, then the caster's square.
func (b *Battle) aiPatient(a *Actor) *Actor {
	var wounded, body *Actor
	for _, d := range append(compass[:], image.Point{}) {
		x, y := a.X+d.X, a.Y+d.Y
		if !inBattle(x, y) {
			continue
		}
		if t := b.at(x, y); t != nil {
			if t.Enemy == a.Enemy && t.HP < t.MaxHP && (wounded == nil || t.HP < wounded.HP || t == a && 2*t.HP < t.MaxHP) {
				wounded = t
			}
		} else if b.field[y][x] == 31 {
			for _, t := range b.Actors {
				if t.HP == 0 && !t.Dead && !t.Stoned && !t.ran && t.X == x && t.Y == y {
					body = t // no side check; the last matching body wins
				}
			}
		}
	}
	if body != nil && (wounded == nil || wounded.HP >= 8) {
		return body
	}
	return wounded
}

func (b *Battle) aiUnsafe(a, center *Actor, radius int) bool {
	if radius == 0 {
		return false
	}
	for _, t := range b.Actors {
		if t.Enemy == a.Enemy && t.HP > 0 && !t.ran && missileDistance(center, t) <= radius && b.field.visible(center, t) {
			return true
		}
	}
	return false
}

// FUN_3334_02eb checks every possible centre, not just a chosen one.
func (b *Battle) aiAccept(a *Actor, id, priority int) bool {
	if id >= len(aiSpells) || aiSpells[id].priority < priority {
		return false
	}
	if aiSpells[id].hostile == 0 && (id != 3 || b.aiPatient(a) != nil) {
		return true
	}
	// Even Cure Light Wounds falls through here when nobody needs it.
	list := b.opponents(a, aiReach(a, id), false)
	for _, t := range list {
		if b.aiUnsafe(a, t, aiSpells[id].radius) {
			return false
		}
	}
	return len(list) != 0
}

// FUN_3aae_1e16 runs at release, not when the spell is queued.
func (b *Battle) aiPick(a *Actor, id int) *Actor {
	if id == 3 {
		return b.aiPatient(a)
	}
	if aiSpells[id].hostile == 0 || id == 27 { // mode 240 ignores the picker
		return a
	}
	reach := aiReach(a, id)
	for range 20 {
		t := b.findTarget(a, reach, false, true)
		if t == nil || b.aiUnsafe(a, t, aiSpells[id].radius) {
			continue
		}
		if t.helpless() && (id == 21 || id == 23 || id == 49 || id == 61) {
			continue
		}
		return t
	}
	return nil
}

// autoResolve forgets a memorised spell even if all picks fail. Hold
// Person loses duplicate picks, and applies the saves in reverse order.
func (b *Battle) autoResolve(a *Actor, id int) {
	n := 1
	if id == 23 {
		n = 3
	} else if id == 49 {
		n = 4
	}
	var picks []*Actor
	for range n {
		if t := b.aiPick(a, id); t != nil && !slices.Contains(picks, t) {
			picks = append(picks, t)
		}
	}
	if !a.readingScroll {
		a.spendSpell(id)
	}
	if len(picks) == 0 {
		b.Log = "Spell Aborted"
		return
	}
	if id >= len(spells) {
		b.aiItemEffect(a, picks[0], id)
	} else if n > 1 {
		slices.Reverse(picks)
		b.resolveTargets(a, picks[0], id, picks)
	} else {
		b.resolve(a, picks[0], id)
	}
}

// FUN_3334_03e4. Items compete in inventory order, without random picks.
func (b *Battle) aiUseItem(a *Actor, passes int) bool {
	table := library.Items
	for pass := range passes {
		for i, it := range a.Items {
			if it[0x34] == 0 || it[0x3d] == 0 || it[0x3e] >= 0x80 {
				continue
			}
			definition := table.Entry(it)
			if definition == nil || definition[0] >= 11 && definition[0] <= 13 {
				continue
			}
			id := int(it[0x3d])
			if id > 0x38 {
				id -= 0x17
			}
			if !b.aiAccept(a, id, 7-pass) {
				continue
			}
			switch {
			case it[0x3c] > 1:
				a.Items[i][0x3c]--
			case it[0x39] > 1:
				a.Items[i][0x39]--
			default:
				a.changeGear(table, slices.Delete(slices.Clone(a.Items), i, i+1))
			}
			b.Log = a.Name + " uses " + it.Name()
			a.readingScroll = true // ordinary spells from items use level six
			b.autoResolve(a, id)
			a.readingScroll = false
			return true
		}
	}
	return false
}

// The item-only spell records have no names or memorised spell slots.
// Reuse the corresponding timed effects and damage handlers.
func (b *Battle) aiItemEffect(a, t *Actor, id int) {
	if aiSpells[id].hostile != 0 {
		a.reveal()
		b.animate(a, t, 5)
	}
	switch id {
	case 57: // Potion of Speed
		if t.active(55) {
			t.removeMagic(55)
		} else {
			t.Effects[48] = model.Enchantment{Minutes: b.roll(5, 4), Power: 12}
		}
	case 58: // Keoghtum's Ointment
		if t.Poisoned {
			t.Poisoned = false
			t.removeMagic(26)
		} else if t.active(40) {
			t.removeMagic(40)
		} else {
			t.HP = min(t.MaxHP, t.HP+8+b.roll(1, 4))
		}
	case 59:
		t.removeMagic(35)
		t.Effects[35] = model.Enchantment{Minutes: 40 + 10*b.roll(1, 4), Power: 12, Old: t.Stats[0], Percent: t.Stats[6]}
		t.changeStrength(21, 0)
	case 60: // Javelin of Lightning: only the first hit gets the extra die.
		damage := 20 + b.roll(1, 6)
		for _, victim := range b.boltPath(a, t, 3) {
			b.spellDamage(a, victim, 51, damage)
			damage = 20
		}
	case 61: // Wand of Paralyzation skips Hold Person's humanoid test.
		duration := b.roll(5, 4)
		if !b.saves(a, t, 0, 0) && !t.Traits[109] {
			t.Effects[23] = model.Enchantment{Minutes: duration, Power: 12}
		}
	case 62:
		t.HP = min(t.MaxHP, t.HP+2+b.roll(2, 4))
	case 63:
		t.Effects[30] = model.Enchantment{Minutes: 10 * b.roll(2, 10), Power: 12}
	case 64: // Necklace of Missiles
		damage := b.roll(2*b.roll(1, 3)+1, 6)
		for _, victim := range b.area(a, t, 47) {
			b.spellDamage(a, victim, 47, damage)
		}
	case 65: // Wand of Magic Missiles is not stopped by Shield.
		b.spellDamage(a, t, id, 2+b.roll(2, 4))
	}
}

// FUN_3334_000f, between morale and weapon selection. Each d7 belongs
// to the start of its routine, before even checking for an empty list.
func (b *Battle) autoMagic(a *Actor) bool {
	passes := b.roll(1, 7)
	enemies := false
	blocked := a.active(34) || a.helpless()
	for _, t := range b.Actors {
		if !t.ran && t.HP > 0 && t.Enemy != a.Enemy {
			enemies = true
		}
		if !t.ran && t.active(25) && missileDistance(a, t) <= 1 {
			blocked = true
		}
	}
	if !blocked && enemies && !b.noMagic && b.aiUseItem(a, passes) {
		// Ending the turn cancels a queued spell without forgetting it.
		a.casting, a.castTarget, a.autoCast = 0, nil, false
		return true
	}
	if a.casting != 0 {
		b.releaseSpell(a)
		return true
	}
	if a.Cleric > 0 && !a.usedTurn {
		for _, t := range b.opponents(a, 255, false) {
			if !t.turned && t.Undead > 0 {
				b.turnUndead(a)
				return true
			}
		}
	}
	passes = b.roll(1, 7)
	if blocked || a.hitThisRound || !enemies || a.Morale < 0x80 && !b.quickMagic {
		return false
	}
	var slots []byte
	for _, v := range a.Spells {
		if v != 0 {
			slots = append(slots, v) // duplicates and still-to-learn slots included
		}
	}
	if len(slots) == 0 {
		return false
	}
	for pass := range passes {
		for range 3 {
			id := int(slots[b.roll(1, len(slots))-1])
			if id >= len(spells) || !b.aiAccept(a, id, 7-pass) {
				continue
			}
			// All camp-only records have zero AI priority.
			if castDelay[id] == 0 {
				b.autoResolve(a, id)
			} else {
				a.initiative = max(1, a.priority-castDelay[id])
				a.casting, a.castTarget = id, nil
				b.Log = a.Name + " begins casting " + spells[id].Name
			}
			return true
		}
	}
	return false
}
