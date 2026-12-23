package engine

import (
	"encoding/gob"
	"fmt"
	"os"
	"path/filepath"

	"pool/internal/model"
)

func (g *game) save(file string) error {
	w := &g.World
	if g.fight != nil {
		if g.origin == nil {
			return fmt.Errorf("no encounter checkpoint")
		}
		w = g.origin
		w.Combat.End = *g.rng.(*model.Random)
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
	saved := mapCharacters(w, func(a *Actor) *model.Character { return &a.Character })
	err = gob.NewEncoder(f).Encode(saved)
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
	var saved model.World[model.Character]
	if err = gob.NewDecoder(f).Decode(&saved); err != nil {
		return err
	}
	w := mapCharacters(&saved, func(c *model.Character) *Actor { return &Actor{Character: *c} })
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
	if w.Combat != nil && !validReplay(w) {
		return fmt.Errorf("incompatible combat save")
	}
	if g.fight != nil {
		// Leave the old ECL and combat stacks before replacing their world.
		panic(loadWorld{w})
	}
	g.resume(*w)
	return nil
}

// Older saves store character fields directly, not inside an embedded
// Character. Convert both rosters at the file boundary to keep that layout.
// Other slices can be shared because encoding and decoding are synchronous.
func mapCharacters[A, B any](w *model.World[A], convert func(*A) *B) *model.World[B] {
	group := func(src []*A) []*B {
		dst := make([]*B, len(src))
		for i, a := range src {
			if a != nil {
				dst[i] = convert(a)
			}
		}
		return dst
	}
	out := &model.World[B]{
		Mem: w.Mem, Area: w.Area, Selected: w.Selected, Walls: w.Walls, Geo: w.Geo,
		Party: group(w.Party), Money: w.Money, Loot: w.Loot,
	}
	if r := w.Combat; r != nil {
		out.Combat = &model.CombatReplay[B]{
			Command: r.Command, Prompt: r.Prompt, Start: r.Start, End: r.End,
			Rest: r.Rest, Speed: r.Speed, Enemies: group(r.Enemies),
			Stock: r.Stock, Coins: r.Coins, Inputs: r.Inputs,
		}
	}
	return out
}
