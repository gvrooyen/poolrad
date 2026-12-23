package engine

import (
	"fmt"
	"slices"

	"pool/internal/audio"
	"pool/internal/combat"
	"pool/internal/magic"
)

func (b *Battle) validSpellTarget(a, t *Actor, id int) bool {
	s := magic.Spells[id]
	level := s.Power(&a.Character, a.readingScroll)
	if a.casting == 0 && magic.CountSpell(&a.Character, id) == 0 && magic.ScrollIndex(&a.Character, id) >= 0 {
		level = 6
	}
	if t.ran || t.hiddenFrom(a) || !b.camp && (missileDistance(a, t) > max(1, s.Range+s.ReachPerLevel*level) || !b.field.Visible(a.footprint(), t.footprint())) {
		return false
	}
	if s.Target == magic.Fallen {
		return t.Dead && t.Kind == 0 && (b.camp || b.at(t.X, t.Y) == nil)
	}
	if t.Stoned || t.Dead || t.HP == 0 && id != 3 && id != 26 {
		return false
	}
	switch s.Target {
	case magic.Self:
		if a != t {
			return false
		}
	case magic.Foe:
		if a.Enemy == t.Enemy {
			return false
		}
	case magic.Ally, magic.Group:
		if a.Enemy != t.Enemy {
			return false
		}
	}
	switch id {
	case 3:
		return t.HP < t.MaxHP && t.recovery == 0 && (!t.Poisoned || t.Active(26))
	case 10, 23, 49:
		return t.Kind <= 1 && t.Size <= 1 && !magic.Helpless(&t.Character)
	case 21:
		return !t.ImmuneSleep && t.Undead == 0 && !magic.Helpless(&t.Character) && t.Level <= 5
	case 26:
		return t.Poisoned
	case 27:
		return t.Kind == 14 && t.HP <= a.HP && !t.Active(27)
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
	ready := magic.ReadySpells(&a.Character, !b.camp)
	if b.target == nil || !slices.Contains(ready, b.spellID) || !b.validSpellTarget(a, b.target, b.spellID) {
		return false
	}
	b.beginCast(a, b.target, b.spellID)
	return true
}

func (b *Battle) area(a, center *Actor, id int) []*Actor {
	s := magic.Spells[id]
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
	budget := s.Power(&a.Character, a.readingScroll)
	if id == 27 {
		budget = a.HP
	}
	for _, t := range b.Actors {
		if t.ran || t.HP <= 0 && id != 36 {
			continue
		}
		if s.Target == magic.Group && t.Enemy != a.Enemy || (id == 2 || id == 55) && t.Enemy == a.Enemy {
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
			if !b.camp && (missileDistance(center, t) > radius || !b.field.Visible(center.footprint(), t.footprint())) {
				continue
			}
			if b.camp && s.Target != magic.Group && id != 42 && t != center {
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
	return b.boltPath(a, t, 8)
}

func (b *Battle) boltPath(a, t *Actor, length int) []*Actor {
	out := []*Actor{t}
	dx, dy := t.X-a.X, t.Y-a.Y
	n := max(absInt(dx), absInt(dy))
	if n == 0 {
		return out
	}
	x, y, dir, i := t.X, t.Y, 1, 0
	for left := 2 * length; left >= 2; {
		i += dir
		nx, ny := t.X+roundStep(i*dx, n), t.Y+roundStep(i*dy, n)
		left -= 2
		if x != nx && y != ny {
			left--
		}
		if left < 0 || !combat.InBounds(nx, ny) || b.field[ny][nx] == 0 {
			break
		}
		x, y = nx, ny
		if !b.field.Open(x, y) {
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

func (b *Battle) beginCast(a, t *Actor, id int) {
	a.readingScroll = !magic.SpendSpell(&a.Character, id)
	if a.readingScroll {
		i := magic.ScrollIndex(&a.Character, id)
		magic.ConsumeScroll(&a.Character, i, slices.Index(a.Items[i][0x3c:], byte(id)))
	}
	if !b.camp && magic.CastDelay[id] > 0 {
		a.initiative = max(1, a.priority-magic.CastDelay[id])
		a.casting, a.castTarget = id, t
		b.Log = a.Name + " begins casting " + magic.Spells[id].Name
		return
	}
	b.resolve(a, t, id)
	a.readingScroll = false
}

func (b *Battle) resolve(a, center *Actor, id int) {
	b.resolveTargets(a, center, id, nil)
}

func (b *Battle) resolveTargets(a, center *Actor, id int, targets []*Actor) {
	s := magic.Spells[id]
	level := s.Power(&a.Character, a.readingScroll)
	b.Log = a.Name + " casts " + s.Name
	if !b.camp {
		projectile := -1
		if s.Target == magic.Foe {
			a.reveal()
			if s.Range > 0 {
				projectile = 5
				switch id {
				case 47:
					audio.Play(audio.Fireball)
				case 51:
					audio.Play(audio.Lightning)
				default:
					audio.Play(audio.Cast)
				}
			}
		}
		b.animate(a, center, projectile)
	}
	if targets == nil {
		targets = b.area(a, center, id)
	}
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
		if (id == 10 || id == 23 || id == 49) && (t.Kind > 1 || t.Size > 1) {
			b.Log = t.Name + " is unaffected"
			continue
		}
		if (id == 10 || id == 21) && (t.Traits[107] && b.roll(1, 100) <= 90 || t.Traits[124] && b.roll(1, 100) <= 30) {
			b.Log = t.Name + " resists"
			continue
		}
		if t.Traits[125] && (id == 10 || id == 21 || id == 23 || id == 49) || t.Traits[108] && (id == 10 || id == 21) || (t.Traits[109] || t.Traits[111]) && (id == 23 || id == 49) || b.resistsMagic(t, level) {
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
			if t.ImmuneSleep || t.Undead != 0 || magic.Helpless(&t.Character) || t.Level > 5 || t.Level == 5 && t.Race != 0 {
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
			if id == 23 || id == 49 {
				bonus = min(0, len(targets)-3)
				if id == 49 && len(targets) == 1 {
					bonus = -3
				}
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
	if id == 15 && t.Active(19) {
		b.Log = "Shield blocks Magic Missile"
		return
	}
	if t.Active(32) {
		e := &t.Effects[32]
		if b.roll(1, 1+e.Images) > 1 && id != 47 && id != 51 {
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
	if (id == 9 || id == 47) && t.Active(24) {
		damage /= 2
		bonus = 3
	}
	if (id == 47 || id == 51) && b.saves(a, t, 4, bonus) {
		damage /= 2
	}
	b.applyDamage(a, t, damage, id == 9 || id == 47)
	if t.HP > 0 {
		audio.Play(audio.SpellHit)
		b.effect(t, 9)
	}
}
