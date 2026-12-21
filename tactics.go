package main

import (
	"fmt"
	"image"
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
	for _, t := range b.Actors {
		if t.Enemy != a.Enemy && !t.ran && t.HP > 0 && t.Sleeping == 0 && missileDistance(t, a) == 1 && max(absInt(t.X-p.X), absInt(t.Y-p.Y)) > 1 {
			b.strike(t, a)
			if a.HP == 0 {
				return false
			}
		}
	}
	b.Moves -= cost
	a.X, a.Y = p.X, p.Y
	b.Log = fmt.Sprintf("%s moves. Move left = %d", a.Name, b.Moves/2)
	if b.show != nil {
		b.show("step")
	}
	for _, t := range b.Actors {
		if t.Enemy != a.Enemy && t.Guarding && !t.ran && t.HP > 0 && t.Sleeping == 0 && missileDistance(t, a) == 1 {
			t.Guarding = false
			b.strike(t, a)
			if a.HP == 0 {
				return false
			}
		}
	}
	return true
}

func (b *Battle) dying() *Actor {
	for _, a := range b.Actors {
		if !a.Enemy && a.bleeding > 0 {
			return a
		}
	}
	return nil
}

func (b *Battle) sleepTarget(a, t *Actor) bool {
	return a.Enemy != t.Enemy && !t.ran && t.HP > 0 && !t.ImmuneSleep && t.Sleeping == 0 && t.Level <= 5 && missileDistance(a, t) <= 3+a.Level && b.field.visible(a, t)
}

func (b *Battle) fireNearest(a *Actor) bool {
	var best *Actor
	for _, t := range b.Actors {
		if !t.ran && b.canShoot(a, t) && (best == nil || missileDistance(a, t) < missileDistance(a, best)) {
			best = t
		}
	}
	return best != nil && b.shoot(a, best)
}

func (b *Battle) opposition(a *Actor) (int, bool) {
	fast, seen := 0, false
	for _, t := range b.Actors {
		if t.Enemy != a.Enemy && t.HP > 0 && !t.ran {
			fast = max(fast, t.Move)
			seen = seen || b.field.visible(a, t)
		}
	}
	if a.Enemy {
		fast += b.bonus
	}
	return fast, seen
}

func (b *Battle) escape(a *Actor) {
	fast, seen := b.opposition(a)
	speed := a.Move
	if !a.Enemy {
		speed += b.bonus
	}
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

// FUN_3334_10d7: check personal losses first, then the side's HP at
// the start of this round. A routed creature heads for a reachable edge.
func (b *Battle) breakRanks(a *Actor) bool {
	if !a.Enemy {
		return false
	}
	if !a.turned {
		m := (a.morale & 127) * 2
		if a.morale < 128 || m > 0 && m <= 102 && m >= 100-100*a.HP/max(1, a.MaxHP) || b.strength > 0 && b.strength >= 100-b.morale {
			return false
		}
		if fast, _ := b.opposition(a); fast > a.Move {
			if a.Stats[1] <= 5 {
				return false
			}
			a.HP = 0
			b.Log = a.Name + " surrenders"
			return true
		}
	}
	start := image.Pt(a.X, a.Y)
	queue := []image.Point{start}
	prev := map[image.Point]image.Point{start: start}
	for i := 0; i < len(queue); i++ {
		p := queue[i]
		for _, d := range steps {
			q := p.Add(d)
			if !inBattle(q.X, q.Y) {
				var path []image.Point
				for p != start {
					path = append(path, p)
					p = prev[p]
				}
				for j := len(path) - 1; j >= 0; j-- {
					if !b.step(a, path[j]) {
						return true
					}
				}
				b.escape(a)
				return true
			}
			if _, seen := prev[q]; !seen && b.field.open(q.X, q.Y) && b.at(q.X, q.Y) == nil {
				prev[q] = p
				queue = append(queue, q)
			}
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
			if t.Enemy == a.Enemy || t.ran || t.HP <= 0 || t.Undead < 1 || t.Undead > 10 || t.turned || !b.field.visible(a, t) {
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
