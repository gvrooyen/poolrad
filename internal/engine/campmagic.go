package engine

import (
	"fmt"
	"slices"
	"strings"
)

func (g *game) advanceTime(minutes int) {
	g.advanceClock(minutes)
	for _, p := range g.Party {
		p.tickMagic(minutes)
	}
}

func (g *game) advanceClock(minutes int) {
	carry := minutes
	for i, limit := range [...]int{10, 6, 24, 30, 12} {
		carry += int(g.Mem[0x49c7+i])
		g.Mem[0x49c7+i] = uint16(carry % limit)
		carry /= limit
	}
	g.Mem[0x49cc] += uint16(carry)
}

func (p *Actor) spellSummary() string {
	var names []string
	for id := 1; id < len(spells); id++ {
		if n := p.countSpell(id); n > 0 {
			names = append(names, fmt.Sprintf("%s x%d", spells[id].Name, n))
		}
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

func (p *Actor) freeSlots() [6]int {
	free := p.Slots
	for _, b := range p.Spells {
		if id := b & 127; id > 0 && id <= 55 {
			free[spells[id].slot()]--
		}
	}
	return free
}

func (p *Actor) memorize(id int) bool {
	i := slices.Index(p.Spells[:], 0)
	if i < 0 || id < 1 || id > 55 || !p.Known[id] || p.freeSlots()[spells[id].slot()] <= 0 {
		return false
	}
	p.Spells[i] = byte(id) | 128
	slices.SortFunc(p.Spells[:], func(a, b byte) int { return int(a&127) - int(b&127) })
	return true
}

// Only types 61 and 62 have scroll slots (11 and 12) in ITEMS. Other
// items use the same bytes for charges and properties, not spell ids.
func (it Item) isScroll() bool { return it[0x2e] == 61 || it[0x2e] == 62 }

func (p *Actor) copyable() []int {
	var ids []int
	var marked [57]bool
	for i := range p.Items {
		it := &p.Items[i]
		if !it.isScroll() {
			continue
		}
		if p.active(18) || it[0x2e] == 62 && p.Cleric > 0 {
			it[0x35] = 0
		}
		if it[0x35] != 0 {
			continue
		}
		for _, b := range it[0x3c:] {
			id := int(b & 127)
			if id == 0 || id > 55 || p.Known[id] || p.Slots[spells[id].slot()] == 0 {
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

func (p *Actor) markScroll(id int) {
	for i := range p.Items {
		it := &p.Items[i]
		if it.isScroll() && it[0x35] == 0 {
			if j := slices.Index(it[0x3c:], byte(id)); j >= 0 {
				it[0x3c+j] |= 128
				return
			}
		}
	}
}

// Scribes are processed in inventory order, then memorisations in slot
// order. Re-scan after each scribe since removing a scroll shifts items.
func (p *Actor) pending(scribe bool) []int {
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
			if it.isScroll() {
				collect(it[0x3c:])
			}
		}
	} else {
		collect(p.Spells[:])
	}
	return ids
}

func (p *Actor) clearMarks(scribe bool) {
	if scribe {
		for i := range p.Items {
			it := &p.Items[i]
			if it.isScroll() {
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

func (g *game) clearPending() {
	for _, p := range g.Party {
		p.clearMarks(true)
		p.clearMarks(false)
	}
}

func (p *Actor) consumeScroll(i, j int) {
	it := &p.Items[i]
	it[0x3c+j] = 0
	if it[0x3c]|it[0x3d]|it[0x3e] == 0 {
		p.Items = slices.Delete(p.Items, i, i+1)
	} else {
		it[0x30]--
	}
}

func (p *Actor) finishSpell(id int) {
	for i := range p.Items {
		it := &p.Items[i]
		if !it.isScroll() {
			continue
		}
		if j := slices.Index(it[0x3c:], byte(id)|128); j >= 0 {
			p.Known[id] = true
			p.consumeScroll(i, j)
			return
		}
	}
	if i := slices.Index(p.Spells[:], byte(id)|128); i >= 0 {
		p.Spells[i] = byte(id)
	}
}

// Each character pays their own base time once per rest, even when a
// previous rest finished part of their list. All learn simultaneously.
func (p *Actor) preparation() (baseMinutes, total int) {
	for _, id := range append(p.pending(true), p.pending(false)...) {
		level := spells[id].Level
		baseMinutes = max(baseMinutes, 240)
		if level >= 3 {
			baseMinutes = 360
		}
		total += 15 * level
	}
	return baseMinutes, baseMinutes + total
}

func (g *game) rest(minutes int, healing *int) bool {
	queue := make([][]int, len(g.Party))
	due := make([]int, len(g.Party))
	for i, p := range g.Party {
		queue[i] = append(p.pending(true), p.pending(false)...)
		due[i], _ = p.preparation()
	}
	for elapsed := 5; elapsed <= minutes; elapsed += 5 {
		g.advanceTime(5)
		*healing += 5
		for i, p := range g.Party {
			if *healing == 1440 && !p.Dead && !p.Stoned {
				p.HP = min(p.MaxHP, p.HP+1)
			}
			if len(queue[i]) > 0 {
				id := queue[i][0]
				if elapsed == due[i]+15*spells[id].Level {
					p.finishSpell(id)
					queue[i] = queue[i][1:]
					due[i] = elapsed
				}
			}
		}
		*healing %= 1440
		if interval := int(g.Mem[0x6dd2]); interval > 0 {
			g.restSteps++
			if g.restSteps >= interval {
				g.restSteps = 0
				if g.rng.Intn(100) < int(g.Mem[0x6dd3]) {
					return true
				}
			}
		}
	}
	return false
}

func (g *game) restPrompt() int {
	minutes := 0
	for _, p := range g.Party {
		_, need := p.preparation()
		minutes = max(minutes, need)
	}
	unit := 2
	for {
		g.text = fmt.Sprintf("Rest time: %02d:%02d:%02d (DD:HH:MM)\nAdjusting %s. Heal 1 HP per day.", minutes/1440, minutes/60%24, minutes%60, [...]string{"days", "hours", "minutes"}[unit])
		step := [...]int{1440, 60, 5}[unit]
		switch g.choose("Rest", "Y-days", "Hours", "Mins", "Inc", "Dec", "Exit") {
		case 0:
			return minutes
		case 1:
			unit = 0
		case 2:
			unit = 1
		case 3:
			unit = 2
		case 4:
			minutes = min(100*1440-5, minutes+step)
		case 5:
			minutes = max(0, minutes-step)
		case 6:
			return 0
		}
	}
}

func (g *game) bookPick(title string, ids []int) int {
	const size = 4
	pages := (len(ids) + size - 1) / size
	page := 0
	for {
		g.text = fmt.Sprintf("%s  %d/%d", title, page+1, pages)
		options := []string{}
		list := ids[page*size : min(len(ids), (page+1)*size)]
		for i, id := range list {
			s := spells[id]
			class := "C"
			if s.Mage {
				class = "M"
			}
			g.text += fmt.Sprintf("\n%d. %s%d %s", i+1, class, s.Level, s.Name)
			options = append(options, fmt.Sprint(i+1))
		}
		switch choice := g.choose(append(options, "Next", "Prev", "Exit")...); choice {
		case len(list):
			page = (page + 1) % pages
		case len(list) + 1:
			page = (page + pages - 1) % pages
		case len(list) + 2:
			return 0
		default:
			return list[choice]
		}
	}
}

func (g *game) confirmMarks(p *Actor, verb string, scribe bool) bool {
	ids := p.pending(scribe)
	if len(ids) == 0 {
		return false
	}
	var names []string
	for _, id := range ids {
		names = append(names, spells[id].Name)
	}
	g.text = fmt.Sprintf("%s: %s these spells?\n%s", p.Name, verb, strings.Join(names, ", "))
	if g.choose("Yes", "No") == 0 {
		return true
	}
	p.clearMarks(scribe)
	return false
}

func (g *game) prepare(scribe bool) {
	p := g.Party[g.Selected]
	verb := "Memorize"
	if scribe {
		verb = "Scribe"
	}
	if p.HP <= 0 || p.Dead || p.active(36) {
		g.text = p.Name + " is in no condition to prepare spells."
		return
	}
	if g.confirmMarks(p, verb, scribe) {
		g.text = ""
		return
	}
	for {
		var ids []int
		title := p.Name + ": " + verb
		if scribe {
			ids = p.copyable()
		} else {
			free := p.freeSlots()
			for id := 1; id <= 55; id++ {
				if p.Known[id] && free[spells[id].slot()] > 0 {
					ids = append(ids, id)
				}
			}
			title += fmt.Sprintf("\nFree C:%v M:%v", free[:3], free[3:])
		}
		if len(ids) == 0 {
			if len(p.pending(scribe)) == 0 {
				g.text = p.Name + " has no free spell slots."
				if scribe {
					g.text = "No copyable spells. Try Read Magic on hidden scrolls."
				}
				return
			}
			break
		}
		id := g.bookPick(title, ids)
		if id == 0 {
			break
		}
		if scribe {
			p.markScroll(id)
		} else if !p.memorize(id) {
			break
		}
	}
	g.confirmMarks(p, verb, scribe)
	g.text = ""
}

func (g *game) campMenu() bool {
	g.clearArt()
	g.pic = 29
	defer g.clearArt()
	healing := 0
	magic := false
	for {
		p := g.Party[g.Selected]
		options := []string{"Save", "View", "Magic", "Rest", "Next", "Exit"}
		if magic {
			options = []string{"Exit", "Next", "Cast", "Memorize", "Scribe", "Display", "Rest"}
		}
		if g.text == "" {
			_, need := p.preparation()
			g.text = "\nThe party makes camp..."
			if magic || need != 0 {
				g.text = fmt.Sprintf("%s\nPreparation: %dh %dm", p.Name, need/60, need%60)
			}
		}
		cmd := options[g.choose(options...)]
		g.text = ""
		switch cmd {
		case "Save":
			g.slotMenu("Save")
		case "Exit":
			if !magic {
				return false
			}
			magic = false
		case "Next":
			g.Selected = (g.Selected + 1) % len(g.Party)
		case "View":
			g.inspect()
		case "Magic":
			magic = true
		case "Cast":
			g.campCast()
		case "Memorize", "Scribe":
			g.prepare(cmd == "Scribe")
		case "Display":
			var names []string
			for id := 1; id < len(spells); id++ {
				if p.active(id) {
					names = append(names, spells[id].Name)
				}
			}
			if len(names) == 0 {
				names = append(names, "none")
			}
			g.text = p.Name + " effects: " + strings.Join(names, ", ") + "\nMemorized: " + p.spellSummary()
		case "Rest":
			minutes := g.restPrompt()
			g.text = ""
			if minutes > 0 {
				if g.rest(minutes, &healing) {
					g.text = "The party is rudely interrupted!"
					g.pause()
					return true
				}
				g.text = fmt.Sprintf("Rested %dh %dm.\n%s ready: %s", minutes/60, minutes%60, p.Name, p.spellSummary())
			}
		}
	}
}
