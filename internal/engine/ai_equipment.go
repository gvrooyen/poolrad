package engine

import (
	"slices"

	"pool/internal/model"
)

// FUN_3334_128d scores only the small/medium damage fields, even for giants.
func (a *Actor) weaponScore(it model.Item, w []byte, otherHands int) byte {
	if otherHands+int(w[1]) > 3 || it[0x36] != 0 || it[0x3d] == 0x53 ||
		it[0x3e] == 0x84 && int(it[0x3d]&15) != a.Alignment {
		return 0
	}
	score := w[9] * w[10]
	if int8(it[0x32]) > 0 {
		score += 8 * it[0x32]
	}
	if int8(w[11]) > 0 {
		score += 2 * w[11]
	}
	if it[0x2e] == 0x55 && a.aiTarget != nil && a.aiTarget.Undead > 0 {
		score = 8
	}
	if w[14]&8 != 0 {
		score += 2 * (w[5] - 1) // rate is stored doubled
	}
	if w[1] == 1 {
		score += 3
	}
	return score
}

// FUN_3334_13ca. Unlike manual Ready, Quick swaps first and fixes hands
// afterwards. In particular a cursed shield can leave its wearer unarmed.
func (b *Battle) chooseWeapons(a *Actor) {
	table := library.Items
	weapon, shield, otherHands := -1, -1, 0
	var arrows, quarrels bool
	for i, it := range a.Items {
		if it[0x34] == 0 {
			continue
		}
		t := table.Entry(it)
		switch t[0] {
		case 0:
			weapon = i
		case 1:
			shield = i
		default:
			otherHands += int(t[1])
			switch it[0x2e] {
			case 73:
				arrows = it[0x39] > 0
			case 28:
				quarrels = it[0x39] > 0
			}
		}
	}

	dice, sides, bonus := a.naturalAttack()
	melee, ranged, bestShield := -1, -1, -1
	meleeScore, rangedScore, shieldScore := byte(dice*sides+2*max(0, bonus)), byte(1), 0
	for i, it := range a.Items {
		t := table.Entry(it)
		if int(t[13])&a.ClassMask == 0 {
			continue
		}
		switch t[0] {
		case 0:
			score := a.weaponScore(it, t, otherHands)
			if t[14]&0x18 != 0 && score > rangedScore {
				ranged, rangedScore = i, score
			}
			if t[14]&8 == 0 && score > meleeScore {
				melee, meleeScore = i, score
			}
		case 1:
			if score := 1 + int(int8(it[0x32])); score > shieldScore {
				bestShield, shieldScore = i, score
			}
		}
	}

	// Check ammunition only for the winner, not the runner-up. F8 and FC
	// point to readied stacks; Quick doesn't ready loose ammunition.
	pick := melee
	if ranged >= 0 && rangedScore > meleeScore/2 {
		w := table.Entry(a.Items[ranged])
		flags := w[14]
		ammo := flags&0x10 != 0 || flags == 0x0a || flags&1 != 0 && arrows || flags&0x80 != 0 && quarrels
		throwableMelee := w[12] > 1 && flags&0x14 == 0x14
		if ammo && (throwableMelee || !slices.ContainsFunc(b.Actors, func(foe *Actor) bool {
			return foe.Enemy != a.Enemy && foe.HP > 0 && !foe.ran && missileDistance(a, foe) == 1
		})) {
			pick = ranged
		}
	}
	if weapon >= 0 && a.Items[weapon][0x36] != 0 {
		pick = weapon
	}
	hands := otherHands
	if pick >= 0 {
		hands += int(table.Entry(a.Items[pick])[1])
	}
	newShield := shield
	if shield >= 0 {
		hands += int(table.Entry(a.Items[shield])[1])
	}
	if hands > 2 {
		if shield >= 0 && a.Items[shield][0x36] == 0 {
			newShield = -1
		} else if pick != weapon {
			pick = -1
		}
	} else if hands < 2 && bestShield >= 0 && (shield < 0 || a.Items[shield][0x36] == 0) {
		newShield = bestShield
	}
	if pick == weapon && newShield == shield {
		return
	}
	next := slices.Clone(a.Items)
	for _, i := range []int{weapon, shield} {
		if i >= 0 {
			next[i][0x34] = 0
		}
	}
	for _, i := range []int{pick, newShield} {
		if i >= 0 {
			next[i][0x34] = 1
		}
	}
	a.changeGear(table, next)
}
