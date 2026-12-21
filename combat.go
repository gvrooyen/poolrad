package main

import (
	"encoding/binary"
	"fmt"
	"image"
	"os"
)

type Actor struct {
	Name                              string
	Levels                            [8]int
	Gender                            int
	Look                              appearance
	HP, MaxHP, AC, XP, X, Y, Icon     int
	THAC0, Dex, Level, Move, Reward   int
	Dice, Sides, Bonus, Attacks       [2]int
	Mage, Kind, Size, Race, SaveBonus int
	Spells                            [21]byte
	Known                             [57]bool
	Slots                             [6]int
	Effects                           [57]enchantment
	Traits                            [256]bool
	Age                               int
	Poisoned                          bool
	Drained, LostHP                   int
	Items                             []Item
	DOSRecord, DOSExtras              []byte
	Money, Stats                      [7]int
	Saves                             [5]int
	Skills                            [8]int
	Alignment, Class, ClassMask       int
	ImmuneSleep                       bool
	Enemy, Guarding                   bool
	Sleeping, initiative              int
	facing, bleeding                  int
	Morale                            int
	Controlled                        bool
	Dead, Stoned                      bool
	ran, delayed, turned              bool
	Cleric, Undead                    int
	remaining, hitBonus               int
	usedTurn                          bool
	recovery                          int
	casting, priority                 int
	readingScroll                     bool
	castTarget                        *Actor
	aiTarget                          *Actor
	preference, breaths               int
	hitThisRound, attacked, autoCast  bool
}

// Both SAV and MONCHA contain the calculated combat stats, including bonuses
// from readied equipment (records.md, character sheet FUN_4894_004a).
func decodeActor(d []byte) *Actor {
	if len(d) < 0x11d || d[0] > 15 {
		return nil
	}
	a := &Actor{Name: string(d[1 : 1+d[0]]), HP: int(d[0x11b]), MaxHP: int(d[0x32]),
		AC: 60 - int(d[0x111]), THAC0: 60 - int(d[0x110]), Dex: int(d[0x13]), Level: int(d[0x73]),
		XP: int(binary.LittleEndian.Uint32(d[0xac:])), Icon: int(d[0xbf]), Move: int(d[0x11c]),
		ImmuneSleep: d[0x76] != 0 || d[0x2e] == 2,
		Morale:      int(d[0x84]), Cleric: int(d[0x96]), Undead: int(d[0x76]),
		Reward: int(binary.LittleEndian.Uint16(d[0xb8:])) + int(d[0xb1])*int(d[0xba])}
	for i := range a.Dice {
		a.Attacks[i] = int(d[0xa1+i]) // half-attacks per round
		a.Dice[i] = int(d[0x115+i])
		a.Sides[i] = int(d[0x117+i])
		a.Bonus[i] = int(int8(d[0x119+i]))
	}
	copy(a.Spells[:], d[0x17:0x2c])
	for i := range a.Slots {
		a.Slots[i] = int(d[0xb2+i])
	}
	for id := 1; id < len(spells); id++ {
		a.Known[id] = d[0x32+id] == 1
	}
	a.Mage, a.Kind, a.Size, a.Race = int(d[0x9b]), int(d[0x9f]), int(d[0x6c]), int(d[0x2e])
	a.Age, a.SaveBonus = int(binary.LittleEndian.Uint16(d[0x30:])), int(int8(d[0x101]))
	a.Drained, a.LostHP = int(d[0x74]), int(d[0x75])
	a.Alignment, a.Class, a.ClassMask = int(d[0xa0]), int(d[0x2f]), int(d[0xb0])
	a.Gender = int(d[0x9e])
	for i := range a.Levels {
		a.Levels[i] = int(d[0x96+i])
	}
	for i := range a.Stats {
		a.Stats[i] = int(d[0x10+i])
		a.Money[i] = int(binary.LittleEndian.Uint16(d[0x88+2*i:]))
	}
	for i := range a.Saves {
		a.Saves[i] = int(d[0x6d+i])
	}
	for i := range a.Skills {
		a.Skills[i] = int(d[0x77+i])
	}
	return a
}

func party() []*Actor {
	var p []*Actor
	for i := 1; i <= 6; i++ {
		d, _ := os.ReadFile(fmt.Sprintf("chrdatb%d.sav", i))
		inventory, _ := os.ReadFile(fmt.Sprintf("chrdatb%d.itm", i))
		effects, _ := os.ReadFile(fmt.Sprintf("chrdatb%d.spc", i))
		if a, err := dosActor(d, inventory, effects); err == nil {
			p = append(p, a)
		}
	}
	return p
}

func monster(block, id int) *Actor {
	raw := record("moncha", block, id)
	a := decodeActor(raw)
	if a != nil {
		a.DOSRecord = raw
		a.Enemy = true
		a.Icon = id
		a.Items = items(record("monitm", block, id))
		for data := record("monspc", block, id); len(data) >= 9; data = data[9:] {
			a.Traits[data[0]] = true
			if data[0] == 88 {
				a.breaths = 3
			}
		}
	} // LOAD_MONSTER may supply a different CPIC id.
	return a
}

type Battle struct {
	field                             battlefield
	Actors                            []*Actor
	Turn, Round, Moves                int
	Log                               string
	Done, Won                         bool
	Fled                              bool
	surprise, morale, strength, bonus int
	partyFacing                       int
	noMagic, quickMagic               bool
	coins                             [7]int
	loot                              []Item
	duel, noLoot                      bool
	target                            *Actor
	spellID                           int
	clouds                            []cloud
	outdoors, camp                    bool
	pose                              combatPose
	show                              func(string)
	rng                               diceSource
}

func (g *game) battle() *Battle {
	b := &Battle{rng: g.rng, field: g.buildField(), outdoors: g.Mem[0x49e6] == 0}
	b.surprise, b.morale = int(g.Mem[0x6dcb]), min(100, int(g.Mem[0x6dc6]))
	b.bonus, b.noMagic = int(g.Mem[0x6e72]), g.Mem[0x49e5] != 0
	b.coins, b.loot = g.coins, g.stock
	b.duel, b.noLoot = g.Mem[0x6de6] != 0, g.Mem[0x6de3] == 1
	g.Mem[0x6dcb] = 0
	g.deploy(b)
	if len(b.Actors) > 0 {
		b.partyFacing = b.Actors[0].facing
	}
	for _, a := range b.Actors {
		// Keep an unplaced hero in the initiative list but off the field.
		a.ran = !inBattle(a.X, a.Y)
		a.delayed, a.turned, a.usedTurn = false, false, false
		a.aiTarget, a.preference, a.autoCast = nil, 0, false
		if !a.Enemy && a.Morale >= 128 && (a.Morale&127 == 0 || a.Morale&127 > 102) {
			a.Morale = 128 + b.morale
		}
		a.casting, a.castTarget, a.readingScroll = 0, nil, false
		a.hitBonus = int(int8(g.Mem[0x6e71]))
		if a.Enemy {
			a.hitBonus = int(int8(g.Mem[0x6e70]))
		}
	}
	b.next()
	return b
}

func (b *Battle) roll(n, sides int) int {
	total := 0
	for range n {
		total += 1 + b.rng.Intn(sides)
	}
	return total
}

// FUN_320c_0131 scans after every turn, including the killing blow,
// but never before the first initiative roll.
func (b *Battle) pickNext() int {
	if b.Round == 0 {
		return 0
	}
	best, tie := 0, 0
	for i, a := range b.Actors {
		t := b.roll(1, 100)
		if a.HP <= 0 || a.ran || a.initiative == 0 {
			continue
		}
		if a.initiative > best || (a.initiative == best && t >= tie) {
			b.Turn, best, tie = i, a.initiative, t
		}
	}
	return best
}

func (b *Battle) next() {
	best := b.pickNext()
	heroes, foes := 0, 0
	for _, a := range b.Actors {
		if a.ran {
			continue
		}
		if a.Enemy {
			if a.HP > 0 {
				foes++
			}
		} else if a.HP > 0 {
			heroes++
		}
	}
	if heroes == 0 || foes == 0 {
		b.Done = true
		b.Won = heroes > 0
		if b.Won {
			share := b.victoryShare()
			for _, a := range b.Actors {
				a.bleeding = 0
				if !a.Enemy && !a.ran && a.HP > 0 && !a.active(36) {
					a.award(share)
				}
				if a.recovery > 0 {
					a.HP, a.recovery = min(a.MaxHP, a.recovery), 0
				}
			}
			b.Log = fmt.Sprintf("The party has won.\n\nEach character receives %d\n\nexperience points.", share)
		} else if b.Fled {
			b.Log = "The party has fled!"
		} else {
			b.Log = "Defeat!"
		}
		return
	}
	// Round start: FUN_3aae_0000.
	for ; ; best = b.pickNext() {
		if best == 0 {
			b.Round++
			if b.Round > 1 {
				b.advanceMagic()
			}
			hp, total := 0, 0
			for _, a := range b.Actors {
				if a.Enemy {
					total += a.MaxHP
					if !a.ran {
						hp += a.HP
					}
				}
				if a.bleeding > 0 {
					a.bleeding++
					if a.bleeding >= 10 {
						a.Dead = true
						a.bleeding = 0
					}
				}
				a.delayed = false
				a.hitThisRound, a.attacked = false, false
				if a.HP <= 0 || a.ran {
					continue
				}
				if a.Traits[98] {
					a.HP = min(a.MaxHP, a.HP+3)
				}
				adj := max(0, a.Dex-15) + min(0, a.Dex-6)
				a.initiative = max(1, b.roll(1, 6)+adj)
				if (!a.Enemy && b.surprise&1 != 0) || (a.Enemy && b.surprise&2 != 0) {
					a.initiative = max(0, a.initiative-6)
				}
			}
			b.surprise = 0
			b.strength = 5 * (20 * hp / max(1, total))
			continue
		}
		a := b.Actors[b.Turn]
		a.priority, a.initiative = min(best, 19), 0 // Alt-Q reselects at 20, then acts at 19.
		a.Guarding = false
		if a.casting != 0 && !a.autoCast {
			b.releaseSpell(a)
			b.next()
			return
		}
		if a.helpless() {
			continue
		}
		if !a.delayed {
			b.Moves = b.movement(a)
			a.remaining = b.Moves
		} else {
			b.Moves = a.remaining
		}
		return
	}
}

func (b *Battle) at(x, y int) *Actor {
	for _, a := range b.Actors {
		if a.HP > 0 && !a.ran && image.Pt(x, y).In(a.footprint()) {
			return a
		}
	}
	return nil
}

func inBattle(x, y int) bool { return x >= 0 && y >= 0 && x < BattleWidth && y < BattleHeight }

func (b *Battle) rollDamage(a, t *Actor, hand int) int {
	dice, sides, bonus := a.Dice[hand], a.Sides[hand], a.Bonus[hand]
	if hand == 0 && (t.Size > 128 || t.Size&7 > 1) {
		if i, w := a.readyWeapon(); i >= 0 && w[2] != 0 && w[3] != 0 {
			dice, sides = int(w[2]), int(w[3])
			bonus += int(int8(w[4])) - int(int8(w[11]))
		}
	}
	return max(1, b.roll(dice, sides)+bonus)
}

func (b *Battle) strike(a, t *Actor) bool {
	return b.melee(a, t, false)
}

func (b *Battle) melee(a, t *Actor, sweep bool) bool {
	if t.hiddenFrom(a) {
		b.Log = "Cannot see target"
		return false
	}
	if a.rangedOnly() {
		b.Log = "Ready a melee weapon"
		return false
	}
	a.attacked = true
	a.reveal()
	b.animate(a, t, -1)
	if t.helpless() {
		b.hurt(a, t, t.HP+5)
		return true
	}
	damage := 0
	for hand := 1; hand >= 0; hand-- {
		n := (a.speed(a.Attacks[hand]) + (b.Round+1)%2) / 2
		if sweep {
			n = 1 - hand
		}
		for range n {
			if a.Sides[hand] <= 0 {
				continue
			}
			need := a.toHit(t)
			roll := b.roll(1, 20)
			if roll == 20 || (roll != 1 && roll >= need) {
				damage += b.rollDamage(a, t, hand)
			}
		}
	}
	b.weaponHit(a, t, damage, false)
	return true
}

func (b *Battle) hurt(a, t *Actor, damage int) {
	if damage == 0 {
		playSound(9)
		b.Log = a.Name + "\nattacks\n" + t.Name + "\nand misses"
		if b.show != nil {
			b.show("result")
		}
		return
	}
	playSound(7)
	t.hitThisRound = true
	t.Sleeping = 0
	t.removeMagic(21)
	over := damage - t.HP
	t.HP = max(0, -over)
	b.Log = fmt.Sprintf("%s\nattacks\n%s\nhitting for %d\npoints of damage", a.Name, t.Name, damage)
	if t.casting != 0 {
		if t.autoCast {
			// FUN_10ba_148b uses the current character, not the victim.
			b.Actors[b.Turn].spendSpell(t.casting)
			t.autoCast = false
		} else {
			t.initiative = 0
		}
		t.casting, t.castTarget = 0, nil
		t.readingScroll = false
		b.Log += ". Spell lost!"
	}
	if b.show != nil {
		b.show("result")
	}
	if t.HP == 0 {
		t.initiative = 0
		t.Dead = over >= 10
		b.Log += "\n" + t.Name + " goes down"
		if t.Dead {
			b.Log += "\nand is killed"
		} else if over > 0 {
			t.bleeding = over
			b.Log += "\nand is dying"
		}
		b.effect(t, 11)
		if !t.Enemy {
			for cell := range cellsOf(t.footprint()) {
				b.field[cell.Y][cell.X] = 31
			}
		}
	}
}

// Breadth-first search finds the nearest reachable opponent even behind a
// rank of allies. Follow the path only as far as this turn allows.
func (b *Battle) pursue(a *Actor) {
	start := image.Pt(a.X, a.Y)
	queue := []image.Point{start}
	prev := map[image.Point]image.Point{start: start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range steps {
			q := p.Add(d)
			if _, seen := prev[q]; seen {
				continue
			}
			prev[q] = p
			if b.fits(a, q) {
				queue = append(queue, q)
				continue
			}
			var t *Actor
			for cell := range cellsOf(a.footprint().Add(q.Sub(start))) {
				if other := b.at(cell.X, cell.Y); other != nil && other.Enemy != a.Enemy && !other.hiddenFrom(a) {
					t = other
					break
				}
			}
			if t == nil {
				continue
			}
			var path []image.Point
			for p != start {
				path = append(path, p)
				p = prev[p]
			}
			for j := len(path) - 1; j >= 0; j-- {
				if !b.step(a, path[j]) {
					return
				}
			}
			if a.rangedOnly() {
				a.readyMelee()
			}
			b.strike(a, t)
			return
		}
	}
	a.Guarding = true
	b.Log = a.Name + " guards"
}

func (b *Battle) Act(action string) {
	if b.Done {
		return
	}
	a := b.Actors[b.Turn]
	switch action {
	case "quick":
		b.quickTurn(a)
	case "aim":
		t := b.target
		if t == nil || a.Enemy == t.Enemy || t.HP <= 0 || t.ran {
			return
		}
		if missileDistance(a, t) == 1 {
			if !b.strike(a, t) {
				return
			}
		} else if !b.shoot(a, t) {
			b.Log = "No clear shot in range"
			return
		}
	case "delay":
		if a.delayed {
			b.Log = "Already delayed"
			return
		}
		a.remaining, a.delayed, a.initiative = b.Moves, true, 1
		b.Log = a.Name + " delays"
	case "quit":
		b.Log = a.Name + " ends turn"
	case "bandage":
		t := b.dying()
		if t == nil {
			return
		}
		t.bleeding = 0
		b.Log = t.Name + " is bandaged"
	case "turn":
		if a.Cleric == 0 || a.usedTurn {
			return
		}
		b.turnUndead(a)
	case "cast":
		if !b.cast(a) {
			b.Log = "No usable spell"
			return
		}
	case "attack":
		b.pursue(a)
	case "guard":
		if a.rangedOnly() {
			return
		}
		a.Guarding = true
		b.Log = a.Name + " guards"
	default:
		d, ok := directions[action]
		if !ok {
			return
		}
		x, y := a.X+d.X, a.Y+d.Y
		if !inBattle(x, y) {
			b.escape(a)
			break
		}
		t := b.at(x, y)
		if !b.field.open(x, y) || (t != nil && t.Enemy == a.Enemy) {
			b.Log = "Blocked"
			return
		}
		if t != nil {
			if !b.strike(a, t) {
				return
			}
		} else {
			if b.step(a, image.Pt(x, y)) && b.Moves >= 2 {
				return
			}
		}
	}
	b.target = nil
	b.next()
}
