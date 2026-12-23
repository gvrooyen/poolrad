package engine

import (
	"fmt"
	"image/png"
	"os"
	"slices"
	"strings"
	"testing"

	"pool/internal/magic"
)

// Same keys as the interactive game. No teleportation or quest state edits.
const tour = "........."
const clerk = "!^^^.^^<^....."
const slums = "!^>^<^^^^^^<^^^>^^c....cct"
const docks = "!^^<^^^>^^^^<^>^^^^^^^^<^>^<^.>^^^^.."
const keep = "^^^<^^^^^!^^^^^^^^!^^^^^^^^!^^^^^^^^!^^^^^^^^!^^^^^^^^"
const prepare = "ennnnmm3n1eyrrc1cdee"

func TestJourney(t *testing.T) {
	keys := tour + clerk + slums
	dir := os.Getenv("PHLAN_FRAMES")
	frame, wins, interruptions := 0, 0, 0
	var heardSlums, heardKeep bool
	game := newGame(27, func(g *game) string {
		if g.mode == "end" {
			return ""
		}
		if strings.Contains(g.text, "SLUMS IMMEDIATELY") {
			heardSlums = true
		}
		if strings.Contains(g.text, "SOKAL KEEP ON THORN ISLAND") {
			heardKeep = true
		}
		if g.fight != nil && g.fight.Won {
			wins++
		}
		// Cast Sleep twice before switching to Quick, leaving two slots
		// for Magic Missile and Shield at camp.
		if g.Area == 20 && g.mode == "turn" && keys == "" {
			mage := g.Party[4]
			switch {
			case magic.CountSpell(&mage.Character, 21) < 2:
				keys = "MQ.ve" + docks + keep
			case g.fight.Actors[g.fight.Turn] == mage:
				keys = "ccnnt"
				if magic.CountSpell(&mage.Character, 21) == 2 {
					// The first target is adjacent. Don't put Tarry to sleep.
					keys = "ccnt"
				}
			default:
				keys = "."
			}
		}
		if g.Area == 20 && wins == 1 && slices.Contains(g.options, "Flee") {
			// Fleeing the orcs puts us two squares south of the exit road.
			keys = "f<^^>^" + keys
		}
		// Patrols arrive at a variable point along the keep corridor.
		if g.text == "The party is rudely interrupted!" && g.mode == "choice" {
			interruptions++
			keys = "."
		}
		if g.Area == 21 && strings.Contains(g.text, "PACK OF UNDEAD") && g.mode == "choice" {
			keys = "c"
		}
		if g.Area == 21 && g.mode == "auto" && !g.fight.quickMagic {
			return " " // Cancel Quick from the Slums to turn undead manually.
		}
		if g.Area == 21 && g.mode == "turn" && keys == "" {
			if g.fight.Actors[g.fight.Turn].Cleric > 0 {
				keys = "tMQ." + prepare
				if interruptions > 0 {
					// Tarry is still selected, but leaving camp cleared the queue.
					keys = "tMQ.e" + strings.TrimPrefix(prepare, "ennnn")
				}
			} else {
				keys = "."
			}
		}
		if dir != "" {
			out, e := os.Create(fmt.Sprintf("%s/%04d.png", dir, frame))
			if e != nil {
				t.Fatal(e)
			}
			if e = png.Encode(out, g.render()); e != nil {
				t.Fatal(e)
			}
			out.Close()
		}
		if testing.Verbose() {
			x, y, d := g.position()
			text := g.text
			if g.fight != nil {
				text = g.fight.Actors[g.fight.Turn].Name + ": " + g.fight.Log
			}
			fmt.Printf("%04d %d:%d %d,%d,%d %s %s\n", frame, g.disk(), g.Area, x, y, d, g.mode, strings.ReplaceAll(text, "\n", " "))
		}
		frame++
		if frame > 3000 {
			t.Fatal("journey stalled")
		}
		switch g.mode {
		case "auto", "delay", "step", "swing", "effect", "flight", "fall", "result":
			return ""
		}
		if keys == "" {
			mage := g.Party[4]
			if magic.CountSpell(&mage.Character, 15) != 1 || magic.CountSpell(&mage.Character, 19) != 0 || !mage.Active(19) {
				t.Fatal("camp preparation or Shield failed")
			}
			if !heardSlums || !heardKeep || wins != 2+interruptions || g.Area != 21 || g.Mem[0x4abb] != 1 || g.mode != "explore" {
				t.Fatalf("journey ended in area %d, mode %s, %d wins, counter %d: %s", g.Area, g.mode, wins, g.Mem[0x4abb], g.text)
			}
			g.ended = true
			return ""
		}
		k := keys[:1]
		keys = keys[1:]
		if v := map[string]string{".": "enter", "^": "up", "<": "left", ">": "right", "!": "down", "M": "alt-m", "Q": "alt-q"}[k]; v != "" {
			return v
		}
		return k
	})
	game.play()
	if keys != "" || wins != 2+interruptions {
		t.Fatal("premature end")
	}
}
