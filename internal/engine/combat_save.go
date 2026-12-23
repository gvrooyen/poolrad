package engine

import (
	"slices"

	"pool/internal/audio"
	"pool/internal/model"
)

// A fight can interrupt an ECL subroutine, a duel, or a night's rest. Save
// the world before that exploration command and the inputs since then. This
// reconstructs the callers as well as the battle, including pointer identity
// and local cursors in Move, Aim, spell selection and inventory.
type combatReplay struct {
	Command, Prompt string
	Start, End      dosRandom
	Rest, Speed     int
	Enemies         []*Actor
	Stock           []model.Item
	Coins           [7]int
	Inputs          []combatInput
}

type combatInput struct{ Mode, Key string }
type loadWorld struct{ world *World }

func copyActors(group []*Actor) []*Actor {
	actors := make([]*Actor, len(group))
	for i, a := range group {
		p := *a
		p.Items = slices.Clone(a.Items)
		actors[i] = &p
	}
	return actors
}

func encounterCommand(k string) bool {
	switch k {
	case "up", "left", "right", "down", "l", "e":
		return true
	}
	return false
}

func (g *game) checkpoint(k string) {
	seed, ok := g.rng.(*dosRandom)
	if !ok || !encounterCommand(k) {
		g.origin = nil
		return
	}
	if g.origin == nil {
		g.origin = new(World)
	}
	w := g.origin
	*w = g.World
	w.Geo, w.Loot, w.Party = slices.Clone(g.Geo), slices.Clone(g.Loot), copyActors(g.Party)
	w.Combat = &combatReplay{Command: k, Start: *seed, Rest: g.restSteps, Speed: g.speed,
		Enemies: copyActors(g.enemies), Stock: slices.Clone(g.stock), Coins: g.coins}
}

// Validate against the current rules and assets before abandoning a live
// game. Never send replayed input to file menus or the interactive display.
func validReplay(w *World) (ok bool) {
	if !encounterCommand(w.Combat.Command) {
		return false
	}
	type reachedPrompt struct{}
	defer func() { _, ok = recover().(reachedPrompt) }()
	trial := &game{World: *w, show: func(*game) string { panic(reachedPrompt{}) }}
	trial.Party, trial.Geo, trial.Loot = copyActors(w.Party), slices.Clone(w.Geo), slices.Clone(w.Loot)
	trial.replayCombat()
	return false
}

func (g *game) replayCombat() {
	r := g.Combat
	g.Combat = nil
	seed := r.Start
	g.rng, g.speed, g.restSteps = &seed, r.Speed, r.Rest
	g.enemies, g.stock, g.coins = copyActors(r.Enemies), slices.Clone(r.Stock), r.Coins
	g.checkpoint(r.Command)
	g.replaying = true
	show, muted := g.show, audio.Muted()
	audio.SetMuted(true)
	// Restore control before the first live prompt, or on an invalid replay.
	resume := func() {
		g.show, g.replaying = show, false
		audio.SetMuted(muted)
	}
	defer func() {
		if g.replaying {
			resume()
		}
	}()
	inputs := r.Inputs
	g.show = func(g *game) string {
		if len(inputs) > 0 {
			in := inputs[0]
			inputs = inputs[1:]
			if in.Mode != g.mode {
				panic("combat replay diverged")
			}
			return in.Key
		}
		if !g.combatPrompt() || g.mode != r.Prompt || seed != r.End {
			panic("combat prompt changed")
		}
		resume()
		return show(g)
	}
	g.action(r.Command)
}

func (g *game) combatPrompt() bool {
	if g.fight == nil || g.fight.Done || g.inSlots {
		return false
	}
	switch g.mode {
	case "turn", "move", "aim", "choice":
		return true
	}
	return false
}

func (g *game) key(mode string) string {
	for {
		g.mode = mode
		k := g.show(g)
		g.notice = ""
		if g.inSlots || mode == "explore" || g.origin == nil {
			return k
		}
		r := g.origin.Combat
		if !g.replaying && g.combatPrompt() {
			r.Prompt = mode
			switch k {
			case "f2":
				g.slotMenu("Save")
				continue
			case "f3":
				g.slotMenu("Load")
				continue
			case "f5", "f9":
				g.quickCombat(k)
				continue
			}
		}
		r.Inputs = append(r.Inputs, combatInput{mode, k})
		return k
	}
}

func (g *game) quickCombat(key string) {
	var err error
	if key == "f5" {
		err = g.save(quicksave)
		g.notice = "Game saved."
	} else {
		err = g.restore(quicksave)
	}
	if err != nil {
		g.notice = err.Error()
	}
}
