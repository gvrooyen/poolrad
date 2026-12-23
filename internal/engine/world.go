package engine

import (
	"encoding/gob"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"pool/internal/audio"
	"pool/internal/model"
)

const (
	posX      = 0xc04b
	posY      = 0xc04c
	direction = 0xc04d
	block     = 0x6e12
	base      = 0x9900
)

type World struct {
	Mem            [65536]uint16
	Area, Selected int
	Walls          [3]int
	Geo            []byte
	Party          []*Actor
	Money          [7]int
	Loot           []model.Item
	Combat         *combatReplay
}

type diceSource interface{ Intn(int) int }

// Turbo Pascal Random(word), START.EXE 6bf4 and 6c43. This version
// takes the remainder of the high word, even for non-power-of-two dice.
type dosRandom uint32

func (s *dosRandom) Intn(n int) int {
	*s = *s*0x08088405 + 1
	if n == 0 {
		return 0
	}
	return int(*s>>16) % n
}

type game struct {
	World
	rng                      diceSource
	show                     func(*game) string
	text, mode, input        string
	options                  []string
	focus, picFrame          int
	printing, looking        bool
	squarePixels             bool
	stock                    []model.Item
	coins                    [7]int
	pic, head, sprite        int
	enemies                  []*Actor
	fight                    *Battle
	origin                   *World
	replaying, inSlots       bool
	notice                   string
	ending                   *endingScene
	sheet                    *characterSheet
	speed                    int
	restSteps                int
	changed, ended, overhead bool
}

func newGame(seed int64, show func(*game) string) *game {
	state := dosRandom(seed)
	g := &game{rng: &state, show: show, speed: 4}
	g.setParty(party())
	g.Mem[block] = 3
	g.clearArt()
	return g
}

func (g *game) setParty(group []*Actor) {
	g.Party, g.Selected, g.Money = group, 0, [7]int{}
	for _, p := range group {
		for i, amount := range p.Money {
			g.Money[i] += amount
		}
		p.Money = [7]int{}
	}
}

func (g *game) clearArt() { g.pic = 255; g.head = 255; g.sprite = 0; g.picFrame = 0 }
func (g *game) position() (int, int, int) {
	if g.outside() {
		return int(g.Mem[0x49c3]), int(g.Mem[0x49c4]), int(g.Mem[direction]) & 3
	}
	return int(g.Mem[posX]), int(g.Mem[posY]), int(g.Mem[direction]) & 3
}
func (g *game) disk() int { return int(g.Mem[block]) }
func (g *game) enter(id int) {
	data := library.Record("ecl", g.disk(), id)
	if len(data) < 22 {
		panic(fmt.Sprintf("missing ECL%d #%d", g.disk(), id))
	}
	g.Mem[0x49f2] = uint16(g.Area)
	g.Area = id
	g.changed = true
	clear(g.Mem[base:0xb700])
	for i, v := range data[2:] {
		g.Mem[base+i] = uint16(v)
	}
	clear(g.Mem[0x4a00:0x4a20])
	clear(g.Mem[0x6e79:0x6e83])
	g.Mem[0x6de1] = 255
	g.Mem[0x49e6] = 1
	g.Mem[0xc059], g.Mem[0xc05f] = 0x41, 9
	for _, a := range []int{0x6dd2, 0x6dd3, 0x49e5, 0x6dd5} {
		g.Mem[a] = 0
	}
	g.clearArt()
	g.overhead = false
}
func (g *game) arrival() {
	for g.changed && !g.ended {
		g.changed = false
		for _, v := range []int{4, 0, 1} {
			g.run(v)
			if g.changed || g.ended {
				break
			}
		}
	}
}

func (g *game) wall(x, y, d int) (int, int) {
	if len(g.Geo) < 1026 {
		return 0, 1
	}
	i := 2 + 16*(y&15) + (x & 15)
	w := int(g.Geo[i+256*(d/2)] >> ((1 - d%2) * 4) & 15)
	if w == 0 {
		return 0, 1
	}
	return w, int(g.Geo[i+768] >> (d * 2) & 3)
}
func ahead(x, y, d int) (int, int) { return x + [4]int{0, 1, 0, -1}[d], y + [4]int{-1, 0, 1, 0}[d] }
func (g *game) advance(force bool) {
	x, y, d := g.position()
	nx, ny := ahead(x, y, d)
	_, pass := g.wall(x, y, d)
	if !force {
		if pass == 0 {
			audio.Play(audio.Impact)
			g.text = "The way is blocked."
			return
		}
		if pass > 1 {
			g.text = "The door is locked."
			options := []string{"Bash", "Pick"}
			var caster *Actor
			for _, p := range g.Party {
				if p.countSpell(31) > 0 {
					caster = p
					options = append(options, "Knock")
					break
				}
			}
			choice := g.choose(append(options, "Leave")...)
			if choice == len(options) {
				return
			}
			if choice == 2 {
				caster.spendSpell(31) // Knock passes through without changing the lock.
			} else if !g.unlock(pass, choice == 1) {
				audio.Play(audio.Impact)
				g.text = "The lock holds."
				return
			} else {
				for _, side := range []int{d, d ^ 2} {
					i := 770 + (y&15)*16 + (x & 15)
					g.Geo[i] = g.Geo[i]&^(3<<(2*side)) | 1<<(2*side)
					x, y = nx, ny
				}
			}
			g.text = ""
		}
	}
	g.Mem[posX] = uint16(nx & 15)
	g.Mem[posY] = uint16(ny & 15)
	g.clearArt()
	if force { // ECL relocates the party as part of the current step.
		return
	}
	audio.Play(audio.Footstep)
	if g.Mem[0x6dca]&1 != 0 {
		g.advanceTime(10)
	} else {
		g.advanceTime(1)
	}
}
func (g *game) move() {
	x, y, d := g.position()
	nx, ny := ahead(x, y, d)
	g.Mem[0x6dd5] = 0
	if _, pass := g.wall(x, y, d); pass == 1 && (nx < 0 || ny < 0 || nx > 15 || ny > 15) {
		g.Mem[0x6dd5] = 1
	}
	g.run(0)
	if !g.changed && !g.ended {
		g.Mem[0x49f0], g.Mem[0x49f1] = g.Mem[posX], g.Mem[posY]
		if g.Mem[0x6dc9] < 255 {
			g.advance(false)
		}
		g.Mem[0x6dc9] = 0
		g.run(1)
	}
	g.arrival()
}
func (g *game) choose(options ...string) int {
	g.options = options
	defer func() { g.options = nil; g.focus = 0 }()
	for {
		key := g.key("choice")
		if g.sheet != nil && g.sheet.inventory && len(options) > 1 {
			switch key {
			case "down":
				key = "n"
			case "up":
				key = "p"
			case "r":
				return 0
			}
		}
		switch key {
		case "enter", " ":
			return g.focus
		case "left", "up":
			g.focus = (g.focus + len(options) - 1) % len(options)
			continue
		case "right", "down":
			g.focus = (g.focus + 1) % len(options)
			continue
		case "backspace":
			key = "exit"
		}
		for i, o := range options {
			if fmt.Sprint(i+1) == key || key == "exit" && o == "Exit" || len(key) == 1 && strings.HasPrefix(strings.ToLower(o), key) {
				return i
			}
		}
	}
}
func (g *game) pause() { g.choose("Continue"); g.text = "" }
func (g *game) say(s string) {
	g.printing = true
	g.text += s
	if len(g.text) > 235 {
		g.pause()
	}
}

func (g *game) save(file string) error {
	w := &g.World
	if g.fight != nil {
		if g.origin == nil {
			return fmt.Errorf("no encounter checkpoint")
		}
		w = g.origin
		w.Combat.End = *g.rng.(*dosRandom)
	}
	dir := filepath.Dir(file)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	// Write beside the destination so a failed encode cannot spoil a save.
	f, err := os.CreateTemp(dir, ".phlan-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(w)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), file)
}
func (g *game) restore(file string) error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()
	var w World
	if err = gob.NewDecoder(f).Decode(&w); err != nil {
		return err
	}
	outside := w.Area >= 25 && w.Area <= 27 && w.Mem[0x49e6] == 0
	if w.Selected < 0 || w.Selected >= len(w.Party) || !outside && len(w.Geo) != 1026 || w.Mem[base] != 1 {
		return fmt.Errorf("invalid save")
	}
	for i, a := range w.Party {
		if a == nil {
			return fmt.Errorf("invalid party")
		}
		if a.Levels == [8]int{} && a.Class < 8 {
			a.Levels[a.Class] = a.Level
			if i < len(g.Party) && g.Party[i].Name == a.Name {
				a.Look = g.Party[i].Look
			}
		}
	}
	if w.Combat != nil && !validReplay(&w) {
		return fmt.Errorf("incompatible combat save")
	}
	if g.fight != nil {
		// Leave the old ECL and combat stacks before replacing their world.
		panic(loadWorld{&w})
	}
	g.resume(w)
	return nil
}
func (g *game) resume(w World) {
	g.World = w
	g.fight, g.origin, g.sheet = nil, nil, nil
	g.ended, g.looking, g.printing = false, false, false
	g.options, g.focus = nil, 0
	g.changed = false
	g.restSteps = 0
	g.text = ""
	g.clearArt()
	g.enemies = nil
	g.stock = nil
	g.coins = [7]int{}
	g.overhead = false
}
func (g *game) play() {
	for {
		switch g.choose("Begin", "Load", "Create Party", "Slots", "Import") {
		case 0:
			if len(g.Party) != 6 {
				g.text = "Slot B missing. Choose Create Party."
				g.pause()
				continue
			}
		case 1:
			if err := g.restore(quicksave); err != nil {
				g.text = err.Error()
				g.pause()
				continue
			}
		case 2:
			if !g.createParty() {
				continue
			}
		case 3:
			if !g.slotMenu("Load") {
				continue
			}
		case 4:
			if !g.slotMenu("Import") {
				continue
			}
		}
		if g.Mem[base] != 0 {
			break
		}
		g.enter(0)
		g.arrival()
		break
	}
	for !g.ended {
		g.explore()
	}
	g.key("end")
}

func (g *game) explore() {
	defer func() {
		if v := recover(); v != nil {
			loaded, ok := v.(loadWorld)
			if !ok {
				panic(v)
			}
			g.resume(*loaded.world)
		}
	}()
	if g.Combat != nil {
		g.replayCombat()
		return
	}
	k := g.key("explore")
	g.checkpoint(k)
	g.action(k)
}

func (g *game) action(k string) {
	g.text = ""
	if g.outside() {
		if d, ok := map[string]uint16{"up": 0, "right": 1, "down": 2, "left": 3}[k]; ok {
			g.Mem[direction] = d
			g.run(0)
			if !g.changed && !g.ended {
				x, y := g.Mem[0x49c3], g.Mem[0x49c4]
				if g.Mem[0x6dc9] < 255 {
					g.travel()
				}
				g.Mem[0x6dc9] = 0
				if x != g.Mem[0x49c3] || y != g.Mem[0x49c4] {
					g.advanceTime(720)
				}
				g.run(1)
			}
			g.arrival()
			return
		}
	}
	switch k {
	case "left", "right", "down":
		if k != "down" {
			audio.Play(audio.Footstep)
		}
		g.Mem[direction] = (g.Mem[direction] + map[string]uint16{"left": 3, "right": 1, "down": 2}[k]) & 3
		g.clearArt()
	case "up":
		g.move()
	case "a":
		if g.Mem[0x49fb] == 0 {
			g.overhead = !g.overhead
		} else {
			g.text = "Not here."
		}
	case "s":
		g.Mem[0x6dca] ^= 1
	case "c":
		g.campCast()
	case "l":
		g.advanceTime(10)
		s := g.Mem[0x6dca]
		g.looking = s&1 == 0
		g.Mem[0x6dca] = 1
		g.run(1)
		g.Mem[0x6dca] = s
		g.looking = false
		g.arrival()
	case "v":
		g.inspect()
	case "e":
		g.camp()
		g.arrival()
	case "f2":
		g.slotMenu("Save")
	case "f3":
		g.slotMenu("Load")
	case "f4":
		g.slotMenu("Export")
	case "f5":
		g.text = "Game saved."
		if e := g.save(quicksave); e != nil {
			g.text = e.Error()
		}
	case "f9":
		if e := g.restore(quicksave); e != nil {
			g.text = e.Error()
		} else {
			g.text = "Game restored."
		}
	}
}

func (g *game) inspect() {
	for {
		p := g.Party[g.Selected]
		g.text = ""
		g.sheet = &characterSheet{hero: p, viewing: true}
		choice := g.choose("Items", "Next", "Stats", "Loot", "Journal", "Exit")
		g.sheet = nil
		switch choice {
		case 5:
			return
		case 1:
			g.Selected = (g.Selected + 1) % len(g.Party)
		case 0:
			g.browse("Items")
		case 2:
			if p.Look.Size != 0 {
				g.sheet = &characterSheet{hero: p}
				g.text = "Memorized: " + p.spellSummary()
				g.pause()
				g.sheet = nil
				continue
			}
			g.text = fmt.Sprintf("%s    Level %d    THAC0 %d    Movement %d\nSTR %d/%02d   INT %d   WIS %d   DEX %d   CON %d   CHA %d\nMemorized: %s", p.Name, p.Level, p.THAC0, p.Move, p.Stats[0], p.Stats[6]%100, p.Stats[1], p.Stats[2], p.Stats[3], p.Stats[4], p.Stats[5], p.spellSummary())
			g.pause()
		case 3:
			g.browse("Take")
		case 4:
			g.text = fmt.Sprintf("Slums victories: %d / 25\nSokal Keep: %s", min(25, g.Mem[0x4abb]), map[bool]string{true: "cleared", false: "uncleared"}[g.Mem[0x4aa7] >= 254])
			g.pause()
		}
	}
}
func (g *game) camp() {
	g.run(2)
	if g.changed || g.ended {
		return
	}
	g.clearPending()
	interrupted := g.campMenu()
	g.clearPending()
	g.text = ""
	if interrupted {
		g.run(3)
	}
}
