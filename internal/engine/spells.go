package engine

import "slices"

type targetKind int

const (
	foe targetKind = iota
	self
	ally
	group
	either
	fallen
)

type spell struct {
	Name                     string
	Mage                     bool
	Level                    int
	Target                   targetKind
	Range, ReachPerLevel     int
	Minutes, MinutesPerLevel int
}

func (s spell) slot() int {
	if s.Mage {
		return s.Level + 2
	}
	return s.Level - 1
}

func (s spell) power(a *Actor) int {
	if a.readingScroll {
		return 6
	}
	if s.Mage {
		return max(1, a.Mage)
	}
	return max(1, a.Cleric)
}

// Spell numbers are shared by SAV, MONCHA and scroll records. Negative range
// requires a successful touch attack. A zero duration may be permanent.
var spells = [57]spell{
	1:  {"Bless", false, 1, group, 6, 0, 6, 0},
	2:  {"Curse", false, 1, foe, 6, 0, 6, 0},
	3:  {"Cure Light Wounds", false, 1, ally, 0, 0, 0, 0},
	4:  {"Cause Light Wounds", false, 1, foe, -1, 0, 0, 0},
	5:  {"Detect Magic", false, 1, self, 3, 0, 10, 0},
	6:  {"Protection from Evil", false, 1, ally, 0, 0, 0, 3},
	7:  {"Protection from Good", false, 1, ally, 0, 0, 0, 3},
	8:  {"Resist Cold", false, 1, ally, 0, 0, 0, 10},
	9:  {"Burning Hands", true, 1, foe, 0, 0, 0, 0},
	10: {"Charm Person", true, 1, foe, 12, 0, 0, 0},
	11: {"Detect Magic", true, 1, self, 0, 0, 0, 2},
	12: {"Enlarge", true, 1, ally, 0, 2, 0, 10},
	13: {"Reduce", true, 1, either, 0, 2, 0, 10},
	14: {"Friends", true, 1, self, 0, 0, 0, 1},
	15: {"Magic Missile", true, 1, foe, 6, 4, 0, 0},
	16: {"Protection from Evil", true, 1, ally, 0, 0, 0, 2},
	17: {"Protection from Good", true, 1, ally, 0, 0, 0, 2},
	18: {"Read Magic", true, 1, self, 0, 0, 0, 2},
	19: {"Shield", true, 1, self, 0, 0, 0, 5},
	20: {"Shocking Grasp", true, 1, foe, -1, 0, 0, 0},
	21: {"Sleep", true, 1, foe, 3, 4, 0, 5},
	22: {"Find Traps", false, 2, self, 0, 0, 30, 0},
	23: {"Hold Person", false, 2, foe, 6, 0, 4, 1},
	24: {"Resist Fire", false, 2, ally, 0, 0, 0, 10},
	25: {"Silence 15' Radius", false, 2, foe, 12, 0, 0, 2},
	26: {"Slow Poison", false, 2, ally, 0, 0, 0, 60},
	27: {"Snake Charm", false, 2, foe, 3, 0, 0, 0},
	28: {"Spiritual Hammer", false, 2, self, 3, 0, 0, 1},
	29: {"Detect Invisibility", true, 2, self, 0, 4, 0, 5},
	30: {"Invisibility", true, 2, ally, 0, 0, 0, 0},
	31: {"Knock", true, 2, foe, 0, 0, 0, 0},
	32: {"Mirror Image", true, 2, self, 0, 0, 0, 2},
	33: {"Ray of Enfeeblement", true, 2, foe, 1, 1, 0, 1},
	34: {"Stinking Cloud", true, 2, foe, 3, 0, 0, 1},
	35: {"Strength", true, 2, ally, 0, 0, 0, 60},
	36: {"Animate Dead", false, 3, fallen, 1, 0, 0, 0},
	37: {"Cure Blindness", false, 3, ally, 0, 0, 0, 0},
	38: {"Cause Blindness", false, 3, foe, -1, 0, 0, 0},
	39: {"Cure Disease", false, 3, ally, 0, 0, 0, 0},
	40: {"Cause Disease", false, 3, foe, -1, 0, 0, 0},
	41: {"Dispel Magic", false, 3, either, 6, 0, 0, 0},
	42: {"Prayer", false, 3, self, 0, 0, 0, 1},
	43: {"Remove Curse", false, 3, ally, 0, 0, 0, 0},
	44: {"Bestow Curse", false, 3, foe, -1, 0, 0, 10},
	45: {"Blink", true, 3, self, 0, 0, 0, 1},
	46: {"Dispel Magic", true, 3, either, 12, 0, 0, 1},
	47: {"Fireball", true, 3, foe, 10, 1, 0, 0},
	48: {"Haste", true, 3, group, 6, 0, 3, 1},
	49: {"Hold Person", true, 3, foe, 12, 0, 0, 2},
	50: {"Invisibility 10' Radius", true, 3, group, 0, 0, 0, 0},
	51: {"Lightning Bolt", true, 3, foe, 4, 1, 0, 0},
	52: {"Protection from Evil 10' Radius", true, 3, ally, 0, 0, 0, 2},
	53: {"Protection from Good 10' Radius", true, 3, ally, 0, 0, 0, 2},
	54: {"Protection from Normal Missiles", true, 3, ally, 0, 0, 0, 10},
	55: {"Slow", true, 3, foe, 9, 1, 3, 1},
	56: {"Restoration", false, 7, ally, 0, 0, 0, 0},
}

func (a *Actor) countSpell(id int) int {
	n := 0
	for _, v := range a.Spells {
		if int(v) == id {
			n++
		}
	}
	return n
}

func (a *Actor) spendSpell(id int) bool {
	i := slices.Index(a.Spells[:], byte(id))
	if id <= 0 || id >= len(spells) || i < 0 {
		return false
	}
	a.Spells[i] = 0
	return true
}

func (a *Actor) scrollIndex(id int) int {
	for i, it := range a.Items {
		if !it.IsScroll() || it[0x34] == 0 || !slices.Contains(it[0x3c:], byte(id)) {
			continue
		}
		if spells[id].Mage && it[0x2e] == 61 && a.Mage > 0 && (it[0x35] == 0 || a.active(18)) ||
			!spells[id].Mage && it[0x2e] == 62 && a.Cleric > 0 {
			return i
		}
	}
	return -1
}

func (a *Actor) readySpells(combat bool) []int {
	var ids []int
	add := func(v byte) {
		id := int(v)
		if id == 0 || id >= len(spells) || slices.Contains(ids, id) {
			return
		}
		if combat && slices.Contains([]int{14, 18, 22, 31, 35, 39}, id) || !combat && (spells[id].Target == foe || id == 45) {
			return
		}
		ids = append(ids, id)
	}
	for _, v := range a.Spells {
		add(v)
	}
	for _, it := range a.Items {
		if it.IsScroll() && it[0x34] != 0 {
			for _, v := range it[0x3c:] {
				if v > 0 && int(v) < len(spells) && a.scrollIndex(int(v)) >= 0 {
					add(v)
				}
			}
		}
	}
	return ids
}
