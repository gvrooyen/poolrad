package engine

import (
	"encoding/binary"
	"errors"
	"slices"

	"pool/internal/model"
)

type gearStats struct{ armor, save, speed, hit, dice, sides, bonus int }

func (a *Actor) naturalAttack() (dice, sides, bonus int) {
	if d := a.DOSRecord; len(d) > 0xa7 {
		return int(d[0xa3]), int(d[0xa5]), int(int8(d[0xa7]))
	}
	return 1, 2, 0 // newly created PCs
}

// Compute only equipment contributions, so changing gear leaves all unrelated
// modifiers in the saved combat stats intact (FUN_10ba_0bb8).
func (a *Actor) gear(table model.ItemTable, inventory []model.Item) gearStats {
	g := gearStats{speed: 12}
	g.dice, g.sides, g.bonus = a.naturalAttack()
	armor, ring, arrows, bolts := 0, 0, 0, 0
	strength := true
	if d := a.DOSRecord; len(d) > 0xaa && a.Enemy {
		armor = int(d[0xa9]) - 50
		g.speed = int(d[0x72])
		strength = d[0xaa] != 0
	}
	magicArmor := false
	var weapon model.Item
	for _, it := range inventory {
		if it[0x34] == 0 {
			continue
		}
		t := table.Entry(it)
		plus := int(int8(it[0x32]))
		switch it[0x2e] {
		case 73:
			arrows = plus
		case 28:
			bolts = plus
		}
		switch t[0] {
		case 0:
			weapon = it
		case 2:
			magicArmor = plus > 0
			weight := binary.LittleEndian.Uint16(it[0x37:])
			if weight >= 400 {
				g.speed = 6
			} else if weight > 150 {
				g.speed = 9
			}
			if plus != 0 && g.speed <= 9 {
				g.speed += 3
			}
		}
		switch {
		case t[6] == 0x80:
			if t[0] == 9 {
				ring = max(ring, plus)
			} else {
				g.armor += plus
			}
			g.save += int(int8(it[0x33]))
		case t[0] == 1:
			g.armor += int(t[6]&127) + plus
		case t[6] > 0x80:
			armor = max(armor, int(t[6]&127)-50+plus)
		}
	}
	g.armor += armor
	if !magicArmor {
		g.armor += ring
	}
	flags := byte(4) // bare hands also benefit from strength
	if weapon[0x34] != 0 {
		t := table.Entry(weapon)
		flags = t[14]
		plus := int(int8(weapon[0x32]))
		if flags&1 != 0 {
			plus += arrows
		}
		if flags&128 != 0 {
			plus += bolts
		}
		g.hit, g.dice, g.sides, g.bonus = plus, int(t[9]), int(t[10]), plus+int(int8(t[11]))
	}
	if flags&2 != 0 {
		g.hit += a.reaction()
	}
	if flags&4 != 0 && strength {
		s := a.strengthIndex()
		g.hit += [31]int{1: -3, -3, -3, -2, -2, -1, -1, 17: 1, 1, 1, 2, 2, 2, 3, 3, 3, 4, 4, 5, 6, 7}[s]
		g.bonus += [31]int{1: -2, -2, -1, -1, -1, 16: 1, 1, 2, 3, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14}[s]
	}
	return g
}

// FUN_10ba_10e6: a zero DEX (e.g. zombies) has no AC penalty.
func (a *Actor) dexArmor() int {
	if a.Dex > 25 {
		return 0
	}
	return [26]int{1: -4, -4, -4, -3, -2, -1, 15: 1, 2, 3, 4, 4, 4, 5, 5, 5, 6, 6}[a.Dex]
}

// FUN_10ba_1168: missiles and initiative share the same DEX table.
func (a *Actor) reaction() int {
	if a.Dex > 25 {
		return 0
	}
	return [26]int{-4, -4, -4, -3, -2, -1, 16: 1, 2, 3, 3, 3, 4, 4, 4, 5, 5}[a.Dex]
}

func (a *Actor) strengthIndex() int {
	s := a.Stats[0]
	if s == 18 {
		for _, threshold := range []int{1, 51, 76, 91, 100} {
			if a.Stats[6] >= threshold {
				s++
			}
		}
	} else if s > 18 {
		s += 5
	}
	return min(30, max(0, s))
}

// FUN_10ba_03a0 measures both inventory and money in coin weights.
func (a *Actor) loadedMove(coins int) int {
	allowance := [...]int{0, -350, -350, -350, -250, -250, -150, -150, 0, 0, 0, 0,
		100, 100, 200, 200, 350, 500, 750, 1000, 1250, 1500, 2000, 3000, 4000,
		5000, 6000, 7500, 9000, 12000, 15000}
	weight, ready, bag := coins, 0, false
	for _, it := range a.Items {
		w := int(binary.LittleEndian.Uint16(it[0x37:])) * max(1, int(it[0x39]))
		weight += w
		if it[0x34] != 0 {
			ready += w
			bag = bag || it[0x2f] == 0xba
		}
	}
	if bag {
		weight = max(ready, weight-5000)
	}
	switch excess := weight - allowance[a.strengthIndex()]; {
	case excess > 1024:
		return min(a.Move, 3)
	case excess > 768:
		return min(a.Move, 6)
	case excess > 512:
		return min(a.Move, 9)
	}
	return a.Move
}

// Ready toggles an item, automatically stowing conflicting gear. Validate a
// copy first so a curse or bad item cannot leave the wearer half equipped.
func (a *Actor) Ready(i int) error {
	if i < 0 || i >= len(a.Items) {
		return errors.New("invalid item index")
	}
	table := library.Items
	next := append([]model.Item(nil), a.Items...)
	for _, it := range next {
		if table.Entry(it) == nil {
			return errors.New("invalid item type")
		}
	}
	pick := table.Entry(next[i])
	if next[i][0x34] != 0 {
		next[i][0x34] = 0
	} else {
		if int(pick[13])&a.ClassMask == 0 {
			return errors.New("wrong class")
		}
		hands := int(pick[1])
		rings := 0
		for j, it := range next {
			if it[0x34] == 0 {
				continue
			}
			t := table.Entry(it)
			if t[0] == 9 {
				rings++
			}
			same := pick[0] == t[0] && (t[0] < 9 || t[0] == 9 && rings >= 2)
			ammo := (it[0x2e] == 73 || it[0x2e] == 28) && it[0x2e] == next[i][0x2e]
			if same || ammo || int(t[1])+int(pick[1]) > 2 {
				next[j][0x34] = 0
			} else {
				hands += int(t[1])
			}
		}
		if hands > 2 {
			return errors.New("hands full")
		}
		next[i][0x34] = 1
	}
	for j, it := range a.Items {
		if it[0x34] != 0 && it[0x36] != 0 && next[j][0x34] == 0 {
			return errors.New("cannot remove cursed item")
		}
	}
	a.changeGear(table, next)
	return nil
}

func (a *Actor) changeGear(table model.ItemTable, next []model.Item) {
	old, newGear := a.gear(table, a.Items), a.gear(table, next)
	a.AC += old.armor - newGear.armor
	a.Move += newGear.speed - old.speed
	a.THAC0 += old.hit - newGear.hit
	a.Dice[0] += newGear.dice - old.dice
	a.Sides[0] += newGear.sides - old.sides
	a.Bonus[0] += newGear.bonus - old.bonus
	for j := range a.Saves {
		a.Saves[j] += old.save - newGear.save
	}
	a.Items = next
}

func (g *game) rob(all bool, percent int) {
	for i, n := range g.Money {
		g.Money[i] = n * max(0, 100-percent) / 100
	}
	for i, p := range g.Party {
		if !all && i != g.Selected {
			continue
		}
		// Each heavy item reduces the chance for all subsequent stacks.
		chance := percent
		kept := slices.DeleteFunc(slices.Clone(p.Items), func(it model.Item) bool {
			weight := binary.LittleEndian.Uint16(it[0x37:])
			if weight > 255 {
				chance -= 90
			} else if weight > 24 {
				chance -= 50
			}
			return g.rng.Intn(100) < chance
		})
		if len(kept) != len(p.Items) {
			p.changeGear(library.Items, kept)
		}
	}
}
