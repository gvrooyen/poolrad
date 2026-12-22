package engine

import (
	"image/color"
	"testing"

	"pool/internal/graphics"
)

func TestCombatPaletteAndCommands(t *testing.T) {
	g := newGame(42, nil)
	g.Mem[base] = 1
	g.Mem[posX], g.Mem[posY] = 8, 8
	g.enemies = []*Actor{monster(1, 2)}
	g.fight = g.battle()
	g.mode = "turn"
	img := g.render()
	// An empty floor tile, the first letter of Aim, and its suffix.
	for _, p := range []struct {
		x, y int
		want color.Color
	}{{40, 40, graphics.Palette[8]}, {168, 461, white}, {168 + 16, 461, green}} {
		if got := img.At(p.x, p.y); got != p.want {
			t.Errorf("pixel %d,%d: got %v want %v", p.x, p.y, got, p.want)
		}
	}
	g.fight = nil
	g.mode = "explore"
	if g.render().At(40, 24) != night {
		t.Fatal("combat palette leaked into exploration")
	}
}
