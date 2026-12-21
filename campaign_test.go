package main

import (
	"hash/crc32"
	"slices"
	"strings"
	"testing"
)

// Supply compass directions through the normal keyboard loop. A repeated
// direction can be a second bash attempt, or a move after a script interruption.
func walk(t *testing.T, g *game, route string, respond func(*game) string) {
	steps := 0
	g.show = func(g *game) string {
		steps++
		if steps > 20000 {
			t.Fatalf("stalled in %d: %s %v", g.Area, g.mode, g.options)
		}
		switch g.mode {
		case "explore":
			if route == "" {
				g.ended = true
				return ""
			}
			x, y, d := g.position()
			t.Logf("area %d (%d,%d) %s", g.Area, x, y, route[:1])
			turn := (strings.IndexByte("NESW", route[0]) - d) & 3
			if turn == 0 {
				route = route[1:]
			}
			return [4]string{"up", "right", "down", "left"}[turn]
		case "turn":
			return "alt-q"
		case "end":
			return ""
		}
		return respond(g)
	}
	g.play()
	if route != "" {
		t.Fatalf("game ended before %s", route)
	}
}

func TestTowerCampaign(t *testing.T) {
	t.Run("DOSDefeat", func(t *testing.T) { towerCampaign(t, false) })
	t.Run("Liberation", func(t *testing.T) { towerCampaign(t, true) })
}

func towerCampaign(t *testing.T, upgraded bool) {
	// The fixed route needs a patrol schedule that doesn't displace the party.
	g := newGame(95, nil)
	// A late-game fixture: six fighters with the slot B leader's equipment,
	// advanced to the level cap. No map, combat or quest state is seeded.
	fighter := *g.Party[0]
	if upgraded {
		// The winning fixture carries a cloak, plate, shield and long sword
		// from the treasure archives. Ready them only at the tower stairs.
		for _, item := range []Item{items(record("item", 2, 3))[1], items(record("item", 4, 29))[7],
			items(record("item", 3, 27))[2], items(record("item", 5, 35))[0]} {
			item[0x34] = 0
			fighter.Items = append(fighter.Items, item)
		}
	}
	for _, p := range g.Party {
		name := p.Name
		*p = fighter
		p.Name, p.Items = name, slices.Clone(fighter.Items)
		for p.Level < 8 {
			g.promote(p, classBits[2])
		}
	}
	g.text = ""
	dice := &recordedDice{state: *g.rng.(*dosRandom)}
	g.rng = dice
	route := "W" + "WSSSWNNNNNWWWWWSWWNWWWWWSSWW" + // Slums
		"WWWWWSWWWWWNWWWWWW" + "WNWNWWNNN" + // Kuto's Well and Podal Plaza
		"NWWWWNNNNNENNNNEEN" + "NNNWWWWWWWWNNNNNNNNNNNNN" + // gate and old city
		"NNNNNNNE" + "EEEEEEESSSSSSEESE" + "NNNWSSWS" // castle and tower
	if upgraded {
		route += "EEEESE" // return to the clerk
	}
	wins, frames := 0, 0
	towerEnd := 0
	free, defeated := false, false
	walk(t, g, route, func(g *game) string {
		if g.Area == 7 && g.fight != nil && g.fight.Done && !g.fight.Won {
			defeated = true
		}
		if g.mode == "ending" {
			frames++
			return ""
		}
		if g.fight != nil && g.fight.Won && g.Area == 7 {
			wins++
			towerEnd = len(dice.tape)
			if wins > 2 || !strings.Contains(g.fight.Log, []string{"receives 10068\n", "receives 1835\n"}[wins-1]) {
				t.Fatalf("tower victory %d: %s", wins, g.fight.Log)
			}
		}
		if strings.Contains(g.text, "PHLAN IS FREE!") {
			free = true
		}
		if strings.Contains(g.text, "DOWN THESE STAIRS") && g.Mem[posX] == 5 {
			if upgraded {
				for _, p := range g.Party {
					for _, i := range []int{10, 11, 12, 13, 8} { // equipment and Potion of Speed
						if err := p.Ready(i); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
			return "n"
		}
		if len(g.options) > 2 && g.options[2] == "ATTACK" {
			return "a"
		}
		if g.Area != 7 && g.Area != 9 && slices.Contains(g.options, "Flee") {
			return "f"
		}
		return "enter"
	})
	// The DOS save starts at the west gate, one d6 after the opening tour.
	if !upgraded {
		trace := dice.tape[4:]
		if !defeated || !g.Party[5].Dead || len(trace) != 9619*4 || crc32.ChecksumIEEE(trace) != 0xe5e4a22f {
			t.Fatalf("tower defeat %v, Carry dead %v, %d rolls, CRC %08x", defeated, g.Party[5].Dead, len(trace)/4, crc32.ChecksumIEEE(trace))
		}
		return
	}
	if wins != 2 || frames != 156 || !free || g.Area != 8 || g.Mem[0x4aba] != 255 || g.Money[5] != 263 || g.Money[6] != 105 {
		t.Fatalf("wins %d frames %d free %v area %d commission %d purse %v", wins, frames, free, g.Area, g.Mem[0x4aba], g.Money)
	}
	// DOS: 6,064 calls to the stairs, then 6,440 from the upgraded save.
	trace := dice.tape[4:towerEnd]
	if len(trace) != 12504*4 || crc32.ChecksumIEEE(trace) != 0x5aae2a6e {
		t.Errorf("tower victory: %d rolls, CRC %08x", len(trace)/4, crc32.ChecksumIEEE(trace))
	}
	for i, hp := range []int{0, 0, 26, 48, 0, 0} {
		if p := g.Party[i]; p.HP != hp {
			t.Errorf("%s: %d HP, DOS has %d", p.Name, p.HP, hp)
		}
	}
}

func TestSokalCommission(t *testing.T) {
	g := newGame(42, nil)
	route := "EENEEEEEEEENENEEEE" + "NNNEENNNNNNWWSSSESWS" + "NENWNNNEESSSSSSWWSSSSS" + "WWWWSWSWWWWWWSSE"
	walk(t, g, route, func(g *game) string {
		if g.mode == "choice" {
			t.Log(g.text, g.options)
		}
		if slices.Contains(g.options, "Parlay") {
			return "p"
		}
		if g.mode == "input" {
			word := "lux"
			if g.Mem[0x4aa7] == 254 {
				word = "samosud"
			}
			if len(g.input) < len(word) {
				return string(word[len(g.input)])
			}
		}
		return "enter"
	})
	if g.Mem[0x4aa7] != 255 || g.Mem[0x4ac1] != 1 || g.Money[4] != 1646 || g.Money[6] != 8 {
		t.Fatalf("commission %d progress %d", g.Mem[0x4aa7], g.Mem[0x4ac1])
	}
}
