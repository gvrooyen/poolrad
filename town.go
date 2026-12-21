package main

import (
	"fmt"
	"slices"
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
	defer func() { g.text = "" }()
	i := 0
	for len(*list) > 0 {
		i = (i + len(*list)) % len(*list)
		it := (*list)[i]
		price := it.Price()
		if action == "Sell" {
			price /= 2
		}
		verb := action
		if action == "Items" {
			verb = "Ready"
			if it[52] != 0 {
				verb = "Unready"
			}
		}
		g.text = fmt.Sprintf("%s    %d / %d    %s\n%s    %d GP    Party funds: %d GP", p.Name, i+1, len(*list), action, it.Name(), price, g.goldValue())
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
		g.text = fmt.Sprintf("%s   %d/%d HP    Party funds: %d GP\nLight 100 GP   Serious 350 GP   Critical 600 GP   Raise dead 5500 GP", p.Name, p.HP, p.MaxHP, g.goldValue())
		choice := g.choose("Light", "Serious", "Critical", "Raise", "Next", "Exit")
		if choice == 5 {
			g.text = ""
			return
		}
		if choice == 4 {
			g.Selected = (g.Selected + 1) % len(g.Party)
			continue
		}
		if (choice == 3) != p.Dead || p.HP == p.MaxHP {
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

var thresholds = map[int][]int{
	0: {0, 0, 1501, 3001, 6001, 13001, 27501},
	2: {0, 0, 2001, 4001, 8001, 18001, 35001, 70001, 125001},
	5: {0, 0, 2501, 5001, 10001, 22501, 40001},
	6: {0, 0, 1251, 2501, 5001, 10001, 20001, 42501, 70001, 110001},
}

func (g *game) trainMagic(p *Actor, level int) bool {
	switch p.Class {
	case 0:
		counts := [...][3]int{{}, {1}, {2}, {2, 1}, {3, 2}, {3, 3, 1}, {3, 3, 2}}[level]
		for i, count := range counts {
			if count > 0 {
				count += min([3]int{2, 2, 1}[i], max(0, p.Stats[2]-12-2*i))
			}
			p.Slots[i] = count
		}
		p.Cleric = level
		for id := 1; id <= 55; id++ {
			s := spells[id]
			if !s.Mage && p.Slots[s.slot()] > 0 {
				p.Known[id] = true
			}
		}
	case 5:
		counts := [...][3]int{{}, {1}, {2}, {2, 1}, {3, 2}, {4, 2, 1}, {4, 2, 2}}[level]
		var ids []int
		for id := 1; id <= 55; id++ {
			s := spells[id]
			if s.Mage && !p.Known[id] && counts[s.Level-1] > 0 {
				ids = append(ids, id)
			}
		}
		if len(ids) > 0 {
			id := g.bookPick(p.Name+": learn one spell", ids)
			if id == 0 {
				return false
			}
			p.Known[id] = true
		}
		copy(p.Slots[3:], counts[:])
		p.Mage = level
	}
	return true
}

func (g *game) training() {
	for {
		p := g.Party[g.Selected]
		next := p.Level + 1
		table := thresholds[p.Class]
		g.text = fmt.Sprintf("Training hall    %s    Level %d    XP %d    Funds %d GP", p.Name, p.Level, p.XP, g.goldValue())
		if next < len(table) {
			g.text += fmt.Sprintf("\nNext level: %d XP. Training costs 1000 GP.", table[next])
		}
		switch g.choose("Train", "Next", "Exit") {
		case 1:
			g.Selected = (g.Selected + 1) % len(g.Party)
			continue
		case 2:
			g.text = ""
			return
		}
		if p.HP <= 0 || next >= len(table) || p.XP < table[next] {
			g.text = "Not eligible for training."
			g.pause()
			continue
		}
		funds := g.Money
		if !g.pay(1000) {
			continue
		}
		if !g.trainMagic(p, next) {
			g.Money = funds
			continue
		}
		p.Level++
		gain := 1 + g.rng.Intn(map[int]int{0: 8, 2: 10, 5: 4, 6: 6}[p.Class])
		p.MaxHP += gain
		p.HP += gain
		if p.Class == 2 {
			p.THAC0--
			if p.Level == 7 {
				p.Attacks[0] = 3
			}
		}
		g.text = fmt.Sprintf("%s reaches level %d and gains %d HP.", p.Name, p.Level, gain)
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
