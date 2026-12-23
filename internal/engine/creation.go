package engine

import (
	"math/bits"

	"pool/internal/model"
)

// IDs match the class, race and alignment bytes in SAV and MONCHA.
var classNames = [17]string{"Cleric", "Druid", "Fighter", "Paladin", "Ranger", "Magic-User", "Thief", "Monk", "Cleric/Fighter", "Cleric/Fighter/Magic-User", "Cleric/Ranger", "Cleric/Magic-User", "Cleric/Thief", "Fighter/Magic-User", "Fighter/Thief", "Fighter/Magic-User/Thief", "Magic-User/Thief"}
var classBits = [8]int{2, 16, 8, 64, 128, 1, 4, 32}
var raceNames = [8]string{"Monster", "Dwarf", "Elf", "Gnome", "Half-Elf", "Halfling", "Half-Orc", "Human"}
var alignments = [9]string{"Lawful Good", "Lawful Neutral", "Lawful Evil", "Neutral Good", "True Neutral", "Neutral Evil", "Chaotic Good", "Chaotic Neutral", "Chaotic Evil"}
var classes = [8][]int{
	1: {2, 6, 14}, 2: {2, 5, 6, 13, 14, 15, 16}, 3: {2, 6, 14},
	4: {0, 2, 5, 6, 8, 9, 11, 13, 14, 15, 16}, 5: {2, 6, 14}, 7: {0, 2, 5, 6},
}
var components = [17][]int{
	0: {0}, 2: {2}, 5: {5}, 6: {6}, 8: {0, 2}, 9: {0, 2, 5}, 11: {0, 5},
	13: {2, 5}, 14: {2, 6}, 15: {2, 5, 6}, 16: {5, 6},
}

func (a *Actor) award(share int) {
	if n := bits.OnesCount(uint(a.ClassMask)); n > 1 {
		share /= n
	} else if stat, ok := map[int]int{0: 2, 2: 0, 5: 1, 6: 3}[a.Class]; ok && a.Stats[stat] > 15 {
		share += share / 10
	}
	a.XP += share
}

type ageRoll struct{ base, count, sides int }

var startingAge = [8][7]ageRoll{
	1: {2: {40, 5, 4}, 6: {75, 3, 6}},
	2: {2: {130, 5, 6}, 5: {150, 5, 6}, 6: {100, 5, 6}},
	3: {2: {60, 5, 4}, 6: {80, 5, 4}},
	4: {0: {40, 2, 4}, 2: {22, 3, 4}, 5: {30, 2, 8}, 6: {22, 3, 8}},
	5: {2: {20, 3, 4}, 6: {40, 2, 4}},
	7: {0: {18, 1, 4}, 2: {15, 1, 4}, 5: {24, 2, 4}, 6: {18, 1, 4}},
}

func (g *game) dice(n, sides int) int {
	total := 0
	for range n {
		total += g.rng.Intn(sides) + 1
	}
	return total
}

func (g *game) newHero(race, gender, class, alignment int) *Actor {
	a := &Actor{Character: model.Character{
		Race: race, Gender: gender, Class: class, Alignment: alignment,
		Level: 1, Move: 12, Size: 1,
	}}
	a.Look = model.Appearance{Head: 1, Body: 1, Size: 2, Colors: [6]byte{0x91, 0xa2, 0xb3, 0xc4, 0xe6, 0xf7}}
	if race == 1 || race == 3 || race == 5 {
		a.Look.Size = 1
	}
	for _, c := range components[class] {
		a.Levels[c] = 1
		a.ClassMask |= classBits[c]
	}
	column := components[class][0]
	if a.Levels[0] == 0 && a.Levels[5] > 0 {
		column = 5
	}
	r := startingAge[race][column]
	a.Age = r.base + r.count*r.sides
	if class < 8 {
		a.Age = r.base + g.dice(r.count, r.sides)
	}
	for _, id := range [8][]int{1: {90, 97, 26, 47}, 2: {107}, 3: {97, 18, 47, 48}, 4: {124}, 5: {90, 97}}[race] {
		a.Traits[id] = true
	}
	return a
}

// Male/female STR, exceptional STR, then INT WIS DEX CON CHA.
var limits = [8][8][2]int{
	1: {{8, 18}, {8, 17}, {99, 0}, {3, 18}, {3, 18}, {3, 17}, {12, 19}, {3, 16}},
	2: {{3, 18}, {3, 16}, {75, 0}, {8, 18}, {3, 18}, {7, 19}, {6, 18}, {8, 18}},
	3: {{6, 18}, {6, 15}, {50, 0}, {7, 18}, {3, 18}, {3, 18}, {8, 18}, {3, 18}},
	4: {{3, 18}, {3, 17}, {90, 0}, {4, 18}, {3, 18}, {6, 18}, {6, 18}, {3, 18}},
	5: {{6, 17}, {6, 14}, {0, 0}, {6, 18}, {3, 17}, {8, 18}, {10, 19}, {3, 18}},
	7: {{3, 18}, {3, 18}, {100, 50}, {3, 18}, {3, 18}, {3, 18}, {3, 18}, {3, 18}},
}
var minimums = [17][6]int{
	0: {6, 6, 9}, 2: {9, 0, 6, 6, 7}, 5: {0, 9, 6, 6}, 6: {6, 6, 0, 9},
	8: {9, 0, 13}, 9: {9, 9, 13}, 11: {0, 9, 13}, 13: {9, 9}, 14: {9, 0, 0, 9}, 15: {9, 9, 0, 9}, 16: {0, 9, 0, 9},
}

func (a *Actor) bounds(i int) (int, int) {
	if i == 6 {
		total := 0
		for _, c := range components[a.Class] {
			total += hitDice[c]
		}
		bonus := a.conBonus()
		return max(1, 1+bonus), max(1, total/len(components[a.Class])+bonus)
	}
	j := i + 2
	if i == 0 {
		j = a.Gender
	}
	lohi := limits[a.Race][j]
	return max(lohi[0], minimums[a.Class][i]), lohi[1]
}

func (g *game) rollHero(a *Actor) {
	a.Stats = [7]int{}
	// All possible starting ages are below middle age. DOS clamps the
	// scores by race but never applies the handbook's racial adjustments.
	mature := a.Age >= [8]int{1: 50, 2: 175, 3: 90, 4: 40, 5: 33, 7: 20}[a.Race]
	for i := range 6 {
		score := 0
		for range 6 {
			score = max(score, g.dice(3, 6))
		}
		if mature && i == 0 {
			score++
		}
		if !mature && i == 2 {
			score--
		}
		lo, hi := a.bounds(i)
		a.Stats[i] = max(lo, min(score, hi))
		if i == 0 && a.Stats[0] == 18 && a.Levels[2] > 0 {
			a.Stats[6] = min(g.dice(1, 100), limits[a.Race][2][a.Gender])
		}
	}
	gold := 0
	for _, c := range components[a.Class] {
		d := [7][2]int{0: {3, 6}, 2: {5, 4}, 5: {2, 4}, 6: {2, 6}}[c]
		gold += g.dice(d[0], d[1])
	}
	a.Money[3] = 10 * gold / len(components[a.Class])
	a.HP = g.gainHP(a, a.ClassMask)
	a.MaxHP = a.HP
	a.refreshHero()
}

func (a *Actor) refreshHero() {
	a.Dex = a.Stats[3]
	a.AC = 10 - a.dexArmor()
	gear := a.gear(library.Items, nil)
	a.THAC0 = 20 - gear.hit
	a.Dice[0], a.Sides[0], a.Bonus[0] = gear.dice, gear.sides, gear.bonus
	a.deriveLevels()
}
