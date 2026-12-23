package engine

import "image"

// DS:2736/273F, clockwise from north. The manual pathfinder has a
// different order and is not used for computer-controlled movement.
var compass = [...]image.Point{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}

// FUN_56c1_057b tests overlapping cones from the neighbouring square.
// In particular (-3,+1) points southwest, not west.
func inCone(a, t image.Point, d int) bool {
	v := compass[d]
	x, y := a.X+v.X, a.Y+v.Y
	if !inBattle(x, y) {
		return false
	}
	dx, dy := t.X-x, t.Y-y
	if d&1 != 0 {
		return dx*v.X >= 0 && dy*v.Y >= 0
	}
	return dx*v.X+dy*v.Y >= absInt(dx*v.Y-dy*v.X)
}

func toward(a, t *Actor) int {
	return directionTo(image.Pt(a.X, a.Y), image.Pt(t.X, t.Y))
}

func directionTo(a, t image.Point) int {
	for d := range compass {
		if inCone(a, t, d) {
			return d
		}
	}
	return 0
}

// FUN_56c1_002e uses exchange sort before FUN_10ba_2433 filters by
// side. Equal-cost entries can change places even when their own
// comparison is a tie, which matters when the AI rolls an index.
func (b *Battle) opponents(a *Actor, reach int, ignoreTerrain bool) []*Actor {
	type sight struct {
		actor     *Actor
		cost, dir int
	}
	var scan []sight
	for _, t := range b.Actors {
		cost := halfDistance(a, t)
		if t.ran || t.HP <= 0 || cost/2 > reach {
			continue
		}
		// A wall can hide the nearest cell of an otherwise visible giant.
		best := sight{actor: t, cost: 2*reach + 2}
		for q := range cellsOf(t.footprint()) {
			for p := range cellsOf(a.footprint()) {
				dx, dy := absInt(p.X-q.X), absInt(p.Y-q.Y)
				d := 2*max(dx, dy) + min(dx, dy)
				if d < best.cost && (ignoreTerrain || b.field.clearLine(p, q)) {
					best.cost = d
					best.dir = directionTo(p, q)
				}
			}
		}
		if best.cost/2 <= reach {
			scan = append(scan, best)
		}
	}
	var list []*Actor
	for i := range scan {
		for j := i + 1; j < len(scan); j++ {
			x, y := scan[i], scan[j]
			if y.cost < x.cost || y.cost == x.cost && y.dir < x.dir && y.dir%2 <= x.dir%2 {
				scan[i], scan[j] = y, x
			}
		}
		if t := scan[i].actor; t.Enemy != a.Enemy {
			list = append(list, t)
		}
	}
	return list
}

// FUN_3aae_37e4 deliberately retains a known target behind a wall.
func (b *Battle) findTarget(a *Actor, reach int, skipCheck, forceNew bool) *Actor {
	if t := a.aiTarget; !forceNew && t != nil && t.Enemy != a.Enemy && t.HP > 0 && !t.ran && !t.hiddenFrom(a) {
		return t
	}
	a.aiTarget = nil
	for pass := 0; pass < 2; pass++ {
		list := b.opponents(a, reach, pass != 0)
		left := len(list)
		for tries := 0; tries < 20 && left > 0; tries++ {
			i := b.roll(1, len(list)) - 1
			t := list[i]
			if t == nil {
				continue
			}
			if !t.hiddenFrom(a) || skipCheck && pass != 0 {
				a.aiTarget = t
				return t
			}
			list[i] = nil
			left--
		}
		if forceNew {
			break
		}
	}
	return nil
}

var probeOffsets = [6][5]int{
	{0, -1, -2, 1, 2}, {0, 1, 2, -1, -2}, {-1, 1, 0, -2, 2},
	{1, -1, 0, 2, -2}, {0, -1, -2, -3, 4}, {0, 1, 2, 3, 4},
}

type advanceState struct{ last, stalls int }

// FUN_3334_07f2. A failed probe and a reversal both change the
// preference, then the target, then exhaust movement on the third stall.
func (b *Battle) autoStep(a *Actor, s *advanceState, flee bool) bool {
	base := b.partyFacing
	if flee {
		a.preference = b.roll(1, 2)
		if !a.Enemy {
			base = (base + 4) & 7
		}
	} else {
		t := b.findTarget(a, 255, false, false)
		// The pursuit loop picks a target before checking whether a step
		// remains possible, even after the third stall cleared the target.
		if t == nil || a.Class == 5 {
			return false
		}
		base = toward(a, t)
	}
	if b.Moves < 2 {
		return false
	}
	dir := -1
	pos := image.Pt(a.X, a.Y)
	for _, off := range probeOffsets[a.preference-1] {
		d := (base + off) & 7
		p := pos.Add(compass[d])
		if !inBattle(p.X, p.Y) || b.field[p.Y][p.X] == 0 {
			if flee {
				b.escape(a)
				return false
			}
			continue
		}
		if 2+d%2 > b.Moves || !b.fits(a, p) {
			continue
		}
		if !a.active(36) && !a.active(34) && !a.Traits[111] && !a.Traits[125] && b.inCloud(p.X, p.Y) {
			continue
		}
		dir = d
		break
	}
	if dir < 0 || (dir+4)&7 == s.last {
		s.stalls++
		a.preference = a.preference%6 + 1
		if s.stalls >= 2 {
			a.aiTarget = nil
		}
		if s.stalls == 3 {
			b.Moves = 0
			return true
		}
		if s.stalls == 2 && b.findTarget(a, 255, true, false) == nil {
			return false
		}
		if dir < 0 {
			return true
		}
	}
	s.last = dir
	return b.step(a, pos.Add(compass[dir]))
}

func (b *Battle) quickTurn(a *Actor) {
	if a.preference == 0 || a.preference > 4 || b.roll(1, 4) == 1 {
		if b.roll(1, 8) == 8 {
			a.preference = 4 + b.roll(1, 2)
		} else {
			a.preference = b.roll(1, 4)
		}
	}
	flee := b.checkMorale(a)
	if a.HP <= 0 {
		return
	}
	if flee && b.show != nil {
		b.show("result")
	}
	if b.autoMagic(a) {
		a.autoCast = a.casting != 0
		return
	}
	b.chooseWeapons(a)
	if b.findTarget(a, 255, true, false) != nil {
		if b.specialAttack(a) {
			return
		}
		s := advanceState{last: 8}
		left := b.attacks(a)
		shotsLeft := 0
		for flee && b.Moves >= 2 {
			if !b.autoStep(a, &s, true) {
				return
			}
		}
		for range 20 {
			i, w := a.readyWeapon()
			reach := 1
			if i >= 0 && w[12] > 1 {
				reach = int(w[12]) - 1
			}
			t := a.aiTarget
			// The original checks for side 1 here, even for a monster.
			if t == nil || !t.Enemy || t.HP <= 0 || t.ran || t.hiddenFrom(a) || !b.inTargetRange(a, t, reach) {
				list := b.opponents(a, reach, false)
				if len(list) == 0 {
					if !b.autoStep(a, &s, false) {
						break
					}
					continue
				}
				t = list[b.roll(1, len(list))-1]
				if reach > 1 && w[14]&0x14 != 0x14 && missileDistance(a, list[0]) == 1 {
					// DOS returns to the outer target search after switching
					// weapons. The discarded missile pick was only a local.
					b.chooseWeapons(a)
					b.findTarget(a, 255, true, false)
					continue
				}
				a.aiTarget = t
			}
			if missileDistance(a, t) == 1 {
				if b.sweep(a, t) {
					return
				}
				if b.melee(a, t, &left) {
					if left == [2]int{} {
						return
					}
					b.findTarget(a, 255, true, false)
				}
			} else if shot, ok := b.missile(a, t); ok {
				if shotsLeft > 0 {
					shot.shots = min(shot.shots, shotsLeft)
				}
				shotsLeft = b.volley(a, t, shot)
				if shotsLeft == 0 {
					return
				}
				b.findTarget(a, 255, true, false)
			}
		}
	}
	if a.HP > 0 && !a.ran && !a.helpless() {
		if i, w := a.readyWeapon(); i < 0 || w[12] <= 1 {
			a.Guarding = true
			b.Log = a.Name + " guards"
		}
	}
}

// The retention check uses the target's origin. The subsequent sight
// scan can still find a large creature via another cell of its footprint.
func (b *Battle) inTargetRange(a, t *Actor, reach int) bool {
	dx, dy := absInt(t.X-a.X), absInt(t.Y-a.Y)
	return max(dx, dy)+min(dx, dy)/2 <= reach && b.field.visible(a, t)
}

func (b *Battle) releaseSpell(a *Actor) {
	id, t := a.casting, a.castTarget
	if a.autoCast {
		b.autoResolve(a, id)
	} else if t != nil && b.canCast(a) && b.validSpellTarget(a, t, id) {
		b.resolve(a, t, id)
	} else {
		b.Log = a.Name + " loses a spell"
	}
	a.casting, a.castTarget, a.readingScroll, a.autoCast = 0, nil, false, false
}

// FUN_3aae_0e82: the first melee attack may sweep adjacent 0-HD foes.
func (b *Battle) sweep(a, t *Actor) bool {
	limit := a.Levels[2]
	count := b.attacks(a)[0]
	if a.attacked || a.Race == 0 || limit <= count || t.Level != 0 || a.rangedOnly() {
		return false
	}
	var foes []*Actor
	for _, other := range b.opponents(a, 1, false) {
		if other.Level == 0 {
			foes = append(foes, other)
			// DOS swaps the chosen foe into slot one. The displaced foe
			// takes its old slot, which determines who gets each roll.
			if other == t {
				foes[0], foes[len(foes)-1] = other, foes[0]
			}
		}
	}
	if len(foes) <= count {
		return false
	}
	for _, foe := range foes[:min(len(foes), limit)] {
		a.aiTarget = foe
		b.melee(a, foe, &[2]int{1, 0})
	}
	b.findTarget(a, 255, true, false)
	return true
}
