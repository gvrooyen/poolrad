package main

import (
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
	// The fixed route needs a patrol schedule that doesn't displace the party.
	g := newGame(95, nil)
	// A late-game fixture: six fighters with the slot B leader's equipment,
	// advanced to the level cap. No map, combat or quest state is seeded.
	fighter := *g.Party[0]
	for _, p := range g.Party {
		name := p.Name
		*p = fighter
		p.Name, p.Items = name, slices.Clone(fighter.Items)
		for p.Level < 8 {
			g.promote(p, classBits[2])
		}
	}
	g.text = ""
	route := "W" + "WSSSWNNNNNWWWWWSWWNWWWWWSSWW" + // Slums
		"WWWWWSWWWWWNWWWWWW" + "WNWNWWNNN" + // Kuto's Well and Podal Plaza
		"NWWWWNNNNNENNNNEEN" + "NNNWWWWWWWWNNNNNNNNNNNNN" + // gate and old city
		"NNNNNNNE" + "EEEEEEESSSSSSEESE" + "NNNWSSWS" + // castle and tower
		"EEEESE" // return to the clerk
	wins, frames := 0, 0
	free := false
	walk(t, g, route, func(g *game) string {
		if g.mode == "ending" {
			frames++
			return ""
		}
		if g.fight != nil && g.fight.Won && g.Area == 7 {
			wins++
		}
		if strings.Contains(g.text, "PHLAN IS FREE!") {
			free = true
		}
		if strings.Contains(g.text, "DOWN THESE STAIRS") && g.Mem[posX] == 5 {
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
	if wins != 2 || frames != 156 || !free || g.Area != 8 || g.Mem[0x4aba] != 255 || g.Money[5] != 263 || g.Money[6] != 105 {
		t.Fatalf("wins %d frames %d free %v area %d commission %d purse %v", wins, frames, free, g.Area, g.Mem[0x4aba], g.Money)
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
