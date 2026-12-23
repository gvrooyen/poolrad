package engine

import (
	"testing"

	"pool/internal/ai"
	"pool/internal/model"
)

func TestGiantPatrolTargetOrder(t *testing.T) {
	// Finn's second turn in the castle patrol. Both giants extend south
	// into melee range. DOS rolls 2 on a d2 and strikes the western one.
	finn := &Actor{Character: model.Character{HP: 34, X: 24, Y: 9}}
	west := &Actor{Character: model.Character{HP: 30, Enemy: true, Size: 2, X: 23, Y: 7}}
	east := &Actor{Character: model.Character{HP: 14, Enemy: true, Size: 2, X: 25, Y: 7}}
	b := Battle{Actors: []*Actor{finn, west, east}}
	if got := b.opponents(finn, 1, true); len(got) != 2 || got[1] != west {
		t.Fatal("giant patrol should sort northeast before northwest")
	}
}

func TestEttinBehindWall(t *testing.T) {
	// At Stojanow Gate Bart can see the ettin's upper square but
	// the lower square, one half-step nearer, is behind a wall.
	bart := &Actor{Character: model.Character{HP: 63, X: 24, Y: 11}}
	b, ettin := missileBattle(bart)
	ettin.X, ettin.Y, ettin.Size = 21, 8, 2
	mage := &Actor{Character: model.Character{HP: 18, Enemy: true, X: 23, Y: 7}}
	b.Actors = append(b.Actors, mage)
	b.field[10][22] = 6
	if got := b.opponents(bart, 4, false); len(got) != 2 || got[0] != mage {
		t.Fatal("visible cells tie at cost nine, north sorts before northwest")
	}
	if got := b.opponents(bart, 4, true); len(got) != 2 || got[0] != ettin {
		t.Fatal("ignoring terrain puts the ettin first")
	}
}

func TestMirrorImageWeaponHit(t *testing.T) {
	a := party()[0]
	b, mage := missileBattle(a)
	r := &recordedDice{state: 42}
	b.rng = r
	mage.Effects[32] = model.Enchantment{Minutes: 5, Images: 2}
	b.weaponHit(a, mage, 9, false)
	if len(r.tape) != 4 || r.tape[2] != 3 || mage.HP != 91 || mage.Effects[32].Images != 2 {
		t.Fatalf("expected a d3 and an unimpeded hit, got %x, %d HP, %d images", r.tape, mage.HP, mage.Effects[32].Images)
	}
}

func TestAITargetRetention(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 10}}
	b, far := missileBattle(a)
	near := &Actor{Character: model.Character{HP: 10, Enemy: true, X: 1}}
	b.Actors = append(b.Actors, near)
	// The first d2 in this fixture is 2. The nearer target sorts first.
	if b.findTarget(a, 10, true, false) != far {
		t.Fatal("expected a random pick from the distance-sorted list")
	}
	b.field[0][2] = 6
	if b.findTarget(a, 1, false, false) != far || b.findTarget(a, 10, false, true) != near {
		t.Fatal("only a fresh pick should enforce range and sight")
	}
	near.ran = true
	far.Effects[30] = model.Enchantment{Minutes: 5}
	if b.findTarget(a, 10, false, true) != nil || b.findTarget(a, 255, true, false) != far {
		t.Fatal("only the pursuit fallback may ignore terrain and invisibility")
	}
}

func TestAIMovement(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 10, X: 5, Y: 5}}
	b, foe := missileBattle(a)
	for _, c := range [][3]int{{1, -3, 0}, {2, 1, 2}, {-3, 1, 5}} {
		foe.X, foe.Y = a.X+c[0], a.Y+c[1]
		if d := toward(a, foe); d != c[2] {
			t.Fatalf("direction for %v: %d", c, d)
		}
	}
	foe.X, foe.Y = 9, 5
	b.field[5][6] = 6
	for i, y := range []int{4, 6, 4, 6, 4, 6} {
		a.X, a.Y, a.preference, b.Moves = 5, 5, i+1, 3
		if !b.autoStep(a, &advanceState{last: 8}, false) || a.X != 6 || a.Y != y || b.Moves != 0 {
			t.Fatalf("blocked east, preference %d: %d,%d", i+1, a.X, a.Y)
		}
	}
	a.X, a.Y, a.Class, b.Moves = 5, 5, 5, 12
	b.quickTurn(a)
	if !a.Guarding || a.X != 5 || a.Y != 5 {
		t.Fatal("single-class mage advanced")
	}
	a.Class, a.preference = 2, 1
	for _, d := range ai.Compass {
		b.field[5+d.Y][5+d.X] = 6
	}
	s := advanceState{last: 8}
	for i := 1; i <= 3; i++ {
		if !b.autoStep(a, &s, false) || s.stalls != i || a.preference != i+1 {
			t.Fatalf("stall %d: %+v", i, s)
		}
	}
	if a.aiTarget != nil || b.Moves != 0 {
		t.Fatal("third stall should abandon pursuit")
	}
	if b.autoStep(a, &s, false) || a.aiTarget != foe {
		t.Fatal("the final pursuit pass should reacquire a target before guarding")
	}
}

func TestAIMorale(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 5, MaxHP: 10, Enemy: true, Morale: 255, Move: 6}}
	b, foe := missileBattle(a)
	b.morale, b.strength, foe.Move = 40, 60, 6
	if b.checkMorale(a) {
		t.Fatal("exact group threshold should hold")
	}
	b.strength = 55
	if !b.checkMorale(a) {
		t.Fatal("equal speed allows flight")
	}
	foe.Move, a.Stats[1] = 7, 5
	if b.checkMorale(a) || a.HP == 0 {
		t.Fatal("slow creature with INT 5 should fight on")
	}
	a.Stats[1]++
	if b.checkMorale(a) || a.HP != 0 || a.ran || a.Dead {
		t.Fatal("expected surrender, not escape or death")
	}
	a.HP, a.Morale, a.turned = 5, 153, false
	if b.checkMorale(a) || a.HP != 5 {
		t.Fatal("individual morale should pass at exactly 50% loss")
	}
	a.turned = true
	if !b.checkMorale(a) {
		t.Fatal("turning overrides morale")
	}
}

func TestAISweep(t *testing.T) {
	a := party()[0]
	a.Levels[2], a.Attacks[0] = 2, 2
	b, first := missileBattle(a)
	first.X, first.Sleeping = 1, 1
	second, third := *first, *first
	second.X, second.Y, third.Y = 0, 1, 1
	b.Actors = append(b.Actors, &second, &third)
	if !b.sweep(a, &third) || third.HP != 0 || second.HP != 0 || first.HP == 0 || a.aiTarget != first {
		t.Fatal("sweep should swap the chosen foe into first place, hit two, then retarget the survivor")
	}
}

func TestAIBreathReflection(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 40, MaxHP: 40, Size: 4}, breaths: 3}
	b, foe := missileBattle(a)
	a.aiTarget, b.Round, b.field[0][4] = foe, 1, 6
	foe.Saves[3] = 21
	// After stops at x=3,4,3,1 the bolt has 6 half-squares left.
	// Its cumulative return cost reaches 8 on the dragon's second cell,
	// which the DOS end-of-line handler hits again despite the first hit.
	if !b.specialAttack(a) || a.breaths != 2 || foe.HP != 20 || a.HP != 0 {
		t.Fatalf("outgoing and reflected damage: target %d dragon %d", foe.HP, a.HP)
	}
}

func TestObliqueBreathReflection(t *testing.T) {
	// In the tower, aiming northeast starts the bolt at (29,12).
	// It hits the wall at (32,10), then Carl on the return leg.
	dragon := &Actor{Character: model.Character{X: 27, Y: 13, HP: 80, MaxHP: 80, Size: 4}}
	b, carl := missileBattle(dragon)
	carl.X, carl.Y, carl.Saves[3] = 28, 12, 21
	b.field[10][32] = 6
	b.breathBolt(dragon, &Actor{Character: model.Character{X: 28, Y: 11}})
	if carl.HP != 20 {
		t.Fatalf("expected one reflected hit, got %d HP", carl.HP)
	}
}

func TestAIPetrification(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 20, Enemy: true}}
	b, p := missileBattle(a)
	*p = *party()[0]
	a.Traits[83], a.aiTarget, p.Saves[1] = true, p, 21
	b.specialAttack(a)
	d, inventory, effects := p.dosFiles(0, [7]int{})
	back, err := dosActor(d, inventory, effects)
	if err != nil || d[0x10c] != 7 || !back.Stoned || back.Dead || back.HP != 0 || b.validSpellTarget(back, back, 3) {
		t.Fatal("petrification must survive a DOS round trip and resist ordinary healing", err)
	}
}
