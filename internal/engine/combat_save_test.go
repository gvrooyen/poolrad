package engine

import (
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"

	"pool/internal/model"
)

func TestCombatSaves(t *testing.T) {
	// Exercise the real hotkeys without touching the player's saves.
	t.Chdir(t.TempDir())
	// Reach Carry's Sleep prompt in the Slums, after three player turns.
	opening := tour + clerk + strings.TrimSuffix(slums, "t")
	var aim, turn []byte
	var final World
	var seed model.Random
	// Each run uses the preceding run's captures or saves.
	play := func(start int64, keys string, actions ...string) {
		t.Helper()
		wins, frames := 0, 0
		g := newGame(start, func(g *game) string {
			frames++
			if frames > 2500 {
				t.Fatalf("stuck in %s: %s %v", g.mode, g.text, g.options)
			}
			switch g.mode {
			case "choice", "slots", "explore", "aim", "turn", "move":
			default:
				return ""
			}
			if keys != "" {
				k := keys[:1]
				keys = keys[1:]
				if s := map[string]string{".": "enter", "^": "up", "<": "left", ">": "right", "!": "down"}[k]; s != "" {
					return s
				}
				return k
			}
			if len(actions) > 0 {
				k := actions[0]
				actions = actions[1:]
				if k == "dismiss" {
					if g.notice != "incompatible combat save" {
						t.Fatalf("expected a load error, got %q", g.notice)
					}
					return " "
				}
				if k == "t" || k == "alt-q" {
					want := &aim
					if k == "alt-q" {
						want = &turn
					}
					if *want == nil {
						*want = g.render().Pix
					} else if !bytes.Equal(*want, g.render().Pix) {
						t.Fatalf("prompt differs before %s: %s %s", k, g.mode, g.text)
					}
				}
				return k
			}
			switch g.mode {
			case "choice":
				if g.fight != nil && g.fight.Won {
					wins++
				}
				return "enter"
			case "explore":
				g.ended = true
			}
			return ""
		})
		g.play()
		if wins != 1 || g.Mem[0x4abb] != 1 || g.fight != nil || len(actions) != 0 {
			t.Fatalf("wins %d, Slums count %d", wins, g.Mem[0x4abb])
		}
		if final.Party == nil {
			final, seed = g.World, *g.rng.(*model.Random)
		} else if seed != *g.rng.(*model.Random) || !reflect.DeepEqual(final, g.World) {
			t.Fatal("world or random state diverged after victory")
		}
	}
	play(27, opening, "t", "alt-q")
	// Save in Aim, change targets, restore, cast, then save the next turn.
	// Cancel once from inventory and load the slot from inside Move.
	play(27, opening, "f5", "n", "f9", "t", "f2", "j", "enter", "v", "f3", "x", "e", "m", "f3", "j", "alt-q")
	for _, path := range []string{"saves/phlan.gob", "saves/phlan-J.gob"} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	play(123, "l", "t", "alt-q")
	play(123, "sj", "alt-q")
	// A replay from incompatible rules must not replace a running fight.
	bad := newGame(1, nil)
	if err := bad.restore(quicksave); err != nil {
		t.Fatal(err)
	}
	bad.Combat.End++
	if err := bad.save(quicksave); err != nil {
		t.Fatal(err)
	}
	play(27, opening, "f9", "dismiss", "t", "alt-q")
}
