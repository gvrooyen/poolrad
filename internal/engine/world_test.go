package engine

import (
	"encoding/gob"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"pool/internal/magic"
	"pool/internal/model"
)

func TestAreaEntry(t *testing.T) {
	count := 0
	for disk := 1; disk <= 8; disk++ {
		for id := 0; id < 256; id++ {
			if library.Record("ecl", disk, id) == nil {
				continue
			}
			count++
			t.Run(fmt.Sprintf("%d-%d", disk, id), func(t *testing.T) {
				prompts := 0
				g := newGame(42, func(g *game) string {
					prompts++
					if prompts > 300 {
						t.Fatal("stalled in", g.mode, g.options)
					}
					if g.mode == "turn" {
						return "q"
					}
					return "enter"
				})
				g.Mem[block] = uint16(disk)
				g.enter(id)
				g.changed = false
				g.run(4)
				if g.Mem[base] != 1 {
					t.Fatal("missing move vector")
				}
				if g.outside() {
					if g.landscape().Bounds().Dx() != 120 {
						t.Fatal("missing wilderness view")
					}
				}
			})
		}
	}
	if count != 29 {
		t.Errorf("found %d scripts", count)
	}
}

func TestSaveRestore(t *testing.T) {
	g := newGame(42, func(*game) string { return "enter" })
	g.enter(0)
	g.arrival()
	g.move()
	if g.Area != 20 {
		t.Fatal("expected Slums")
	}
	file := filepath.Join(t.TempDir(), "test.gob")
	g.Mem[0x4abb] = 17
	g.Party[0].HP = 12
	g.Party[4].Effects[19] = model.Enchantment{Minutes: 13, Power: 4}
	g.Party[4].Spells[0] = 128 | 15
	g.Geo[770] = 43
	if err := g.save(file); err != nil {
		t.Fatal(err)
	}
	// A round trip through the current engine alone would miss a change to
	// the flat actor layout that older builds expect in their party records.
	var legacy struct {
		Party []struct {
			Name  string
			HP    int
			Items [][63]byte
		}
	}
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := gob.NewDecoder(f).Decode(&legacy); err != nil {
		t.Fatal(err)
	}
	if len(legacy.Party) != len(g.Party) || legacy.Party[0].Name != g.Party[0].Name || legacy.Party[0].HP != 12 || len(legacy.Party[0].Items) != len(g.Party[0].Items) {
		t.Fatal("save no longer exposes the original party fields")
	}

	restored := newGame(99, func(*game) string { return "enter" })
	if e := restored.restore(file); e != nil {
		t.Fatal(e)
	}
	if restored.Party[2].Cleric != 5 {
		t.Fatal("cleric lost turning ability after reload")
	}
	if mage := restored.Party[4]; mage.Effects[19].Minutes != 13 || mage.Spells != g.Party[4].Spells || magic.CountSpell(&mage.Character, 15) != 0 {
		t.Fatal("reload changed Shield duration or pending memorization")
	}
	if restored.Geo[770] != 43 || restored.Party[0].HP != 12 || restored.Area != 20 || restored.Mem != g.Mem || restored.Party[0].Items[3].Name() != "Shield +1" {
		t.Fatal("incomplete save")
	}
	restored.Mem[direction] = 1
	restored.move()
	if restored.Area != 0 || restored.Mem[0x4abb] != 17 {
		t.Fatal("return to New Phlan lost progress")
	}
}

func TestOriginalFont(t *testing.T) {
	glyphs := library.Record("8x8d", 1, 201)
	if len(glyphs) != 177*8 || glyphs[8] != 15 {
		t.Fatal("expected original Gold Box font")
	}
	img := newGame(1, nil).render()
	c := canvas{img}
	c.box(0, 0, 16, 8, night)
	c.label(0, -2, gold, "aA")
	for x := range 16 {
		if (c.RGBAAt(x, 0) == gold) != (x%8 >= 4) {
			t.Fatal("incorrect glyph or bit order")
		}
	}
}
