package engine

import (
	"fmt"
	"strings"

	"pool/internal/magic"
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
	for id := 1; id < len(magic.Spells); id++ {
		if n := magic.CountSpell(&p.Character, id); n > 0 {
			names = append(names, fmt.Sprintf("%s x%d", magic.Spells[id].Name, n))
		}
	}
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ", ")
}

func (g *game) clearPending() {
	for _, p := range g.Party {
		magic.ClearMarks(&p.Character, true)
		magic.ClearMarks(&p.Character, false)
	}
}

func (g *game) rest(minutes int, healing *int) bool {
	queue := make([][]magic.Lesson, len(g.Party))
	for i, p := range g.Party {
		queue[i], _ = magic.Preparation(&p.Character)
	}
	for elapsed := 5; elapsed <= minutes; elapsed += 5 {
		g.advanceTime(5)
		*healing += 5
		for i, p := range g.Party {
			if *healing == 1440 && !p.Dead && !p.Stoned {
				p.HP = min(p.MaxHP, p.HP+1)
			}
			if len(queue[i]) > 0 && elapsed == queue[i][0].DueMinute {
				magic.FinishSpell(&p.Character, queue[i][0].SpellID)
				queue[i] = queue[i][1:]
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
		_, need := magic.Preparation(&p.Character)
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
			s := magic.Spells[id]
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
	ids := magic.Pending(&p.Character, scribe)
	if len(ids) == 0 {
		return false
	}
	var names []string
	for _, id := range ids {
		names = append(names, magic.Spells[id].Name)
	}
	g.text = fmt.Sprintf("%s: %s these spells?\n%s", p.Name, verb, strings.Join(names, ", "))
	if g.choose("Yes", "No") == 0 {
		return true
	}
	magic.ClearMarks(&p.Character, scribe)
	return false
}

func (g *game) prepare(scribe bool) {
	p := g.Party[g.Selected]
	verb := "Memorize"
	if scribe {
		verb = "Scribe"
	}
	if p.HP <= 0 || p.Dead || p.Active(36) {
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
			ids = magic.Copyable(&p.Character)
		} else {
			free := magic.FreeSlots(&p.Character)
			for id := 1; id <= 55; id++ {
				if p.Known[id] && free[magic.Spells[id].Slot()] > 0 {
					ids = append(ids, id)
				}
			}
			title += fmt.Sprintf("\nFree C:%v M:%v", free[:3], free[3:])
		}
		if len(ids) == 0 {
			if len(magic.Pending(&p.Character, scribe)) == 0 {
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
			magic.MarkScroll(&p.Character, id)
		} else if !magic.Memorize(&p.Character, id) {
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
	inMagicMenu := false
	for {
		p := g.Party[g.Selected]
		options := []string{"Save", "View", "Magic", "Rest", "Next", "Exit"}
		if inMagicMenu {
			options = []string{"Exit", "Next", "Cast", "Memorize", "Scribe", "Display", "Rest"}
		}
		if g.text == "" {
			_, need := magic.Preparation(&p.Character)
			g.text = "\nThe party makes camp..."
			if inMagicMenu || need != 0 {
				g.text = fmt.Sprintf("%s\nPreparation: %dh %dm", p.Name, need/60, need%60)
			}
		}
		cmd := options[g.choose(options...)]
		g.text = ""
		switch cmd {
		case "Save":
			g.slotMenu("Save")
		case "Exit":
			if !inMagicMenu {
				return false
			}
			inMagicMenu = false
		case "Next":
			g.Selected = (g.Selected + 1) % len(g.Party)
		case "View":
			g.inspect()
		case "Magic":
			inMagicMenu = true
		case "Cast":
			g.campCast()
		case "Memorize", "Scribe":
			g.prepare(cmd == "Scribe")
		case "Display":
			var names []string
			for id := 1; id < len(magic.Spells); id++ {
				if p.Active(id) {
					names = append(names, magic.Spells[id].Name)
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
