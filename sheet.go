package main

import (
	"fmt"
	"strings"
)

var portraitHeads = [...]int{0, 0, 8, 9, 13, 16, 18, 22, 34, 45, 51, 53, 57, 67, 68}
var portraitBodies = [...]int{0, 1, 2, 3, 4, 7, 8, 18, 24, 26, 33, 35, 37}

func (g *game) drawSheet(c canvas) {
	s := g.sheet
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
			c.blit(a.Look.pose(false), 56, y-6, 32, 32)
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

func (a *Actor) drawStats(c canvas) {
	l := a.Look
	c.frame(26, 0, 39, 13)
	c.blit(picture("head", 3, portraitHeads[l.Head], 0), 448, 16, 176, 80)
	c.blit(picture("body", 3, portraitBodies[l.Body], 0), 448, 96, 176, 96)
	c.blit(l.pose(false), 448, 224, 72, 72)
	c.blit(l.pose(true), 544, 224, 72, 72)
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
	for i, line := range []string{fmt.Sprintf("HP    %d/%d", a.HP, a.MaxHP), fmt.Sprintf("AC    %d", a.armorClass()), fmt.Sprintf("THAC0 %d", a.THAC0), fmt.Sprintf("Move  %d", a.Move), fmt.Sprintf("Gold  %d", a.Money[3])} {
		c.glyphs(208, 144+i*16, 2, green, line)
	}
	c.glyphs(16, 256, 2, white, "Saving throws")
	c.glyphs(16, 272, 2, green, fmt.Sprintf("%d  %d  %d  %d  %d", a.Saves[0], a.Saves[1], a.Saves[2], a.Saves[3], a.Saves[4]))
}
