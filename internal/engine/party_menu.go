package engine

import (
	"fmt"
	"slices"
	"strings"

	"pool/internal/model"
)

type characterSheet struct {
	hero      *Actor
	group     []*Actor
	selected  int
	list      []string
	title     string
	plain     bool
	viewing   bool
	inventory bool
}

// Work on a separate roster until Begin. Leaving the editor must not
// replace the imported party, pool its money twice or alter the DOS saves.
func (g *game) createParty() bool {
	s := &characterSheet{}
	g.sheet = s
	defer func() { g.sheet = nil; g.text = "" }()
	for {
		s.hero = nil
		options := []string{"Create", "Exit"}
		g.text = "Create up to six adventurers."
		if len(s.group) > 0 {
			options = []string{"Create", "Next", "View", "Modify", "Drop", "Begin", "Exit"}
			if len(s.group) == 6 {
				options = options[1:]
			}
			g.text = "Begin with this party when ready.\nBuy equipment in New Phlan."
		}
		switch options[g.choose(options...)] {
		case "Create":
			if a := g.createHero(); a != nil {
				s.selected = len(s.group)
				s.group = append(s.group, a)
			}
		case "Next":
			s.selected = (s.selected + 1) % len(s.group)
		case "View":
			s.hero = s.group[s.selected]
			g.text = ""
			g.pause()
		case "Modify":
			s.hero = s.group[s.selected]
			for {
				g.text = "Modify " + s.hero.Name
				cmd := g.choose("Abilities", "Portrait", "Icon", "Exit")
				if cmd == 3 {
					break
				}
				switch cmd {
				case 0:
					g.editStats(s.hero)
				case 1:
					g.portraitMenu(&s.hero.Look)
				case 2:
					g.iconMenu(&s.hero.Look)
				}
			}
		case "Drop":
			g.text = "Remove " + s.group[s.selected].Name + "?"
			if g.choose("No", "Yes") == 1 {
				s.group = slices.Delete(s.group, s.selected, s.selected+1)
				s.selected = 0
			}
		case "Begin":
			g.setParty(s.group)
			return true
		case "Exit":
			g.text = "Discard this party?"
			if len(s.group) == 0 || g.choose("No", "Yes") == 1 {
				return false
			}
		}
	}
}

func (g *game) pickHeroField(title string, ids []int, names []string) int {
	s := g.sheet
	s.title = title
	for _, id := range ids {
		s.list = append(s.list, names[id])
	}
	defer func() { s.list = nil }()
	g.text = "Use arrows and Enter to choose."
	for i := 0; ; {
		s.selected = i
		switch k := g.key("pick"); k {
		case "up", "p":
			i = (i + len(ids) - 1) % len(ids)
		case "down", "n":
			i = (i + 1) % len(ids)
		case "enter", "s":
			return ids[i]
		case "e", "backspace":
			return -1
		default:
			if len(k) == 1 && k[0] >= '1' && k[0] <= '9' && int(k[0]-'1') < len(ids) {
				return ids[k[0]-'1']
			}
		}
	}
}

var genders = []string{"Male", "Female"}

func (g *game) createHero() *Actor {
	s := g.sheet
	previous := s.selected
	defer func() { s.selected = previous }()
	race := g.pickHeroField("Pick race", []int{1, 2, 3, 4, 5, 7}, raceNames[:])
	if race < 0 {
		return nil
	}
	gender := g.pickHeroField("Pick gender", []int{0, 1}, genders)
	if gender < 0 {
		return nil
	}
	class := g.pickHeroField("Pick class", classes[race], classNames[:])
	if class < 0 {
		return nil
	}
	choices := []int{0, 1, 2, 3, 4, 5, 6, 7, 8}
	if slices.Contains(components[class], 6) {
		choices = []int{1, 2, 3, 4, 5, 7, 8}
	}
	alignment := g.pickHeroField("Pick alignment", choices, alignments[:])
	if alignment < 0 {
		return nil
	}
	a := g.newHero(race, gender, class, alignment)
	s.hero = a
	for {
		g.rollHero(a)
		g.text = "Keep this character?\nChoose No to roll again."
		answer := g.choose("Yes", "No", "Exit")
		if answer == 2 {
			return nil
		}
		if answer == 0 {
			break
		}
	}
	g.text = "Character name:"
	for {
		a.Name = strings.TrimSpace(g.readInput(15))
		if a.Name != "" && !slices.ContainsFunc(s.group, func(p *Actor) bool { return p.Name == a.Name }) {
			break
		}
		g.text = "Enter a unique name:"
	}
	g.portraitMenu(&a.Look)
	g.iconMenu(&a.Look)
	return a
}

func (g *game) readInput(limit int) string {
	g.input = ""
	defer func() { g.input = "" }()
	for {
		key := g.key("input")
		if key == "enter" {
			return g.input
		}
		if key == "backspace" && len(g.input) > 0 {
			g.input = g.input[:len(g.input)-1]
		} else if len(key) == 1 && len(g.input) < limit {
			g.input += strings.ToUpper(key)
		}
	}
}

func (g *game) portraitMenu(l *model.Appearance) {
	for {
		g.text = fmt.Sprintf("Portrait   Head %d/14   Body %d/12", l.Head, l.Body)
		switch g.choose("Head", "Body", "Keep") {
		case 0:
			l.Head = l.Head%14 + 1
		case 1:
			l.Body = l.Body%12 + 1
		case 2:
			return
		}
	}
}

func (g *game) iconMenu(l *model.Appearance) {
	for {
		g.text = fmt.Sprintf("Combat icon   Head %d   Weapon %d", l.IconHead+1, l.Weapon+1)
		switch g.choose("Head", "Weapon", "Size", "Colors", "Keep") {
		case 0:
			l.IconHead = (l.IconHead + 1) % 14
		case 1:
			l.Weapon = (l.Weapon + 1) % 32
		case 2:
			l.Size = 3 - l.Size
		case 3:
			for i := 0; ; {
				g.text = "Color: " + []string{"Body", "Arms", "Legs", "Hair and face", "Shield", "Weapon"}[i]
				cmd := g.choose("Next", "Primary", "Secondary", "Keep")
				if cmd == 3 {
					break
				}
				if cmd == 0 {
					i = (i + 1) % 6
					continue
				}
				shift := 4 * (cmd - 1)
				color := (l.Colors[i]>>shift&15)%15 + 1
				l.Colors[i] = l.Colors[i]&^(15<<shift) | color<<shift
			}
		case 4:
			return
		}
	}
}

var statNames = []string{"STR", "INT", "WIS", "DEX", "CON", "CHA", "HP"}

func (g *game) editStats(a *Actor) {
	before := *a
	for i := 0; ; {
		lo, hi := a.bounds(i)
		g.text = fmt.Sprintf("Modify %s   %d to %d", statNames[i], lo, hi)
		delta := 0
		switch g.key("modify") {
		case "down", "2", "n":
			i = (i + 1) % 7
			continue
		case "up", "8", "p":
			i = (i + 6) % 7
			continue
		case "right", "6", "i":
			delta = 1
		case "left", "4", "d":
			delta = -1
		case "e":
			*a = before
			return
		case "k", "enter":
			return
		default:
			continue
		}
		switch {
		case i == 6:
			a.HP += delta
		case i == 0 && a.Stats[0] == 18 && a.Levels[2] > 0 && (delta > 0 || a.Stats[6] > 0):
			a.Stats[6] = min(limits[a.Race][2][a.Gender], a.Stats[6]+delta)
		default:
			a.Stats[i] = max(lo, min(hi, a.Stats[i]+delta))
		}
		lo, hi = a.bounds(6)
		a.HP = max(lo, min(hi, a.HP))
		a.MaxHP = a.HP
		a.refreshHero()
	}
}
