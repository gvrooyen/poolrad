package engine

import (
	"fmt"
	"slices"
	"strings"

	"pool/internal/magic"
	"pool/internal/model"
	"pool/internal/world"
)

func (g *game) setup(sprite, limit, pic int) {
	g.clearArt()
	g.pic = pic
	g.head = int(g.Mem[0x6de1])
	g.sprite = sprite
	if sprite != 0 {
		g.overhead = false
	}
	g.write(0x6dc0, limit)
	x, y, d := g.position()
	distance := 0
	for distance < min(2, limit) {
		if w, _ := world.Wall(g.Geo, x, y, d); !g.outside() && w != 0 {
			break
		}
		distance++
		x, y = world.Ahead(x, y, d)
	}
	g.write(0x6dc1, distance)
}
func (g *game) encounter(a [14]operand) {
	g.setup(a[0].v, a[1].v, a[2].v)
	slow, fast := 255, 0
	for _, p := range g.Party {
		slow = min(slow, p.Move)
		fast = max(fast, p.Move)
	}
	for {
		d := g.read(0x6dc1)
		for i := range 3 {
			if t := a[9+(d+i)%3].s; t != "" {
				g.text = t
				break
			}
		}
		opt := "Advance"
		if d == 0 || g.outside() {
			opt = "Parlay"
		}
		i := g.choose("Combat", "Wait", "Flee", opt)
		if i == 3 && opt == "Parlay" {
			i++
		}
		g.text = ""
		r := a[4+i].v
		result := 1
		switch {
		case r >= 5:
			return
		case r == 2:
			if i != 0 || fast < a[13].v {
				result = 0
			}
		case i == 2:
			if r != 0 || slow >= a[12].v {
				result = 2
			}
		case r != 0 && i != 0:
			if d == 0 && (r == 4 || i == 4) {
				result = 3
			} else if d > 0 && (i >= 3 || r >= 3) {
				g.Mem[0x6dc1]--
				continue
			} else {
				g.text = "Both sides wait."
				g.pause()
				continue
			}
		}
		g.write(a[3].addr, result)
		return
	}
}
func (g *game) duel(rolf bool) {
	party, selected := g.Party, g.Selected
	p := party[selected]
	if rolf {
		opponent := *p
		opponent.Items = append([]model.Item(nil), p.Items...)
		opponent.Name = "ROLF"
		opponent.Morale = 178
		g.enemies = append(g.enemies, &opponent)
		g.combat()
		return
	}
	g.Party, g.Selected = []*Actor{p}, 0
	g.combat()
	g.Party, g.Selected = party, selected
}
func (g *game) combat() {
	defer func() { g.stock = nil; g.coins = [7]int{} }()
	if g.Mem[0x6e6c] == 1 {
		g.Mem[0x6e6c] = 0
		g.shop()
		return
	}
	if g.Mem[0x6de2] == 1 {
		g.Mem[0x6de2] = 0
		g.temple()
		return
	}
	if len(g.enemies) == 0 {
		var recipients []*Actor
		for _, a := range g.Party {
			if a.HP > 0 && !a.Active(36) {
				recipients = append(recipients, a)
			}
		}
		share := treasureXP(g.coins, g.stock) / max(1, len(recipients))
		for _, a := range recipients {
			a.award(share)
		}
		g.collect()
		g.text = fmt.Sprintf("Party treasure: %d gold, %d platinum, %d gems, %d jewels. %d items held.", g.Money[3], g.Money[4], g.Money[5], g.Money[6], len(g.Loot))
		g.pause()
		return
	}
	// A party member can side with Tyranthraxus in the pre-battle vote.
	if !slices.ContainsFunc(g.Party, func(p *Actor) bool { return !p.Enemy }) {
		g.ended = true
		g.text = "The entire party has joined the enemy."
		return
	}
	g.Party = slices.DeleteFunc(g.Party, func(p *Actor) bool {
		if p.Enemy {
			g.enemies = append(g.enemies, p)
		}
		return p.Enemy
	})
	g.Selected = min(g.Selected, len(g.Party)-1)
	b := g.battle()
	g.fight = b
	g.text = ""
	manual := func() {
		for _, p := range g.Party {
			if p.Morale < 128 && !p.Active(36) {
				p.Controlled = false
			}
		}
	}
	b.show = func(mode string) {
		switch g.key(mode) {
		case "q", " ":
			manual()
		case "alt-m", "2":
			b.quickMagic = !b.quickMagic
		}
	}
	for !b.Done {
		a := b.Actors[b.Turn]
		computer := a.Enemy || a.Morale >= 128 || b.Turn >= len(g.Party) || a.Active(36) || a.autoCast
		if a.Controlled || computer {
			b.show("auto")
			if a.Controlled || computer {
				b.Act("quick")
			}
			continue
		}
		key := g.key("turn")
		switch key {
		case "m":
			turn, round := b.Turn, b.Round
			for !b.Done && turn == b.Turn && round == b.Round {
				k := g.key("move")
				if k == "enter" || k == "e" || k == "backspace" {
					break
				}
				if _, ok := directions[k]; ok {
					b.Act(k)
				}
			}
		case "v":
			old := g.Selected
			g.Selected = b.Turn
			g.browse("Items")
			g.Selected = old
		case "a":
			g.aim("aim")
		case "t":
			b.Act("turn")
		case "d":
			opts := []string{"Guard", "Delay", "Quit"}
			if a.rangedOnly() {
				opts = opts[1:]
			}
			if b.dying() != nil {
				opts = append(opts, "Bandage")
			}
			opts = append(opts, "Speed", "Exit")
			action := opts[g.choose(opts...)]
			if action == "Speed" {
				for {
					b.Log = fmt.Sprintf("Speed = %d", g.speed)
					choice := g.choose("Slower", "Faster", "Exit")
					if choice == 2 {
						break
					}
					g.speed = max(0, min(9, g.speed+1-2*choice))
				}
			} else {
				b.Act(strings.ToLower(action))
			}
		case "q":
			a.Controlled = true
		case "alt-q":
			for _, p := range g.Party {
				p.Controlled = true
			}
			a.initiative = 20
			b.next()
		case "alt-m":
			b.quickMagic = !b.quickMagic
			b.Log = "Magic off"
			if b.quickMagic {
				b.Log = "Magic on"
			}
		case " ":
			manual()
		case "enter":
			b.Act("attack")
		case "g":
			b.Act("guard")
		case "c":
			g.aim("cast")
		default:
			b.Act(key)
		}
	}
	// Battle.advanceMagic already counted all but the final round.
	if b.Round > 0 {
		g.advanceClock(b.Round)
		for _, p := range g.Party {
			p.tickMagic(1)
		}
	}
	g.Mem[0x6e70], g.Mem[0x6e71], g.Mem[0x6e72] = 0, 0, 0
	for _, p := range g.Party {
		p.removeMagic(10)
		p.ran = false
	}
	g.Mem[0x6de3], g.Mem[0x6de6] = 0, 0
	g.Mem[0x6dc7] = 0
	g.Mem[0x6dc8] = 0
	for _, a := range b.Actors {
		if a.Enemy && (a.HP <= 0 || a.ran) {
			g.Mem[0x6dc8]++
		}
	}
	if b.duel {
		// A lost arena match leaves the duelist unconscious and the
		// bystanders free to carry on. Neither side gets the other's gear.
		g.Party[g.Selected].bleeding = 0
	} else if !b.Won && b.Fled {
		g.Mem[0x6dc7] = 129
	} else if !b.Won {
		g.Mem[0x6dc7] = 128
		g.ended = true
	} else {
		g.coins, g.stock = b.coins, b.loot
		g.collect()
	}
	g.text = b.Log
	g.pause()
	g.fight = nil
	g.enemies = nil
	g.clearArt()
}

func (g *game) aim(action string) {
	b := g.fight
	a := b.Actors[b.Turn]
	if action == "cast" {
		ids := magic.ReadySpells(&a.Character, true)
		if !b.canCast(a) || len(ids) == 0 {
			b.Log = "Cannot cast"
			return
		}
		defer func() { b.spellID = 0 }()
		for i := 0; ; {
			id := ids[i]
			source := "Scroll"
			if n := magic.CountSpell(&a.Character, id); n > 0 {
				source = fmt.Sprintf("Ready: %d", n)
			}
			b.Log = fmt.Sprintf("Spell %d of %d\n%s\nLevel %d\n%s", i+1, len(ids), magic.Spells[id].Name, magic.Spells[id].Level, source)
			switch g.choose("Cast", "Next", "Prev", "Exit") {
			case 0:
				b.spellID = id
			case 1:
				i = (i + 1) % len(ids)
				continue
			case 2:
				i = (i + len(ids) - 1) % len(ids)
				continue
			case 3:
				b.Log = "Cast cancelled"
				return
			}
			break
		}
	}
	var targets []*Actor
	for _, t := range b.Actors {
		if action == "cast" {
			if !b.validSpellTarget(a, t, b.spellID) {
				continue
			}
		} else if !t.Enemy || t.HP == 0 || t.ran || t.hiddenFrom(a) || !b.field.Visible(a.footprint(), t.footprint()) {
			continue
		}
		targets = append(targets, t)
	}
	if len(targets) == 0 {
		b.Log = "No valid target"
		return
	}
	defer func() { b.target = nil }()
	i := 0
	centered := false
	for {
		t := targets[i]
		b.target = t
		verb := "Attack"
		if action == "cast" {
			verb = magic.Spells[b.spellID].Name
		} else if b.canShoot(a, t) {
			verb = "Fire"
		} else if missileDistance(a, t) > 1 {
			verb = "Out of reach"
		}
		b.Log = fmt.Sprintf("%s\nTarget %d of %d", verb, i+1, len(targets))
		if centered {
			b.target = a
			b.Log = "Select a target"
		}
		switch g.key("aim") {
		case "left", "up", "p":
			i = (i + len(targets) - 1) % len(targets)
			centered = false
		case "right", "down", "n":
			i = (i + 1) % len(targets)
			centered = false
		case "c":
			centered = !centered
		case "t", "enter":
			if centered {
				centered = false
				continue
			}
			b.Act(action)
			return
		case "backspace", "e":
			b.Log = "Aim cancelled"
			return
		}
	}
}

func (g *game) damage(flags, count, sides, bonus, save int) {
	roll := func() int {
		v := bonus
		for range count {
			v += 1 + g.rng.Intn(max(sides, 1))
		}
		return v & 255
	}
	hit := func(p *Actor, v int) {
		if p.Dead {
			return
		}
		if v > p.HP+10 {
			g.say(p.Name + " dies. ")
		} else {
			g.say(fmt.Sprintf("%s is hit FOR %d points of Damage. ", p.Name, v))
		}
		p.Dead = v >= p.HP+10
		p.HP = max(0, p.HP-v)
	}
	// DAMAGE rolls the damage before choosing a victim. Even a missed
	// attack rolls the damage for the next iteration.
	v := roll()
	i := g.Selected
	if flags&64 == 0 {
		i = g.rng.Intn(len(g.Party))
	}
	if flags&128 == 0 {
		for range flags {
			p := g.Party[g.rng.Intn(len(g.Party))]
			r := 1 + g.rng.Intn(20)
			if r == 20 || r != 1 && r+save > 60-p.AC {
				hit(p, v)
			}
			v = roll()
		}
	} else {
		targets := g.Party
		category := save & 7
		noSave := flags&96 == 96
		if flags&64 == 0 {
			if save&128 != 0 {
				i = g.Selected
				noSave = category == 1
				category--
			}
			targets = targets[i : i+1]
		}
		for _, p := range targets {
			if noSave || 1+g.rng.Intn(20)+(flags&31) < p.Saves[max(0, min(category, 4))] {
				hit(p, v)
			}
		}
	}
	g.ended = true
	for _, p := range g.Party {
		if p.HP > 0 {
			g.ended = false
		}
	}
	g.pause()
}
