package engine

import "pool/internal/magic"

// Thresholds are indexed by component class and the level to be reached.
var thresholds = [8][]int{
	0: {0, 0, 1501, 3001, 6001, 13001, 27501},
	2: {0, 0, 2001, 4001, 8001, 18001, 35001, 70001, 125001},
	5: {0, 0, 2501, 5001, 10001, 22501, 40001},
	6: {0, 0, 1251, 2501, 5001, 10001, 20001, 42501, 70001, 110001},
}

func (p *Actor) atRaceLimit(class int) bool {
	level, str := p.Levels[class], p.Stats[0]
	if class != 2 {
		return class == 0 && p.Race == 4 && level == 5
	}
	// Equality is intentional: losing STR after passing a limit doesn't
	// prevent further training until reaching the absolute racial cap.
	switch p.Race {
	case 1:
		return level == 7 && str < 17 // dwarf; game caps fighters at 8
	case 3:
		return level == 6 || level == 5 && str < 18
	case 2, 4, 5:
		top := [6]int{2: 7, 4: 8, 5: 6}[p.Race]
		return level == top || level == top-1 && str == 17 || level == top-2 && str < 17
	}
	return false
}

// Truncate excess XP before checking the hall or asking for confirmation.
// Multiclass characters keep the largest applicable ceiling.
func (p *Actor) trainingMask() int {
	mask, ceiling := 0, 0
	for c, level := range p.Levels {
		table := thresholds[c]
		if level == 0 || level+1 >= len(table) || p.atRaceLimit(c) || p.XP < table[level+1] {
			continue
		}
		mask |= classBits[c]
		if level+2 < len(table) && p.XP >= table[level+2] {
			ceiling = max(ceiling, table[level+2]-1)
		}
	}
	if ceiling > 0 {
		p.XP = ceiling
	}
	return mask
}

var hitDice = [8]int{8, 8, 10, 10, 8, 4, 6, 4}

func (p *Actor) conBonus() int {
	con := p.Stats[4]
	bonus := 0
	switch {
	case con <= 3:
		bonus = -2
	case con <= 6:
		bonus = -1
	case con >= 15:
		bonus = min(2, con-14)
		if p.Class == 2 {
			bonus = min(4, con-14)
		}
	}
	return bonus
}

func (g *game) gainHP(p *Actor, mask int) int {
	bonus := p.conBonus()
	// All classes contribute CON and count towards the divisor, but only
	// the classes in this session's mask roll hit dice.
	total, classes := 0, 0
	for c, level := range p.Levels {
		if level == 0 {
			continue
		}
		classes++
		total += bonus
		if mask&classBits[c] == 0 {
			continue
		}
		sides := hitDice[c]
		roll := 1 + g.rng.Intn(sides)
		if c == 4 || c == 7 {
			roll += 1 + g.rng.Intn(sides)
		}
		if level == 1 {
			roll = max(roll, 2*sides/3)
		}
		total += roll
	}
	return max(1, total/max(1, classes))
}

func (p *Actor) baseTHAC0() int {
	best := 20
	for c, level := range p.Levels {
		switch c {
		case 0, 1, 7:
			best = min(best, 20-2*((level-1)/3))
		case 2, 3, 4:
			best = min(best, 21-level)
		case 5:
			if level >= 6 {
				best = min(best, 19)
			}
		case 6:
			if level >= 9 {
				best = min(best, 16)
			} else if level >= 5 {
				best = min(best, 19)
			}
		}
	}
	return best
}

// DS:426E, grouped by the first level at which each row applies.
var saveRows = [8][]struct {
	level int
	saves [5]int
}{
	0: {{1, [5]int{10, 13, 14, 16, 15}}, {4, [5]int{9, 12, 13, 15, 14}}, {7, [5]int{7, 10, 11, 13, 12}}},
	2: {{1, [5]int{14, 15, 16, 17, 17}}, {3, [5]int{13, 14, 15, 16, 16}}, {5, [5]int{11, 12, 13, 13, 14}}, {7, [5]int{10, 11, 12, 12, 13}}},
	5: {{1, [5]int{14, 13, 11, 15, 12}}, {6, [5]int{13, 11, 9, 13, 10}}},
	6: {{1, [5]int{13, 12, 14, 16, 15}}, {5, [5]int{12, 11, 12, 15, 13}}, {9, [5]int{11, 10, 10, 14, 11}}},
}

func (p *Actor) baseSaves() [5]int {
	best := [5]int{20, 20, 20, 20, 20}
	for c, level := range p.Levels {
		for _, row := range saveRows[c] {
			if level < row.level {
				break
			}
			for i, value := range row.saves {
				best[i] = min(best[i], value)
			}
		}
	}
	return best
}

func (p *Actor) deriveLevels() {
	p.Level = 0
	for _, level := range p.Levels {
		p.Level = max(p.Level, level)
	}
	p.Saves = p.baseSaves()
	p.Attacks[0] = 2
	if p.Levels[2] >= 7 {
		p.Attacks[0] = 3
	}
	p.Cleric, p.Mage = p.Levels[0], p.Levels[5]
	cleric := [...][3]int{{}, {1}, {2}, {2, 1}, {3, 2}, {3, 3, 1}, {3, 3, 2}}[min(6, p.Cleric)]
	mage := [...][3]int{{}, {1}, {2}, {2, 1}, {3, 2}, {4, 2, 1}, {4, 2, 2}}[min(6, p.Mage)]
	for i, count := range cleric {
		if count > 0 {
			count += min([3]int{2, 2, 1}[i], max(0, p.Stats[2]-12-2*i))
		}
		p.Slots[i] = count
	}
	copy(p.Slots[3:], mage[:])
	for id := 1; id <= 55; id++ {
		s := magic.Spells[id]
		if !s.Mage && p.Slots[s.Slot()] > 0 {
			p.Known[id] = true
		}
	}
	if p.Mage == 1 {
		for _, id := range []int{11, 18, 19, 21} {
			p.Known[id] = true
		}
	}
	p.Skills = [8]int{}
	if p.Levels[6] > 0 {
		p.deriveThiefSkills()
	}
}

func (p *Actor) deriveThiefSkills() {
	base := [...][8]int{
		{},
		{30, 25, 20, 15, 10, 10, 85, 0},
		{35, 29, 25, 21, 15, 10, 86, 0},
		{40, 33, 30, 27, 20, 15, 87, 0},
		{45, 37, 35, 33, 25, 15, 88, 20},
		{50, 42, 40, 40, 31, 20, 90, 25},
		{55, 47, 45, 47, 37, 20, 92, 30},
		{60, 52, 50, 55, 43, 25, 94, 35},
		{65, 57, 55, 62, 49, 25, 96, 40},
		{70, 62, 60, 70, 56, 30, 98, 45},
	}[min(9, p.Levels[6])]
	race := [8][8]int{
		1: {0, 10, 15, 0, 0, 0, -10, -5},
		2: {5, -5, 0, 5, 10, 5},
		3: {0, 5, 10, 5, 5, 10, -15},
		4: {10, 0, 0, 0, 5},
		5: {5, 5, 5, 10, 15, 5, -15, -5},
		6: {-5, 5, 5, 0, 0, 5, 5, -10},
	}[p.Race]
	dex := [19][8]int{
		9:  {-15, -10, -10, -20, -10},
		10: {-19, -5, -10, -15, -5}, // original PP penalty, not tabletop -10
		11: {-5, 0, -5, -10},
		12: {0, 0, 0, -5},
		16: {0, -5},
		17: {5, 10, 0, 5, 5},
		18: {10, 15, 5, 10, 10},
	}[min(18, p.Stats[3])]
	for i, value := range base {
		p.Skills[i] = max(0, value+race[i]+dex[i])
	}
}
