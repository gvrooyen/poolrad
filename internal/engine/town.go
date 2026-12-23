package engine

import (
	"fmt"
	"slices"

	"pool/internal/magic"
)

func (g *game) collect() {
	for i, n := range g.coins {
		g.Money[i] += n
	}
	g.Loot = append(g.Loot, g.stock...)
}
func (g *game) goldValue() int {
	m := g.Money
	return (m[0] + 10*m[1] + 100*m[2] + 200*m[3] + 1000*m[4] + 100) / 200
}
func (g *game) pay(cost int) bool {
	if cost == 0 {
		return true
	}
	left := g.goldValue() - cost
	if left < 0 {
		g.text = "Not enough money."
		g.pause()
		return false
	}
	clear(g.Money[:3])
	g.Money[3] = left % 5
	g.Money[4] = left / 5
	return true
}
func (g *game) shop() {
	for {
		g.text = fmt.Sprintf("%s    Party funds: %d GP", g.Party[g.Selected].Name, g.goldValue())
		switch g.choose("Buy", "Sell", "View", "Exit") {
		case 0:
			g.browse("Buy")
		case 1:
			g.browse("Sell")
		case 2:
			g.inspect()
		case 3:
			g.text = ""
			return
		}
	}
}

func (g *game) browse(action string) {
	p := g.Party[g.Selected]
	list := &p.Items
	if action == "Buy" {
		list = &g.stock
	} else if action == "Take" {
		list = &g.Loot
	}
	s := &characterSheet{plain: true, inventory: action == "Items" && len(*list) > 0}
	g.sheet = s
	defer func() { g.text = ""; g.sheet = nil }()
	i := 0
	for len(*list) > 0 {
		i = (i + len(*list)) % len(*list)
		s.selected = i
		s.title = fmt.Sprintf("%-15s %-7s %2d of %2d", p.Name, action, i+1, len(*list))
		s.list = s.list[:0]
		price := 0
		for j, item := range *list {
			mark := " "
			if item[52] != 0 {
				mark = "*"
			}
			row := fmt.Sprintf("%s %.32s", mark, item.Name())
			if s.inventory {
				ready := "No"
				if item[52] != 0 {
					ready = "Yes"
				}
				row = fmt.Sprintf("%-5s%.32s", ready, item.Name())
			}
			if action == "Buy" || action == "Sell" {
				cost := item.Price()
				if action == "Sell" {
					cost /= 2
				}
				if j == i {
					price = cost
				}
				row = fmt.Sprintf("%s %-24.24s %5d GP", mark, item.Name(), cost)
			}
			s.list = append(s.list, row)
		}
		it := (*list)[i]
		verb := action
		if action == "Items" {
			verb = "Ready"
			if it[52] != 0 {
				verb = "Unready"
			}
		}
		g.text = fmt.Sprintf("%s\n* Readied    Party funds: %d GP", it.Name(), g.goldValue())
		switch g.choose(verb, "Next", "Prev", "Exit") {
		case 1:
			i++
			continue
		case 2:
			i--
			continue
		case 3:
			return
		}
		switch action {
		case "Buy", "Take":
			if len(p.Items) >= 16 {
				g.text = "Inventory full."
				g.pause()
				return
			}
			if action == "Buy" && !g.pay(price) {
				continue
			}
			it[52] = 0
			p.Items = append(p.Items, it)
			if action == "Take" {
				g.Loot = slices.Delete(g.Loot, i, i+1)
			}
		case "Items":
			if err := p.Ready(i); err != nil {
				g.text = err.Error()
				g.pause()
				continue
			}
		case "Sell":
			if it[52] != 0 {
				g.text = "Unready this item first."
				g.pause()
				continue
			}
			g.Money[4] += price / 5
			g.Money[3] += price % 5
			p.Items = slices.Delete(p.Items, i, i+1)
		}
		g.text = fmt.Sprintf("%s: %s.  AC %d   THAC0 %d", p.Name, it.Name(), p.AC, p.THAC0)
		g.pause()
	}
	g.text = "No items."
	g.pause()
}

func (g *game) temple() {
	for {
		p := g.Party[g.Selected]
		g.sheet = &characterSheet{title: "Temple services", plain: true, selected: -1, list: []string{
			"Cure Light Wounds        100 GP", "Cure Serious Wounds      350 GP",
			"Cure Critical Wounds     600 GP", "Raise Dead              5500 GP",
		}}
		g.text = fmt.Sprintf("%s   %d/%d HP\nParty funds: %d GP", p.Name, p.HP, p.MaxHP, g.goldValue())
		choice := g.choose("Light", "Serious", "Critical", "Raise", "Next", "Exit")
		g.sheet = nil
		if choice == 5 {
			g.text = ""
			return
		}
		if choice == 4 {
			g.Selected = (g.Selected + 1) % len(g.Party)
			continue
		}
		if p.Stoned || (choice == 3) != p.Dead || p.HP == p.MaxHP {
			g.text = "That service is not needed."
			g.pause()
			continue
		}
		if !g.pay([4]int{100, 350, 600, 5500}[choice]) {
			continue
		}
		if choice == 3 {
			p.HP = 1
			p.Dead = false
		} else {
			hp := []int{0, 1, 3}[choice]
			for range choice + 1 {
				hp += 1 + g.rng.Intn(8)
			}
			p.HP = min(p.HP+hp, p.MaxHP)
		}
	}
}

// Training spends the smallest denominations first and makes exact change.
func (g *game) trainingFunds() ([7]int, bool) {
	values := [...]int{1, 10, 100, 200, 1000}
	owed := 1000 * 200
	coins := g.Money
	for i, value := range values {
		if owed <= 0 {
			break
		}
		n := min(coins[i], owed/value+1)
		coins[i] -= n
		owed -= n * value
	}
	affordable := owed < 200 // round the available funds up to the next GP
	for i := len(values) - 1; i >= 0 && owed < 0; i-- {
		coins[i] += -owed / values[i]
		owed %= values[i]
	}
	return coins, affordable
}

func (p *Actor) changeLevels(mask, delta int) {
	// Preserve modifiers in the SAV and on readied gear by applying only
	// the change in base THAC0 and saves.
	oldHit, oldSaves, adjusted := p.baseTHAC0(), p.baseSaves(), p.Saves
	for c, level := range p.Levels {
		if level == 0 || mask&classBits[c] == 0 {
			continue
		}
		p.Levels[c] += delta
		if delta > 0 && p.Drained > 0 {
			p.LostHP -= p.LostHP / p.Drained
			p.Drained--
		}
	}
	p.deriveLevels()
	p.THAC0 += p.baseTHAC0() - oldHit
	for i := range p.Saves {
		p.Saves[i] += adjusted[i] - oldSaves[i]
	}
}

func (g *game) promote(p *Actor, mask int) {
	p.changeLevels(mask, 1)
	if mask&classBits[5] != 0 {
		var ids []int
		for id := 1; id <= 55; id++ {
			s := magic.Spells[id]
			if s.Mage && !p.Known[id] && p.Slots[s.Slot()] > 0 {
				ids = append(ids, id)
			}
		}
		for len(ids) > 0 {
			if id := g.bookPick(p.Name+": learn one spell", ids); id != 0 {
				p.Known[id] = true
				break
			}
		}
	}
	gain := g.gainHP(p, mask)
	p.MaxHP += gain
	p.HP += gain
	g.text = fmt.Sprintf("Congratulations! %s gains %d HP.", p.Name, gain)
}

func (g *game) training() {
	hall := int(g.Mem[0x6da8]) & 15
	if hall == 0 {
		return
	}
	for {
		p := g.Party[g.Selected]
		g.text = fmt.Sprintf("%s    XP %d    Funds %d GP\nTraining costs 1000 GP.", p.Name, p.XP, g.goldValue())
		for c, level := range p.Levels {
			if level == 0 || hall&classBits[c] == 0 {
				continue
			}
			g.text += fmt.Sprintf("\n%s level %d", classNames[c], level)
			if level+1 < len(thresholds[c]) && !p.atRaceLimit(c) {
				g.text += fmt.Sprintf("    Next: %d XP", thresholds[c][level+1])
			} else {
				g.text += " (maximum)"
			}
		}
		switch g.choose("Train", "Next", "Exit") {
		case 1:
			g.Selected = (g.Selected + 1) % len(g.Party)
			continue
		case 2:
			g.text = ""
			return
		}
		funds, affordable := g.trainingFunds()
		switch {
		case p.HP <= 0 || p.Dead || p.Poisoned || magic.Helpless(&p.Character):
			g.text = "We only train conscious people."
		case !affordable:
			g.text = "Training costs 1000 GP."
		default:
			mask := p.trainingMask() & hall
			if p.ClassMask&hall == 0 {
				g.text = "We don't train that class here."
				break
			}
			if mask == 0 {
				g.text = "Not enough experience."
				break
			}
			g.text = p.Name + " will become:"
			for c, level := range p.Levels {
				if mask&classBits[c] != 0 {
					g.text += fmt.Sprintf("\na level %d %s", level+1, classNames[c])
				}
			}
			g.text += "\nDo you wish to train?"
			if g.choose("Yes", "No") != 0 {
				continue
			}
			g.Money = funds
			g.promote(p, mask)
		}
		g.pause()
	}
}

func (g *game) unlock(lock int, pick bool) bool {
	for _, p := range g.Party {
		if p.HP <= 0 {
			continue
		}
		if pick {
			if lock == 2 && g.rng.Intn(100) < p.Skills[1] {
				return true
			}
			continue
		}
		str, extra := p.Stats[0], p.Stats[6]
		limit := 0
		if lock == 2 {
			switch {
			case str < 8:
				limit = 1
			case str < 16:
				limit = 2
			case str < 18 || str == 18 && extra <= 50:
				limit = 3
			case str == 18 && extra < 100:
				limit = 4
			case str == 18:
				limit = 5
			}
		} else {
			switch {
			case str == 18 && extra == 100:
				limit = 2
			case str == 18 && extra >= 91:
				limit = 1
			case str >= 19 && str <= 23:
				limit = (str-19)/2 + 3
			case str == 24:
				return g.rng.Intn(8) < 7
			case str == 25:
				return true
			}
		}
		if g.rng.Intn(6) < limit {
			return true
		}
	}
	return false
}
