package engine

import (
	"slices"
	"strconv"
	"strings"

	"pool/internal/combat"
	"pool/internal/magic"
)

func (a *Actor) readyWeapon() (int, []byte) {
	table := library.Items
	weapon := -1
	var entry []byte
	for i, it := range a.Items {
		if it[0x34] == 0 {
			continue
		}
		definition := table.Entry(it)
		if definition == nil {
			return -1, nil
		}
		if definition[0] == 0 {
			weapon, entry = i, definition // last readied weapon, as in gear
		}
	}
	return weapon, entry
}

func (a *Actor) weaponName() string {
	i, _ := a.readyWeapon()
	if i < 0 {
		return "Unarmed"
	}
	return a.Items[i].Name()
}

func (a *Actor) rangedOnly() bool {
	i, w := a.readyWeapon()
	return i >= 0 && w[12] > 1 && w[14]&0x10 == 0
}

func (a *Actor) readyMelee() {
	table := library.Items
	for i, it := range a.Items {
		w := table.Entry(it)
		if w[0] == 0 && w[12] <= 1 && a.Ready(i) == nil {
			return
		}
	}
	i, _ := a.readyWeapon()
	_ = a.Ready(i)
}

func missileDistance(a, t *Actor) int {
	return halfDistance(a, t) / 2
}

func halfDistance(a, t *Actor) int {
	r, s := a.footprint(), t.footprint()
	dx := max(0, s.Min.X-r.Max.X+1, r.Min.X-s.Max.X+1)
	dy := max(0, s.Min.Y-r.Max.Y+1, r.Min.Y-s.Max.Y+1)
	return 2*max(dx, dy) + min(dx, dy)
}

type missileShot struct {
	ammo, projectile, shots, distance, reach int
}

func (b *Battle) adjacentEnemy(a *Actor) bool {
	return slices.ContainsFunc(b.Actors, func(other *Actor) bool {
		return other.Enemy != a.Enemy && !other.ran && other.HP > 0 && missileDistance(a, other) == 1
	})
}

// FUN_10ba_2e8b: a thrown weapon is its own ammunition; a sling needs none.
func (b *Battle) missile(a, t *Actor) (missileShot, bool) {
	var s missileShot
	if a == nil || t == nil || a.ran || t.ran || a.HP <= 0 || magic.Helpless(&a.Character) || t.HP <= 0 || a.Enemy == t.Enemy || t.hiddenFrom(a) ||
		!combat.InBounds(a.X, a.Y) || !combat.InBounds(t.X, t.Y) {
		return s, false
	}
	i, w := a.readyWeapon()
	if i < 0 || w[12] <= 1 || a.Sides[0] <= 0 {
		return s, false
	}
	s.distance, s.reach = missileDistance(a, t), int(w[12])-1
	if s.distance <= 1 || s.distance > s.reach || !b.field.Visible(a.footprint(), t.footprint()) {
		return s, false
	}
	flags := w[14]
	if flags&0x14 != 0x14 && b.adjacentEnemy(a) { // STR throwers can throw past an adjacent foe
		return s, false
	}
	s.shots = (magic.Speed(&a.Character, max(2, int(w[5]))) + b.Round%2) / 2
	if s.shots == 0 {
		return s, false
	}
	s.ammo = -1
	switch {
	case flags&0x10 != 0:
		s.ammo = i
	case flags&0x81 != 0:
		kind := byte(73) // arrows
		if flags&0x80 != 0 {
			kind = 28 // quarrels
		}
		for j, it := range a.Items {
			if it[0x34] != 0 && it[0x2e] == kind && it[0x39] > 0 {
				s.ammo = j
			}
		}
		if s.ammo < 0 {
			return s, false
		}
	case flags == 0x0a:
		s.projectile = 8
		if a.Items[i][0x2e] != 47 {
			s.projectile = 7
		}
		return s, true
	default:
		return s, false
	}
	ammo := a.Items[s.ammo]
	s.shots = min(s.shots, max(1, int(ammo[0x39])))
	switch ammo[0x2e] {
	case 9, 21, 28, 31, 73:
		s.projectile = 0 // directional arrow
	case 2, 7, 20:
		s.projectile = 3
	case 85, 86:
		s.projectile = 4
	default:
		s.projectile = 7
	}
	return s, true
}

func (b *Battle) canShoot(a, t *Actor) bool {
	_, ok := b.missile(a, t)
	return ok
}

// THAC0 already includes weapon, ammunition and ability adjustments. Only
// situational modifiers belong here (range bands: FUN_3aae_1b1e).
func (s missileShot) hit(a, t *Actor, roll int) bool {
	need := a.toHit(t)
	if t.Guarding {
		need += 2
	}
	band := s.reach / 3
	if s.distance > band {
		need += 2
	}
	if s.distance > 2*band {
		need += 3
	}
	return t.hitBy(roll, need)
}

func (b *Battle) shoot(a, t *Actor) bool {
	s, ok := b.missile(a, t)
	if ok {
		b.volley(a, t, s)
	}
	return ok
}

// A target can fall before the last shot. Quick uses the remainder
// against another opponent without granting a fresh attack budget.
func (b *Battle) volley(a, t *Actor, s missileShot) int {
	a.reveal()
	b.animate(a, t, s.projectile)
	if magic.Helpless(&t.Character) { // helpless: no counted attacks (FUN_3aae_1406)
		b.hurt(a, t, t.HP+5)
		return 0
	}
	damage, used := 0, 0
	for used < s.shots && damage < t.HP {
		used++
		if s.hit(a, t, b.roll(1, 20)) {
			damage += b.rollDamage(a, t, 0)
		}
	}
	b.weaponHit(a, t, damage, true)
	if s.ammo >= 0 {
		a.spendMissiles(s.ammo, used)
	}
	return s.shots - used
}

func (a *Actor) spendMissiles(i, used int) {
	it := &a.Items[i]
	if int(it[0x39]) > used {
		// DOS caches names such as "40 Arrows +1" including the count.
		name, counted := strings.CutPrefix(it.Name(), strconv.Itoa(int(it[0x39]))+" ")
		it[0x39] -= byte(used)
		if counted {
			it[0] = 0 // use the singular item words for the last missile
			if it[0x39] > 1 {
				it[0] = byte(copy(it[1:42], strconv.Itoa(int(it[0x39]))+" "+name))
			}
		}
		return
	}
	if it[0x3e] == 0x89 { // Spiritual Hammer
		return
	}
	// As in Ready, preserve saved modifiers not due to the expended gear.
	table := library.Items
	old := a.gear(table, a.Items)
	a.Items = slices.Delete(a.Items, i, i+1)
	next := a.gear(table, a.Items)
	a.THAC0 += old.hit - next.hit
	a.Dice[0] += next.dice - old.dice
	a.Sides[0] += next.sides - old.sides
	a.Bonus[0] += next.bonus - old.bonus
}
