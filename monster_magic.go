package main

// MONSPC effect numbers are distinct from spell numbers. Check weapon
// defences before applying a successful hit's secondary effects.
func (b *Battle) weaponHit(a, t *Actor, damage int, ranged bool) {
	damage = a.weaponDamage(damage)
	i, w := a.readyWeapon()
	var it Item
	if i >= 0 {
		it = a.Items[i]
	}
	magic := int8(it[0x32]) > 0
	silver := it[0x30] == 177 || it[0x2f] == 177
	switch {
	case ranged && (t.active(54) && !magic || t.Traits[104] && b.roll(1, 100) <= 60):
		damage = 0
	case !magic && (t.Traits[119] && (a.Race != 0 || a.Level < 4) || (t.Traits[96] || t.Traits[123]) && !silver):
		damage = 0
	case t.Traits[115] && i >= 0 && (w[14] == 0 || w[14]&1 != 0), t.Traits[116] && magic, t.Traits[123] && !magic:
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
		t.Effects[23] = enchantment{Minutes: n, Power: a.Level}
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
		if t.active(24) {
			d /= 2
		}
		b.hurt(a, t, d)
	case a.Traits[80]:
		b.hurt(a, t, b.roll(1, 4))
	case a.Traits[87]:
		t.Effects[40] = enchantment{Minutes: 14400, Power: a.Level}
	}
}
