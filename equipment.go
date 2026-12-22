package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

type Item [63]byte

func items(data []byte) []Item {
	out := make([]Item, len(data)/len(Item{}))
	for i := range out {
		out[i] = Item(data)
		data = data[len(Item{}):]
	}
	return out
}

// Buy prices are per lot. The shop raises zero-valued lots to one gp.
func (it Item) Price() int { return max(1, int(binary.LittleEndian.Uint16(it[0x3a:]))) }

// Word numbers used by ITEM3 shops (records.md, town.md and expected-values §1).
var itemWords = [256]string{
	1: "Battle Axe", "Hand Axe", "Bardiche", "Bec De Corbin", "Bill-Guisarme", "Bo Stick", "Club", "Dagger", "Dart",
	"Fauchard", "Fauchard-Fork", "Flail", "Military Fork", "Glaive", "Glaive-Guisarme", "Guisarme", "Guisarme-Voulge", "Halberd", "Lucern Hammer", "Hammer",
	"Javelin", "Jo Stick", "Mace", "Morning Star", "Partisan", "Military Pick", "Awl Pike", "Quarrel", "Ranseur", "Scimitar",
	"Spear", "Spetum", "Quarter Staff", "Bastard Sword", "Broad Sword", "Long Sword", "Short Sword", "Two-Handed Sword", "Trident", "Voulge",
	"Composite Long Bow", "Composite Short Bow", "Long Bow", "Short Bow", "Fine Composite Long Bow", "Light Crossbow", "Sling",
	"Mail", "Armor", "Leather", "Padded", "Studded", "Ring", "Scale", "Chain", "Splint", "Banded", "Plate", "Shield",
	61: "Arrow", 64: "Potion", 66: "Ring", 98: "Figurine", 99: "Flask", 118: "Mirror", 119: "Necklace", 122: "Pearl", 132: "Scarab", 134: "Sphere", 141: "Wings", 148: "Iron", 152: "Holy Symbol", 153: "Holy Water Vial", 156: "Dragon", 157: "Lightning",
	162: "+1", "+2", "+3", "+4", "+5", "of", 172: "Oil", 177: "Silver", 179: "Gold", 180: "Platinum", 185: "Healing", 190: "Jewelled", 195: "Statuette", 197: "Chain", 198: "Pendant", 199: "Broach", 215: "Fine", 218: "Brass", 245: "Diamond", 246: "Emerald", 247: "Opal", 249: "of Tyr", "of Tempus", "of Sune", "Wooden", "+3 vs Undead",
}

func (it Item) Name() string {
	if it[0] <= 41 {
		name := strings.TrimSpace(string(it[1 : 1+it[0]]))
		for _, prefix := range []string{"Yes  ", "No   ", "* "} {
			name = strings.TrimSpace(strings.TrimPrefix(name, prefix))
		}
		if name != "" {
			return name
		}
	}
	var words []string
	for n := 0; n < 3; n++ {
		if w := itemWords[it[0x31-n]]; w != "" && it[0x35]&(1<<n) == 0 {
			words = append(words, w)
		}
	}
	if len(words) == 0 {
		return fmt.Sprintf("Item %d", it[0x2e])
	}
	name := strings.Join(words, " ")
	if count := it[0x39]; count != 0 {
		if count > 1 {
			name += "s"
		}
		name = fmt.Sprintf("%d %s", count, name)
	}
	return name
}

type itemTable []byte

func (table itemTable) entry(it Item) []byte {
	off := 2 + 16*int(it[0x2e])
	return table[off : off+16]
}

type gearStats struct{ armor, save, speed, hit, dice, sides, bonus int }

func (a *Actor) naturalAttack() (dice, sides, bonus int) {
	if d := a.DOSRecord; len(d) > 0xa7 {
		return int(d[0xa3]), int(d[0xa5]), int(int8(d[0xa7]))
	}
	return 1, 2, 0 // newly created PCs
}

// Compute only equipment contributions, so changing gear leaves all unrelated
// modifiers in the saved combat stats intact (FUN_10ba_0bb8).
func (a *Actor) gear(table itemTable, inventory []Item) gearStats {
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
	var weapon Item
	for _, it := range inventory {
		if it[0x34] == 0 {
			continue
		}
		t := table.entry(it)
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
		t := table.entry(weapon)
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
	data, err := os.ReadFile("items")
	if err != nil {
		return err
	}
	table := itemTable(data)
	next := append([]Item(nil), a.Items...)
	for _, it := range next {
		if 2+16*(int(it[0x2e])+1) > len(table) {
			return errors.New("invalid item type")
		}
	}
	pick := table.entry(next[i])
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
			t := table.entry(it)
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

func (a *Actor) changeGear(table itemTable, next []Item) {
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
		kept := slices.DeleteFunc(slices.Clone(p.Items), func(it Item) bool {
			weight := binary.LittleEndian.Uint16(it[0x37:])
			if weight > 255 {
				chance -= 90
			} else if weight > 24 {
				chance -= 50
			}
			return g.rng.Intn(100) < chance
		})
		if len(kept) != len(p.Items) {
			p.changeGear(missileTable(), kept)
		}
	}
}
