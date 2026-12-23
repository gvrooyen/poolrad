package engine

import (
	"pool/internal/combat"
	"pool/internal/model"
)

// Effect 81 runs before initiative. Even characters above level five roll.
func (b *Battle) fearAura(a *Actor) {
	for _, t := range b.Actors {
		if t.Enemy == a.Enemy || t.HP <= 0 || t.ran || b.saves(a, t, 4, 0) {
			continue
		}
		if t.Level < 4 {
			t.Effects[23] = model.Enchantment{Minutes: -1, Power: 12}
		} else if t.Level <= 5 {
			t.Effects[2] = model.Enchantment{Minutes: -1, Power: 12}
		}
	}
}

// Effect event 14 runs after the initial target pick, before movement.
// Gaze does not consume the attack. Spit and breath end the turn.
func (b *Battle) specialAttack(a *Actor) bool {
	t := a.aiTarget
	if a.Traits[83] {
		victim := t
		if a.Traits[127] {
			for _, it := range t.Items {
				if it[0x34] != 0 && (it[0x2f] == 118 || it[0x30] == 118 || it[0x31] == 118) {
					victim = a
					break
				}
			}
		}
		if !b.saves(a, victim, 1, 0) {
			victim.HP, victim.initiative, victim.Stoned = 0, 0, true
			b.Log = victim.Name + " is stoned"
			if b.show != nil {
				b.show("result")
			}
			if victim == a {
				return true
			}
		}
	}
	if a.Traits[84] && b.field.Visible(a.footprint(), t.footprint()) && !b.saves(a, t, 4, -2) && !t.Traits[125] {
		b.applyMagic(a, t, 10, 12)
		t.aiTarget = nil
	}
	if a.breaths > 0 && (b.Round == 1 || b.roll(1, 100) > 50) {
		a.breaths--
		b.breathBolt(a, b.aiPick(a, 51))
		return true
	}
	if a.Traits[121] && b.roll(1, 100) <= 25 && missileDistance(a, t) < 4 {
		a.Traits[121], a.Traits[80] = false, false
		b.Log = a.Name + " spits acid"
		b.animate(a, t, 10)
		b.breathDamage(a, t, b.roll(8, 4))
		return true
	}
	return false
}

func (b *Battle) breathDamage(a, t *Actor, damage int) {
	saved := b.saves(a, t, 3, 0)
	if a.Traits[88] {
		// Electrical breath is magical (0x0c), unlike acid spit. Event 6
		// runs after the save, even when the bolt hits its caster.
		if b.resistsMagic(t, a.Mage) || t.Traits[91] {
			b.Log = t.Name + " resists"
			return
		}
		if t.Traits[114] {
			damage /= 2
		}
	}
	if saved {
		damage /= 2
	}
	b.applyDamage(a, t, damage, !a.Traits[88])
}

// GAME.OVR 117da stores the adjusted percentage in a byte before the
// unsigned comparison. A negative percentage wraps rather than clamping.
func (b *Battle) resistsMagic(t *Actor, level int) bool {
	base := 15
	if t.Traits[105] {
		base = 50
	} else if !t.Traits[106] {
		return false
	}
	return b.roll(1, 100) <= int(byte(base-5*(11-level)))
}

// FUN_4e53_30d9 starts outside the dragon's 2x2 footprint. The line
// reverses on a wall and the reflected bolt can hit the dragon itself.
func (b *Battle) breathBolt(a, t *Actor) {
	a.reveal()
	b.Log = a.Name + " breathes!"
	if t == nil || t == a {
		// With no aim the first cell is the breather itself; no line follows.
		b.breathDamage(a, a, a.MaxHP)
		return
	}
	dx, dy := max(-1, min(1, t.X-a.X)), max(-1, min(1, t.Y-a.Y))
	x, y := a.X+dx, a.Y+dy
	if dx > 0 {
		x++
	}
	if dy > 0 {
		y++
	}
	b.animate(a, &Actor{Character: model.Character{X: x, Y: y}}, 6)
	// The line starts at the first square outside the footprint. Its
	// slope uses that square's offset from the caster, not the signs.
	w, h := absInt(x-a.X), absInt(y-a.Y)
	err := w - h
	var last *Actor
	left, cost := 20, 0
	for left > 0 && combat.InBounds(x, y) && b.field[y][x] != 0 {
		end := cost >= left
		if !b.field.Open(x, y) {
			dx, dy = -dx, -dy
			err = w - h
			last = nil
			left, cost = left-cost, 0
		} else if hit := b.at(x, y); hit != nil && (hit != last || end) {
			b.breathDamage(a, hit, a.MaxHP)
			last = hit
			left -= cost
		}
		if end {
			break
		}
		e := 2 * err
		if e >= -h {
			x += dx
			err -= h
		}
		if e <= w {
			y += dy
			err += w
		}
		cost += 2
		if e >= -h && e <= w {
			cost++
		}
	}
}

// MONSPC effect numbers are distinct from spell numbers. Check weapon
// defences before applying a successful hit's secondary effects.
func (b *Battle) weaponHit(a, t *Actor, damage int, ranged bool) {
	damage = a.weaponDamage(damage)
	// Mirror Image rolls even on a weapon hit. Only targeted spells
	// can consume an image or prevent the damage.
	if t.Active(32) {
		b.roll(1, 1+t.Effects[32].Images)
	}
	i, w := a.readyWeapon()
	var it model.Item
	if i >= 0 {
		it = a.Items[i]
	}
	magic := int8(it[0x32]) > 0
	silver := it[0x30] == 177 || it[0x2f] == 177
	switch {
	case ranged && (t.Active(54) && !magic || t.Traits[104] && b.roll(1, 100) <= 60):
		damage = 0
	case !magic && (t.Traits[119] && (a.Race != 0 || a.Level < 4) || (t.Traits[96] || t.Traits[123]) && !silver):
		damage = 0
	// Byte 7 describes the damage type. Byte 14 controls weapon handling.
	case i >= 0 && t.Traits[115] && (w[7] == 0 || w[7]&1 != 0),
		i >= 0 && t.Traits[94] && w[7]&0x81 != 0, t.Traits[116] && magic, t.Traits[123] && !magic:
		damage /= 2
	case t.Traits[117] && it[0x2e] == 85 && damage > 0:
		damage = b.roll(1, 6) + 1
	}
	b.hurt(a, t, damage)
	if damage == 0 || t.HP == 0 || ranged {
		return
	}
	switch {
	case a.Traits[64] || a.Traits[65] || a.Traits[66] || a.Traits[70]:
		bonus := 0
		if a.Traits[65] {
			bonus = 4
		} else if a.Traits[66] {
			bonus = 2
		} else if a.Traits[70] {
			bonus = -2
		}
		if !b.saves(a, t, 0, bonus) {
			t.Poisoned = true
			t.HP, t.initiative = 0, 0
			b.Log = t.Name + " is poisoned"
		}
	case a.Traits[67] || a.Traits[68] || a.Traits[69]:
		if t.Traits[111] || t.Traits[125] || a.Traits[68] && t.Race == 2 {
			return
		}
		n := 63
		if a.Traits[67] {
			if b.saves(a, t, 0, 0) {
				return
			}
			n = b.roll(2, 8)
		} else if a.Traits[69] {
			n = 10 + b.roll(1, 9)
		}
		t.Effects[23] = model.Enchantment{Minutes: n, Power: a.Level}
		b.Log = t.Name + " is paralyzed"
	case a.Traits[85] || a.Traits[86]:
		n := 1
		if a.Traits[86] {
			n++
		}
		for range n {
			if t.Level <= 1 {
				t.Dead = true
				t.HP = 0
				break
			}
			class, total := 0, 0
			for c, l := range t.Levels {
				total += l
				if l >= t.Levels[class] {
					class = c
				}
			}
			loss := t.MaxHP / max(1, total)
			t.LostHP += loss
			t.MaxHP -= loss
			t.HP = max(0, t.HP-loss)
			t.Dead = t.HP == 0
			t.Drained++
			t.changeLevels(classBits[class], -1)
			t.XP = 0
			for c, l := range t.Levels {
				if l == t.Level && l < len(thresholds[c]) {
					t.XP = max(t.XP, thresholds[c][l])
				}
			}
			if t.Dead {
				break
			}
		}
		b.Log = t.Name + " is drained"
	case a.Traits[79]:
		d := b.roll(2, 10)
		if t.Active(24) {
			d /= 2
		}
		b.applyDamage(a, t, d, true)
	case a.Traits[80]:
		b.applyDamage(a, t, b.roll(1, 4), true)
	case a.Traits[87]:
		t.Effects[40] = model.Enchantment{Minutes: 14400, Power: a.Level}
	}
}
