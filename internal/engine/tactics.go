package engine

import (
	"fmt"
	"image"

	"pool/internal/audio"
	"pool/internal/magic"
)

var directions = map[string]image.Point{
	"left": {-1, 0}, "right": {1, 0}, "up": {0, -1}, "down": {0, 1},
	"1": {-1, 1}, "2": {0, 1}, "3": {1, 1}, "4": {-1, 0}, "6": {1, 0}, "7": {-1, -1}, "8": {0, -1}, "9": {1, -1},
}

// Movement is in half squares. Leaving a melee provokes before moving;
// approaching a guard provokes after arrival (FUN_3aae_0712).
func (b *Battle) step(a *Actor, p image.Point) bool {
	cost := 2
	if a.X != p.X && a.Y != p.Y {
		cost = 3
	}
	if cost > b.Moves {
		b.Moves = 0
		return false
	}
	destination := a.footprint().Add(p.Sub(image.Pt(a.X, a.Y)))
	adjacent := destination.Inset(-1)
	for _, t := range b.opponents(a, 1, false) {
		if !magic.Helpless(&t.Character) && !a.hiddenFrom(t) && !adjacent.Overlaps(t.footprint()) {
			if t.initiative == 0 && t.engaged > 0 && (toward(t, a)-t.facing+2)&7 > 4 {
				continue
			}
			t.initiative = 0
			left := b.attacks(t)
			// After spending its attacks, a creature gets one extra swing
			// against a withdrawing opponent, not another full attack sequence.
			if t.attacked {
				left = [2]int{1, 0}
			}
			b.attackMelee(t, a, &left, true)
			if a.HP == 0 {
				return false
			}
		}
	}
	b.Moves -= cost
	a.engaged = 0
	a.X, a.Y = p.X, p.Y
	b.Log = fmt.Sprintf("%s moves. Move left = %d", a.Name, b.Moves/2)
	if b.show != nil {
		audio.Play(audio.Footstep)
		b.show("step")
	}
	for _, t := range b.opponents(a, 1, false) {
		if t.Guarding && !magic.Helpless(&t.Character) {
			t.Guarding = false
			// A guard carried across the round boundary spends its pending turn.
			t.initiative = 0
			b.strike(t, a)
			if a.HP == 0 {
				return false
			}
		}
	}
	b.breathe(a)
	return !magic.Helpless(&a.Character)
}

func (b *Battle) dying() *Actor {
	for _, a := range b.Actors {
		if !a.Enemy && a.bleeding > 0 {
			return a
		}
	}
	return nil
}

func (b *Battle) movement(a *Actor) int {
	coins := 0
	if len(b.Actors) > 0 && a == b.Actors[0] {
		coins = b.purseWeight
	}
	for _, n := range a.Money {
		coins += n
	}
	m := a.loadedMove(coins)
	if !a.Enemy {
		m += b.bonus
	}
	if m < 1 || m > 96 {
		m = 1
	}
	return magic.Speed(&a.Character, 2*m)
}

func (b *Battle) opposition(a *Actor) (int, bool) {
	fast, seen := 0, false
	for _, t := range b.Actors {
		if t.Enemy != a.Enemy && t.HP > 0 && !t.ran {
			fast = max(fast, b.movement(t)/2)
			seen = seen || b.field.Visible(a.footprint(), t.footprint())
		}
	}
	return fast, seen
}

func (b *Battle) escape(a *Actor) {
	fast, seen := b.opposition(a)
	speed := b.movement(a) / 2
	if !seen || speed > fast || speed == fast && b.roll(1, 2) == 1 {
		a.ran = true
		if !a.Enemy {
			b.Fled = true
		}
		b.Log = a.Name + " got away"
	} else {
		b.Log = "Escape is blocked"
	}
}

func (a *Actor) moraleScore(m int) int {
	if a.Active(10) {
		return 100
	}
	if a.Active(1) {
		m += 5
	}
	if a.Active(2) {
		m = max(0, m-5)
	}
	return m
}

// FUN_3334_10d7. Surrender ends the turn, but a fleeing combatant
// still tries items and magic before making its first escape step.
func (b *Battle) checkMorale(a *Actor) (flee bool) {
	if a.turned {
		b.Log = a.Name + " is forced to flee"
		return true
	}
	if a.Morale < 128 {
		return false
	}
	m := (a.Morale & 127) * 2
	if m > 102 {
		m = 0
	}
	if m = a.moraleScore(m); m != 0 && m >= 100-100*a.HP/max(1, a.MaxHP) {
		return false
	}
	if m = a.moraleScore(b.strength); a.Enemy && m != 0 && m >= 100-b.morale {
		return false
	}
	if fast, _ := b.opposition(a); fast <= b.movement(a)/2 {
		b.Log = a.Name + " flees in panic"
		return true
	}
	if a.Stats[1] > 5 {
		a.HP = 0
		b.Log = a.Name + " surrenders"
		if b.show != nil {
			b.show("result")
		}
	}
	return false
}

// DS:0447. 1 turns automatically, 0 destroys, -1 destroys at least six.
var turning = [10][10]int{
	{10, 7, 4, 1, 1, 0, 0, -1, -1, -1}, {13, 10, 7, 1, 1, 0, 0, 0, -1, -1},
	{16, 13, 10, 4, 1, 1, 0, 0, 0, -1}, {19, 16, 13, 7, 4, 1, 1, 0, 0, -1},
	{20, 19, 16, 10, 7, 4, 1, 1, 0, 0}, {99, 20, 19, 13, 10, 7, 4, 1, 1, 0},
	{99, 99, 20, 16, 13, 10, 7, 4, 1, 0}, {99, 99, 99, 20, 16, 13, 10, 7, 4, 1},
	{99, 99, 99, 99, 20, 16, 13, 10, 7, 1}, {99, 99, 99, 99, 99, 20, 16, 13, 10, 4},
}

func (b *Battle) turnUndead(a *Actor) {
	a.usedTurn = true
	level := min(9, a.Cleric)
	if a.Cleric >= 14 {
		level = 10
	}
	count, roll := b.roll(1, 12), b.roll(1, 20)
	b.Log = "Nothing happens"
	for i := 0; i < count; i++ {
		var best *Actor
		for _, t := range b.Actors {
			if t.Enemy == a.Enemy || t.ran || t.HP <= 0 || t.Undead < 1 || t.Undead > 10 || t.turned || !b.field.Visible(a.footprint(), t.footprint()) {
				continue
			}
			if best == nil || t.Undead < best.Undead || t.Undead == best.Undead && missileDistance(a, t) < missileDistance(a, best) {
				best = t
			}
		}
		if best == nil {
			break
		}
		v := turning[best.Undead-1][level-1]
		if roll < absInt(v) {
			break
		}
		if v > 0 {
			best.turned = true
			b.Log = best.Name + " is turned"
			b.effect(best, 9)
		} else {
			best.HP = 0
			b.Log = best.Name + " is destroyed"
			b.effect(best, 11)
			if v < 0 && i+1 == count && count < 6 {
				count++
			}
		}
	}
}
