package magic

import (
	"slices"

	"pool/internal/model"
)

// The high bit marks a pending spell. It reserves a slot immediately,
// but CountSpell ignores it until the character finishes resting.
func FreeSlots(p *model.Character) [6]int {
	free := p.Slots
	for _, b := range p.Spells {
		if id := b & 127; id > 0 && id <= 55 {
			free[Spells[id].Slot()]--
		}
	}
	return free
}

func Memorize(p *model.Character, id int) bool {
	i := slices.Index(p.Spells[:], 0)
	if i < 0 || id < 1 || id > 55 || !p.Known[id] || FreeSlots(p)[Spells[id].Slot()] <= 0 {
		return false
	}
	p.Spells[i] = byte(id) | 128
	slices.SortFunc(p.Spells[:], func(a, b byte) int { return int(a&127) - int(b&127) })
	return true
}

// Copyable also identifies scrolls the character can decipher now.
func Copyable(p *model.Character) []int {
	var ids []int
	var marked [57]bool
	for i := range p.Items {
		it := &p.Items[i]
		if !it.IsScroll() {
			continue
		}
		if p.Active(18) || it[0x2e] == 62 && p.Cleric > 0 {
			it[0x35] = 0
		}
		if it[0x35] != 0 {
			continue
		}
		for _, b := range it[0x3c:] {
			id := int(b & 127)
			if id == 0 || id > 55 || p.Known[id] || p.Slots[Spells[id].Slot()] == 0 {
				continue
			}
			if b >= 128 {
				marked[id] = true
			} else if !marked[id] && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

func MarkScroll(p *model.Character, id int) {
	for i := range p.Items {
		it := &p.Items[i]
		if it.IsScroll() && it[0x35] == 0 {
			if j := slices.Index(it[0x3c:], byte(id)); j >= 0 {
				it[0x3c+j] |= 128
				return
			}
		}
	}
}

// Scribes are processed in inventory order, then memorisations in slot
// order. Re-scan after each scribe since removing a scroll shifts items.
func Pending(p *model.Character, scribe bool) []int {
	var ids []int
	collect := func(data []byte) {
		for _, b := range data {
			if b > 128 && b <= 128+55 {
				ids = append(ids, int(b&127))
			}
		}
	}
	if scribe {
		for _, it := range p.Items {
			if it.IsScroll() {
				collect(it[0x3c:])
			}
		}
	} else {
		collect(p.Spells[:])
	}
	return ids
}

func ClearMarks(p *model.Character, scribe bool) {
	if scribe {
		for i := range p.Items {
			it := &p.Items[i]
			if it.IsScroll() {
				for j := 0x3c; j < len(it); j++ {
					it[j] &= 127
				}
			}
		}
	} else {
		for i, b := range p.Spells {
			if b >= 128 {
				p.Spells[i] = 0
			}
		}
	}
}

func ConsumeScroll(p *model.Character, i, j int) {
	it := &p.Items[i]
	it[0x3c+j] = 0
	if it[0x3c]|it[0x3d]|it[0x3e] == 0 {
		p.Items = slices.Delete(p.Items, i, i+1)
	} else {
		it[0x30]--
	}
}

func FinishSpell(p *model.Character, id int) {
	for i := range p.Items {
		it := &p.Items[i]
		if !it.IsScroll() {
			continue
		}
		if j := slices.Index(it[0x3c:], byte(id)|128); j >= 0 {
			p.Known[id] = true
			ConsumeScroll(p, i, j)
			return
		}
	}
	if i := slices.Index(p.Spells[:], byte(id)|128); i >= 0 {
		p.Spells[i] = byte(id)
	}
}

type Lesson struct {
	SpellID, DueMinute int
}

// Preparation schedules scribing before memorization. A new rest always
// incurs the base time again, even if a previous rest completed some spells.
func Preparation(p *model.Character) ([]Lesson, int) {
	ids := append(Pending(p, true), Pending(p, false)...)
	if len(ids) == 0 {
		return nil, 0
	}
	minutes := 240
	for _, id := range ids {
		if Spells[id].Level >= 3 {
			minutes = 360
			break
		}
	}
	lessons := make([]Lesson, len(ids))
	for i, id := range ids {
		minutes += 15 * Spells[id].Level
		lessons[i] = Lesson{SpellID: id, DueMinute: minutes}
	}
	return lessons, minutes
}
