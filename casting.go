package main

import (
	"fmt"
	"slices"
)

func (b *Battle) validSpellTarget(a, t *Actor, id int) bool {
	s := spells[id]
	level := s.power(a)
	if a.casting == 0 && a.countSpell(id) == 0 && a.scrollIndex(id) >= 0 {
		level = 6
	}
	if t.ran || t.hiddenFrom(a) || !b.camp && (missileDistance(a, t) > max(1, s.Range+s.ReachPerLevel*level) || !b.field.visible(a, t)) {
		return false
	}
	if s.Target == fallen {
		return t.Dead && t.Kind == 0 && (b.camp || b.at(t.X, t.Y) == nil)
	}
	if t.Dead || t.HP == 0 && id != 3 && id != 26 {
		return false
	}
	switch s.Target {
	case self:
		if a != t {
			return false
		}
	case foe:
		if a.Enemy == t.Enemy {
			return false
		}
	case ally, group:
		if a.Enemy != t.Enemy {
			return false
		}
	}
	switch id {
	case 3:
		return t.HP < t.MaxHP && t.recovery == 0 && (!t.Poisoned || t.active(26))
	case 10, 23, 49:
		return t.Kind <= 1 && t.Size <= 1 && !t.helpless()
	case 21:
		return !t.ImmuneSleep && t.Undead == 0 && !t.helpless() && t.Level <= 5
	case 26:
		return t.Poisoned
	case 27:
		return t.Kind == 14 && t.HP <= a.HP && !t.active(27)
	case 28:
		return len(t.Items) < 16
	case 56:
		return t.Drained > 0
	}
	return true
}

func (b *Battle) cast(a *Actor) bool {
	if !b.canCast(a) {
		return false
	}
	ready := a.readySpells(!b.camp)
	if b.spellID != 0 {
		if b.target == nil || !slices.Contains(ready, b.spellID) || !b.validSpellTarget(a, b.target, b.spellID) {
			return false
		}
		b.beginCast(a, b.target, b.spellID)
		return true
	}
	// Quick: heal the most wounded ally in reach, then prefer the nearest
	// viable enemy. Never centre a damaging area over friendly creatures.
	for _, id := range []int{3, 21, 47, 34, 23, 49, 15, 20, 9, 4, 10, 33, 55, 19, 32, 42} {
		if !slices.Contains(ready, id) || a.countSpell(id) == 0 || a.active(id) {
			continue
		}
		var best *Actor
		for _, t := range b.Actors {
			if !b.validSpellTarget(a, t, id) {
				continue
			}
			if id == 47 || id == 34 || id == 21 {
				if slices.ContainsFunc(b.area(a, t, id), func(p *Actor) bool { return p.Enemy == a.Enemy }) {
					continue
				}
			}
			if best == nil || id == 3 && t.MaxHP-t.HP > best.MaxHP-best.HP || id != 3 && missileDistance(a, t) < missileDistance(a, best) {
				best = t
			}
		}
		if best != nil {
			b.beginCast(a, best, id)
			return true
		}
	}
	return false
}

func (b *Battle) area(a, center *Actor, id int) []*Actor {
	s := spells[id]
	radius := 0
	switch id {
	case 21, 41, 46, 50, 52, 53:
		radius = 1
	case 1, 2, 48, 55:
		radius = 2
	case 47:
		radius = 3
		if b.outdoors {
			radius = 2
		}
	case 42:
		radius = 6
	case 27, 34, 36:
	case 51:
		return b.bolt(a, center)
	default:
		return []*Actor{center}
	}
	var targets []*Actor
	budget := s.power(a)
	if id == 27 {
		budget = a.HP
	}
	for _, t := range b.Actors {
		if t.ran || t.HP <= 0 && id != 36 {
			continue
		}
		if s.Target == group && t.Enemy != a.Enemy || (id == 2 || id == 55) && t.Enemy == a.Enemy {
			continue
		}
		switch id {
		case 27:
			if t.Kind != 14 || t.HP > budget {
				continue
			}
			budget -= t.HP
		case 36:
			if !t.Dead || t.Kind != 0 || !b.camp && b.at(t.X, t.Y) != nil {
				continue
			}
		case 34:
			if t.X < center.X || t.Y < center.Y || t.X > center.X+1 || t.Y > center.Y+1 {
				continue
			}
		default:
			if !b.camp && (missileDistance(center, t) > radius || !b.field.visible(center, t)) {
				continue
			}
			if b.camp && s.Target != group && id != 42 && t != center {
				continue
			}
		}
		if id == 1 && !b.camp && slices.ContainsFunc(b.Actors, func(p *Actor) bool { return p.Enemy != a.Enemy && p.HP > 0 && !p.ran && missileDistance(t, p) == 1 }) {
			continue
		}
		if id == 48 || id == 55 || id == 36 {
			if budget == 0 {
				break
			}
			budget--
		}
		targets = append(targets, t)
	}
	return targets
}

// A bolt continues past its first victim, retracing the line on a bounce.
func (b *Battle) bolt(a, t *Actor) []*Actor {
	out := []*Actor{t}
	dx, dy := t.X-a.X, t.Y-a.Y
	n := max(absInt(dx), absInt(dy))
	if n == 0 {
		return out
	}
	x, y, dir, i := t.X, t.Y, 1, 0
	for left := 16; left >= 2; {
		i += dir
		nx, ny := t.X+roundStep(i*dx, n), t.Y+roundStep(i*dy, n)
		left -= 2
		if x != nx && y != ny {
			left--
		}
		if left < 0 || !inBattle(nx, ny) || b.field[ny][nx] == 0 {
			break
		}
		x, y = nx, ny
		if !b.field.open(x, y) {
			dir = -dir
			continue
		}
		if p := b.at(x, y); p != nil {
			out = append(out, p)
		}
	}
	return out
}

func roundStep(v, n int) int {
	if v < 0 {
		return -((-v + n/2) / n)
	}
	return (v + n/2) / n
}

// Casting time in initiative steps (DOS time divided by three). A hit
// between selection and release costs the memorized copy and the turn.
var castDelay = [57]int{1: 3, 2: 3, 3: 1, 4: 1, 6: 1, 7: 1, 8: 3, 23: 1, 24: 1, 25: 1, 27: 1, 28: 1, 36: 3, 37: 3, 38: 3, 40: 33, 41: 1, 42: 2, 43: 2, 44: 2, 46: 1, 47: 1, 48: 1, 49: 1, 50: 1, 51: 1, 52: 1, 53: 1, 54: 1, 55: 1, 56: 2}

func (b *Battle) beginCast(a, t *Actor, id int) {
	a.readingScroll = !a.spendSpell(id)
	if a.readingScroll {
		i := a.scrollIndex(id)
		a.consumeScroll(i, slices.Index(a.Items[i][0x3c:], byte(id)))
	}
	if !b.camp && castDelay[id] > 0 {
		a.initiative = max(1, a.priority-castDelay[id])
		a.casting, a.castTarget = id, t
		b.Log = a.Name + " begins casting " + spells[id].Name
		return
	}
	b.resolve(a, t, id)
	a.readingScroll = false
}

func (b *Battle) resolve(a, center *Actor, id int) {
	s := spells[id]
	level := s.power(a)
	b.Log = a.Name + " casts " + s.Name
	if !b.camp {
		projectile := -1
		if s.Target == foe {
			a.reveal()
			if s.Range > 0 {
				projectile = 5
				switch id {
				case 47:
					playSound(11)
				case 51:
					playSound(8)
				default:
					playSound(2)
				}
			}
		}
		b.animate(a, center, projectile)
	}
	targets := b.area(a, center, id)
	damage, pool := 0, 0
	switch id {
	case 4:
		damage = b.roll(1, 8)
	case 9:
		damage = level
	case 15:
		damage = b.roll(level/2, 4) + level/2
	case 20:
		damage = level + b.roll(1, 8)
	case 21:
		pool = b.roll(4, 4)
	case 34:
		b.clouds = append(b.clouds, cloud{center.X, center.Y, level})
	case 47, 51:
		damage = b.roll(level, 6)
	}
	count := 0
	for _, t := range targets {
		if (id == 10 || id == 21) && (t.Traits[107] && b.roll(1, 100) <= 90 || t.Traits[124] && b.roll(1, 100) <= 30) {
			b.Log = t.Name + " resists"
			continue
		}
		if t.Traits[125] && (id == 10 || id == 21 || id == 23 || id == 49) || t.Traits[108] && (id == 10 || id == 21) || (t.Traits[109] || t.Traits[111]) && (id == 23 || id == 49) || t.Traits[106] && b.roll(1, 100) <= 15 {
			b.Log = t.Name + " resists"
			continue
		}
		if s.Range < 0 {
			r := b.roll(1, 20)
			if r == 1 || r != 20 && r < a.toHit(t) {
				b.Log = a.Name + " misses " + t.Name
				continue
			}
		}
		if id == 21 {
			if t.ImmuneSleep || t.Undead != 0 || t.helpless() || t.Level > 5 || t.Level == 5 && t.Race != 0 {
				continue
			}
			cost := [...]int{1, 1, 2, 4, 6, 10}[t.Level]
			if pool < cost {
				continue
			}
			pool -= cost
		}
		switch id {
		case 10, 13, 23, 33, 38, 40, 44, 49:
			bonus := 0
			if id == 23 {
				bonus = -2
			} else if id == 49 {
				bonus = -3
			}
			if b.saves(a, t, 4, bonus) {
				b.Log = t.Name + " saves"
				continue
			}
		}
		if damage > 0 || id == 15 {
			b.spellDamage(a, t, id, damage)
		} else {
			b.applyMagic(a, t, id, level)
		}
		count++
	}
	if count > 1 || id == 21 {
		b.Log = fmt.Sprintf("%s casts %s on %d", a.Name, s.Name, count)
	}
}

func (b *Battle) spellDamage(a, t *Actor, id, damage int) {
	if t.HP <= 0 {
		return
	}
	if id == 15 && t.Traits[91] || (id == 9 || id == 47) && t.Traits[112] {
		b.Log = t.Name + " is immune"
		return
	}
	if id == 15 && t.active(19) {
		b.Log = "Shield blocks Magic Missile"
		return
	}
	if id != 47 && id != 51 && t.active(32) {
		e := &t.Effects[32]
		if b.roll(1, 1+e.Images) > 1 {
			e.Images--
			if e.Images == 0 {
				t.removeMagic(32)
			}
			b.Log = t.Name + " loses an image"
			return
		}
	}
	bonus := 0
	if (id == 9 || id == 47) && t.Traits[93] || (id == 20 || id == 51) && t.Traits[114] {
		damage /= 2
	}
	if (id == 9 || id == 47) && t.Traits[113] {
		damage = max(a.Mage, damage-a.Mage)
	}
	if (id == 9 || id == 47) && t.active(24) {
		damage /= 2
		bonus = 3
	}
	if (id == 47 || id == 51) && b.saves(a, t, 4, bonus) {
		damage /= 2
	}
	b.hurt(a, t, damage)
	if t.HP > 0 {
		playSound(3)
		b.effect(t, 9)
	}
}
