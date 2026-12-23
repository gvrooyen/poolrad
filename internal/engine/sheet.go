package engine

import (
	"encoding/binary"
	"fmt"
	"strings"

	"pool/internal/magic"
)

var portraitHeads = [...]int{0, 0, 8, 9, 13, 16, 18, 22, 34, 45, 51, 53, 57, 67, 68}
var portraitBodies = [...]int{0, 1, 2, 3, 4, 7, 8, 18, 24, 26, 33, 35, 37}

func (g *game) drawSheet(c canvas) {
	s := g.sheet
	if s.viewing {
		g.drawView(c, s.hero)
		return
	}
	if s.inventory && len(g.options) > 1 {
		c.frame(0, 0, 39, 2)
		c.frame(0, 2, 39, 23)
		name := g.Party[g.Selected].Name + "'s"
		c.glyphs(16, 16, 2, aqua, name)
		c.glyphs(16*(2+len(name)), 16, 2, green, "Items")
		c.glyphs(16, 48, 2, white, "Ready Item")
		start := max(0, s.selected-17)
		for i := start; i < min(start+18, len(s.list)); i++ {
			col := green
			if i == s.selected {
				col = white
			}
			c.glyphs(32, 80+16*(i-start), 2, col, s.list[i])
		}
		return
	}
	c.frame(0, 0, 39, 19)
	c.frame(0, 19, 39, 23)
	switch {
	case s.hero != nil:
		s.hero.drawStats(c)
	case s.list != nil:
		c.glyphs(48, 32, 2, white, s.title)
		start := max(0, s.selected/14*14)
		for i := start; i < min(start+14, len(s.list)); i++ {
			name := s.list[i]
			y := 64 + (i-start)*16
			col := aqua
			if i == s.selected {
				col = white
				c.glyphs(32, y, 2, gold, ">")
			}
			if !s.plain {
				name = fmt.Sprintf("%2d. %s", i+1, name)
			}
			c.glyphs(64, y, 2, col, name)
		}
	default:
		c.glyphs(32, 32, 2, white, fmt.Sprintf("Adventurers               %d of 6", len(s.group)))
		if len(s.group) == 0 {
			c.blit(picture("title", 0, 2, 0), 128, 64, 384, 220)
		}
		for i, a := range s.group {
			y := 64 + 38*i
			col := aqua
			if i == s.selected {
				col = white
				c.glyphs(32, y, 2, gold, ">")
			}
			c.blit(combatIcon(a.Look, false), 56, y-6, 32, 32)
			c.glyphs(112, y, 2, col, a.Name)
			c.glyphs(400, y, 2, green, raceNames[a.Race])
			c.glyphs(112, y+16, 2, green, classNames[a.Class])
			c.glyphs(544, y, 2, gold, fmt.Sprintf("%2dHP", a.HP))
		}
	}
	text := g.text
	if g.mode == "input" {
		text += " " + g.input + "_"
	}
	rows := lines(text, 38)
	if len(rows) > 3 {
		for i, line := range lines(text, 76) {
			c.label(16, 320+10*i, green, line)
		}
	} else {
		for i, line := range rows {
			c.glyphs(16, 320+16*i, 2, green, line)
		}
	}
}

func (g *game) drawView(c canvas, a *Actor) {
	c.frame(0, 0, 39, 23)
	c.frame(27, 0, 39, 12)
	if a.Look.Size != 0 {
		c.blit(picture("head", 3, portraitHeads[a.Look.Head], 0), 448, 16, 176, 80)
		c.blit(picture("body", 3, portraitBodies[a.Look.Body], 0), 448, 96, 176, 96)
	} else {
		c.blit(picture("cpic", g.disk(), a.Icon, 0), 488, 56, 96, 96)
	}
	c.glyphs(16, 16, 2, aqua, a.Name)
	c.glyphs(16, 48, 2, white, fmt.Sprintf("%s %s Age %d", genders[a.Gender], raceNames[a.Race], a.Age))
	c.glyphs(16, 64, 2, white, alignments[a.Alignment])
	c.glyphs(16, 80, 2, white, classNames[a.Class])
	for i, stat := range statNames[:6] {
		value := fmt.Sprintf("%s %d", stat, a.Stats[i])
		if i == 0 && a.Stats[6] != 0 {
			value += fmt.Sprintf("(%02d)", a.Stats[6]%100)
		}
		c.glyphs(16, 112+16*i, 2, green, value)
	}
	row := 7
	for i, coin := range []string{"Jewelry", "Gems", "Platinum", "Gold", "Electrum", "Silver", "Copper"} {
		if amount := g.Money[6-i]; amount > 0 {
			c.glyphs(192, row*16, 2, green, fmt.Sprintf("%8s %d", coin, amount))
			row++
		}
	}
	var levels []string
	for _, level := range a.Levels {
		if level > 0 {
			levels = append(levels, fmt.Sprint(level))
		}
	}
	c.glyphs(16, 240, 2, white, fmt.Sprintf("Level %-10sExp %d", strings.Join(levels, "/"), a.XP))
	field := func(x, y int, label string, value any) {
		c.glyphs(x*16, y*16, 2, white, label)
		c.glyphs((x+len(label)+1)*16, y*16, 2, green, fmt.Sprint(value))
	}
	field(1, 17, "AC", magic.ArmorClass(&a.Character))
	field(1, 18, "HP", a.HP)
	field(9, 17, "THAC0", a.THAC0)
	damage := fmt.Sprintf("%dD%d", a.Dice[0], a.Sides[0])
	if a.Bonus[0] != 0 {
		damage += fmt.Sprintf("%+d", a.Bonus[0])
	}
	field(8, 18, "Damage", damage)
	weight := 0
	armor, shield := "None", "None"
	for _, item := range a.Items {
		weight += int(binary.LittleEndian.Uint16(item[0x37:])) * max(1, int(item[0x39]))
		if item[52] != 0 {
			switch library.Items.Entry(item)[0] {
			case 1:
				shield = item.Name()
			case 2:
				armor = item.Name()
			}
		}
	}
	field(22, 17, "Gear weight", weight)
	field(25, 18, "Movement", a.Move)
	field(1, 20, "Weapon", a.weaponName())
	field(2, 21, "Armor", armor)
	field(1, 22, "Shield", shield)
}

func (a *Actor) drawStats(c canvas) {
	l := a.Look
	c.frame(26, 0, 39, 13)
	c.blit(picture("head", 3, portraitHeads[l.Head], 0), 448, 16, 176, 80)
	c.blit(picture("body", 3, portraitBodies[l.Body], 0), 448, 96, 176, 96)
	c.blit(combatIcon(l, false), 448, 224, 72, 72)
	c.blit(combatIcon(l, true), 544, 224, 72, 72)
	name := a.Name
	if name == "" {
		name = "New character"
	}
	c.glyphs(16, 16, 2, white, name)
	c.glyphs(16, 48, 2, aqua, fmt.Sprintf("%s %s  Age %d", genders[a.Gender], raceNames[a.Race], a.Age))
	c.glyphs(16, 64, 2, aqua, alignments[a.Alignment])
	c.glyphs(16, 80, 2, green, classNames[a.Class])
	var levels []string
	for _, n := range a.Levels {
		if n > 0 {
			levels = append(levels, fmt.Sprint(n))
		}
	}
	c.glyphs(16, 112, 2, white, fmt.Sprintf("Level %-5s XP %d", strings.Join(levels, "/"), a.XP))
	for i, stat := range statNames[:6] {
		value := fmt.Sprint(a.Stats[i])
		if i == 0 && a.Stats[6] > 0 {
			value += fmt.Sprintf("/%02d", a.Stats[6]%100)
		}
		c.glyphs(16, 144+i*16, 2, aqua, stat)
		c.glyphs(96, 144+i*16, 2, green, value)
	}
	for i, line := range []string{fmt.Sprintf("HP    %d/%d", a.HP, a.MaxHP), fmt.Sprintf("AC    %d", magic.ArmorClass(&a.Character)), fmt.Sprintf("THAC0 %d", a.THAC0), fmt.Sprintf("Move  %d", a.Move), fmt.Sprintf("Gold  %d", a.Money[3])} {
		c.glyphs(208, 144+i*16, 2, green, line)
	}
	c.glyphs(16, 256, 2, white, "Saving throws")
	c.glyphs(16, 272, 2, green, fmt.Sprintf("%d  %d  %d  %d  %d", a.Saves[0], a.Saves[1], a.Saves[2], a.Saves[3], a.Saves[4]))
}
