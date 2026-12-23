package engine

import (
	"encoding/binary"
	"hash/crc32"
	"image"
	"math/rand"
	"testing"

	"pool/internal/combat"
	"pool/internal/magic"
	"pool/internal/model"
)

func TestGuardAndWithdrawal(t *testing.T) {
	a := party()[0]
	b, guard := missileBattle(a)
	b.Moves = 12
	guard.Guarding = true
	var reactions []int
	b.show = func(mode string) {
		if mode == "swing" && b.pose.action == guard {
			reactions = append(reactions, a.X)
		}
	}
	b.Act("3")
	if b.Moves != 9 || len(reactions) != 0 {
		t.Fatal("diagonal step should cost three half-squares outside guard reach")
	}
	b.Act("right")
	if guard.Guarding || len(reactions) != 1 || reactions[0] != 2 {
		t.Fatal("guard did not react on arrival")
	}
	b.Act("up")
	// An eighth-level fighter has two attacks this round, but the guard
	// already used them. Withdrawing provokes just one more attack roll.
	guard.Attacks[0], guard.Sides[0], guard.THAC0 = 3, 6, 99
	b.Round = 2
	r := &recordedDice{state: 42}
	b.rng = r
	b.Act("left")
	if len(reactions) != 2 || reactions[1] != 2 || a.X != 1 || len(r.tape) != 4 {
		t.Fatal("withdrawal attack should precede movement")
	}
}

func TestManualSecondSwing(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 20, X: 2, THAC0: 1, Attacks: [2]int{3}, Dice: [2]int{1}, Sides: [2]int{1}}}
	b, first := missileBattle(a)
	b.Round, b.Moves, first.HP = 2, 12, 1
	second := &Actor{Character: model.Character{HP: 10, AC: 10, X: 2, Y: 1, Enemy: true}, initiative: 1}
	b.Actors = append(b.Actors, second)
	b.Act("right")
	if first.HP != 0 || b.Turn != 0 || b.Moves != 12 {
		t.Fatal("first kill should leave the fighter in Move/Attack")
	}
	b.Act("down")
	if second.HP != 9 || b.Turn != 2 {
		t.Fatalf("expected one remaining swing, got %d HP and turn %d", second.HP, b.Turn)
	}
}

func TestAimAndSwitchWeapon(t *testing.T) {
	a := party()[0]
	for _, i := range []int{1, 0} {
		if err := a.Ready(i); err != nil {
			t.Fatal(err)
		}
	}
	b, first := missileBattle(a)
	second := &Actor{Character: model.Character{Enemy: true, Y: 4, HP: 100, AC: 30}}
	b.Actors = append(b.Actors, second)
	keys := []string{"n", "e", "n", "t"}
	g := game{fight: b, show: func(*game) string {
		k := keys[0]
		keys = keys[1:]
		return k
	}}
	var flight []image.Point
	b.show = func(mode string) {
		if mode == "flight" && b.pose.sprite != nil {
			flight = append(flight, b.pose.point)
		}
	}
	g.aim("aim")
	if b.target != nil || b.Round != 0 || a.Items[0][0x39] != 40 || len(flight) != 0 {
		t.Fatal("cancel should not fire or end turn")
	}
	g.aim("aim")
	if first.HP != 100 || second.HP >= 100 || a.Items[0][0x39] != 38 || len(flight) != 12 || flight[11] != image.Pt(0, 12) {
		t.Fatal("expected a volley at the second enemy")
	}
	b.Turn, first.X, first.Sleeping = 0, 1, 2
	b.Act("right")
	if first.HP != 100 || b.Turn != 0 {
		t.Fatal("cannot strike with a bow")
	}
	b.Act("quick")
	if a.rangedOnly() || first.HP != 0 {
		t.Fatal("quick should switch to melee before attacking")
	}
}

func TestBandageAndBleeding(t *testing.T) {
	p := party()
	b, foe := missileBattle(p[0])
	b.Actors = append(b.Actors, p[1], p[2])
	for _, a := range p[1:3] {
		b.hurt(foe, a, a.HP+9)
	}
	b.Act("bandage")
	if p[1].Dead || p[1].bleeding != 0 || p[1].HP != 0 || !p[2].Dead || b.dying() != nil {
		t.Fatal("only the bandaged character should survive the round at -9")
	}
}

func TestTurnUndead(t *testing.T) {
	c := party()[2]
	b, skeleton := missileBattle(c)
	skeleton.Undead = 1
	b.Act("turn")
	if !c.usedTurn || !skeleton.turned || skeleton.HP == 0 {
		t.Fatal("level five cleric should turn a skeleton without destroying it")
	}
}

func battle(party, enemies []*Actor, rng *rand.Rand) *Battle {
	g := game{rng: rng, enemies: enemies}
	g.Party = party
	g.Mem[posX], g.Mem[posY] = 8, 8
	return g.battle()
}

func TestArenaDuel(t *testing.T) {
	var won, lost bool
	for seed := int64(1); seed <= 12 && !(won && lost); seed++ {
		g := newGame(seed, func(g *game) string {
			if g.mode == "turn" {
				return "alt-q"
			}
			if g.fight != nil && len(g.fight.Actors) != 7 {
				t.Fatal("DOS includes the five spectators in initiative tie rolls")
			}
			return "enter"
		})
		g.enter(0)
		g.Selected, g.Mem[0x6de6] = 1, 1
		watcher, fighter := g.Party[0], g.Party[1]
		hp, xp, before := watcher.HP, watcher.XP, fighter.XP
		g.duel(true)
		if g.ended || g.Mem[0x6dc7] != 0 || fighter.bleeding != 0 || watcher.HP != hp || watcher.XP != xp || len(g.Loot) != 0 {
			t.Fatal("duel affected the party or left the duelist bleeding")
		}
		if fighter.HP == 0 {
			lost = true
			if fighter.XP != before {
				t.Fatal("lost duel awarded XP")
			}
		} else if fighter.XP > before {
			won = true
		}
	}
	if !won || !lost {
		t.Fatalf("arena outcomes: win %v, loss %v", won, lost)
	}
}

func TestCombatRecords(t *testing.T) {
	p := party()
	if len(p) != 6 {
		t.Fatalf("got %d party members", len(p))
	}
	if a := p[0]; a.Name != "HAPLO" || a.AC != -2 || a.THAC0 != 12 || a.Sides[0] != 8 || a.Bonus[0] != 7 {
		t.Fatalf("equipped fighter: %+v", a)
	}
	if p[1].HP != 38 || p[1].MaxHP != 41 || magic.CountSpell(&p[2].Character, 3) != 5 || magic.CountSpell(&p[4].Character, 21) != 3 {
		t.Fatal("saved wounds or memorized spells not loaded")
	}
	if m := monster(1, 2); m == nil || m.Name != "GOBLIN GUARD" || m.HP != 4 || m.Reward != 15 || m.AC != 6 || m.Move != 9 {
		t.Fatal("expected goblin guard with studded leather and shield")
	}
	if m := monster(5, 85); m.AC != 1 || m.THAC0 != 10 || m.Dice[0] != 1 || m.Sides[0] != 10 || m.Bonus[0] != 5 {
		t.Fatalf("tower guard AC %d THAC0 %d damage %dd%d%+d", m.AC, m.THAC0, m.Dice[0], m.Sides[0], m.Bonus[0])
	}
	if monster(1, 255) != nil {
		t.Fatal("missing monster should return nil")
	}
}

type recordedDice struct {
	state model.Random
	tape  []byte
}

func (r *recordedDice) Intn(n int) int {
	v := r.state.Intn(n)
	r.tape = binary.LittleEndian.AppendUint16(r.tape, uint16(v))
	r.tape = binary.LittleEndian.AppendUint16(r.tape, uint16(n))
	return v
}

func TestOgreRoom(t *testing.T) {
	// ECL 24 / GEO 31, event 6. DOS places the ogre to the left of
	// the two orc ranks, three columns west of the party leader.
	g := newGame(1, nil)
	g.Mem[block], g.Mem[0x49c5] = 1, 31
	g.enter(24)
	g.run(4)
	g.changed = false
	g.Mem[posX], g.Mem[posY], g.Mem[direction] = 6, 9, 0
	// DOS slot I, Up, Alt-Q. Skip only the title d4 and load d13
	// from seed 42. The two LOAD_MONSTER records roll ten d6.
	dice := &recordedDice{state: 0xe0a11820}
	g.rng = dice
	g.Party[0].Effects[1] = model.Enchantment{Minutes: 60}
	rounds := 0
	started, won := false, false
	g.show = func(g *game) string {
		b := g.fight
		if b == nil {
			return "enter"
		}
		if !started {
			started = true
			if b.Actors[b.Turn].Name != "DARREN" || dice.state != 0x5e70dbd6 {
				t.Fatalf("first turn %s at state %08x", b.Actors[b.Turn].Name, dice.state)
			}
			if len(b.Actors) != 13 || b.morale != 80 {
				t.Fatalf("actors %d, morale %d", len(b.Actors), b.morale)
			}
			for i, p := range []image.Point{{27, 12}, {26, 12}, {28, 12}, {25, 12}, {26, 11}, {25, 11}} {
				if a := b.at(p.X, p.Y); a == nil || a.Name != "ORC" || a != b.Actors[i+6] {
					t.Fatalf("missing orc at %v", p)
				}
			}
			ogre := b.Actors[12]
			if ogre.Name != "OGRE" || ogre.footprint() != image.Rect(24, 11, 25, 13) || b.at(24, 12) != ogre {
				t.Fatalf("wrong ogre placement: %s %v", ogre.Name, ogre.footprint())
			}
		}
		if b.Round > 25 {
			t.Fatal("battle stalled")
		}
		if b.Won {
			rounds = b.Round
			// CRC of the original DOS Random(word) result/bound pairs,
			// including the final d100 scan for all 13 combatants.
			if rounds != 4 || len(dice.tape) != 1650*4 || crc32.ChecksumIEEE(dice.tape) != 0x5c98c21f {
				t.Fatalf("round %d: %d rolls, CRC %08x", rounds, len(dice.tape)/4, crc32.ChecksumIEEE(dice.tape))
			}
			for i, hp := range []int{46, 38, 16, 23, 19, 21} {
				if p := g.Party[i]; p.HP != hp {
					t.Errorf("%s: %d HP, DOS had %d", p.Name, p.HP, hp)
				}
			}
			won = b.Log == "The party has won.\n\nEach character receives 49\n\nexperience points."
		}
		if g.mode == "turn" {
			return "alt-q"
		}
		return "enter"
	}
	g.move()
	if !won || g.Mem[0x4a2e]&16 == 0 {
		t.Fatal("expected the DOS award and journal entry 53")
	}
	if int(g.Mem[0x49c7]+10*g.Mem[0x49c8]) != rounds+1 || g.Party[0].Effects[1].Minutes != 59-rounds {
		t.Fatal("clock and effects must count the step and each round once")
	}
}

func TestLargeCreatureReach(t *testing.T) {
	ogre := monster(1, 8)
	b, target := missileBattle(ogre)
	target.X, target.Y = 1, 2
	if missileDistance(ogre, target) != 1 || missileDistance(target, ogre) != 1 {
		t.Fatal("lower cell must be in melee range from either direction")
	}
	if !b.fits(ogre, image.Pt(0, 1)) || b.fits(ogre, image.Pt(1, 1)) {
		t.Fatal("move may overlap own cells but not another actor")
	}
	b.field[1][1] = 0
	if b.fits(ogre, image.Pt(1, 0)) {
		t.Fatal("lower cell cannot pass through a wall")
	}
	if !b.field.Visible(ogre.footprint(), target.footprint()) {
		t.Fatal("lower cell has an unobstructed diagonal")
	}
	a := party()[0]
	rolls := rand.New(rand.NewSource(1))
	for range 16 {
		if b.rollDamage(a, ogre, 0) != 8+rolls.Intn(12) || b.rollDamage(a, target, 0) != 8+rolls.Intn(8) {
			t.Fatal("long sword should roll d12 against ogre and d8 against normal target")
		}
	}
}

func TestCombatQuickVictory(t *testing.T) {
	p := party()
	xp := p[0].XP
	enemies := []*Actor{monster(1, 2), monster(1, 4)}
	b := battle(p, enemies, rand.New(rand.NewSource(4)))
	for i := 0; !b.Done && i < 200; i++ {
		a := b.Actors[b.Turn]
		if a.HP <= 0 || !combat.InBounds(a.X, a.Y) || b.at(a.X, a.Y) != a {
			t.Fatalf("invalid turn: %+v", a)
		}
		b.Act("quick")
	}
	if !b.Won || enemies[0].HP != 0 || enemies[1].HP != 0 {
		t.Fatalf("battle failed: %s", b.Log)
	}
	b.Act("quick")
	if p[0].XP != xp+5 {
		t.Errorf("expected one share of 30 XP, got %d", p[0].XP-xp)
	}
}

func TestCombatMovementAndMelee(t *testing.T) {
	a, m := party()[0], monster(1, 2)
	a.Dex = 23
	b := battle([]*Actor{a}, []*Actor{m}, rand.New(rand.NewSource(1)))
	a.X, m.Y = 1, a.Y
	b.field[a.Y][0] = 6
	b.Act("left")
	if a.X != 1 || b.Moves != 24 {
		t.Fatal("blocked step spent movement")
	}
	b.Act("right")
	if a.X != 2 || b.Moves != 22 || b.Turn != 0 {
		t.Fatal("step failed")
	}
	m.X = 3
	m.Sleeping = 2
	b.Act("right")
	if !b.Won || a.X != 2 {
		t.Fatal("moving into opponent should attack")
	}
}

func TestCombatSpellsAndGuard(t *testing.T) {
	p := party()
	c, m := p[2], monster(1, 2)
	// Give the cleric enough initiative to finish curing before the guard acts.
	c.Dex, m.Dex = 23, 3
	b := battle([]*Actor{c}, []*Actor{m}, rand.New(rand.NewSource(9)))
	hp := c.HP
	b.spellID, b.target = 3, c
	b.Act("cast")
	if magic.CountSpell(&c.Character, 3) != 4 || c.HP <= hp || c.HP > c.MaxHP || b.Turn != 1 {
		t.Fatal("cure failed or did not end turn")
	}
	b.Act("guard")
	if !m.Guarding || b.Turn != 0 {
		t.Fatal("guard failed")
	}
	mage := p[4]
	mage.Dex = 23
	b = battle([]*Actor{mage}, []*Actor{m}, rand.New(rand.NewSource(9)))
	m.X, m.Y = mage.X+3, mage.Y
	b.spellID, b.target = 21, m
	b.Act("cast")
	if magic.CountSpell(&mage.Character, 21) != 2 || m.Sleeping == 0 || b.Turn != 0 || b.Round != 2 {
		t.Fatal("sleep should skip opponent turn")
	}
}
