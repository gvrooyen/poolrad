package engine

import (
	"math/rand"
	"testing"

	"pool/internal/combat"
	"pool/internal/model"
)

func missileBattle(a *Actor) (*Battle, *Actor) {
	target := &Actor{Character: model.Character{X: 3, Enemy: !a.Enemy, HP: 100, AC: 10}}
	b := &Battle{Actors: []*Actor{a, target}, rng: rand.New(rand.NewSource(1))}
	for y := range b.field {
		for x := range b.field[y] {
			b.field[y][x] = combat.Floor
		}
	}
	return b, target
}

func TestMissileBow(t *testing.T) {
	a := party()[0]
	b, m := missileBattle(a)
	if b.canShoot(a, m) || a.weaponName() != "Long Sword +1" {
		t.Fatal("expected a melee weapon")
	}
	if err := a.Ready(1); err != nil {
		t.Fatal(err)
	}
	if b.shoot(a, m) || a.weaponName() != "Short Bow +1" {
		t.Fatal("bow needs readied arrows")
	}
	if err := a.Ready(0); err != nil {
		t.Fatal(err)
	}
	m.X, m.Y = 10, 10 // exactly 15 squares
	if !b.canShoot(a, m) {
		t.Fatal("short bow should reach 15 squares")
	}
	m.X++
	if b.shoot(a, m) {
		t.Fatal("shot out of range")
	}
	m.X--
	b.field[5][5] = 0
	if b.shoot(a, m) {
		t.Fatal("shot through a wall")
	}
	b.field[5][5] = combat.Floor
	foe := &Actor{Character: model.Character{X: 1, Y: 1, Enemy: true, HP: 1}}
	b.Actors = append(b.Actors, foe)
	if b.shoot(a, m) || b.shoot(a, foe) || a.Items[0][0x39] != 40 {
		t.Fatal("adjacent enemy should prevent firing")
	}
	foe.HP = 0
	m.AC = -30
	if !b.shoot(a, m) || m.HP != 100 || a.Items[0].Name() != "38 Arrows +1" {
		t.Fatal("two misses should spend two arrows")
	}
	a.Items[0][0x39] = 1
	m.AC = 20
	if !b.shoot(a, m) || m.HP > 97 || m.HP < 92 || b.canShoot(a, m) || len(a.Items) != 9 || a.THAC0 != 12 || a.Bonus[0] != 1 {
		t.Fatalf("last magic arrow: hp=%d, THAC0=%d bonus=%d", m.HP, a.THAC0, a.Bonus[0])
	}
}

func TestMissileBands(t *testing.T) {
	a, m := &Actor{Character: model.Character{THAC0: 14}}, &Actor{Character: model.Character{AC: 5}}
	for d, need := range map[int]int{5: 9, 6: 11, 10: 11, 11: 14} {
		s := missileShot{reach: 15, distance: d}
		if s.hit(a, m, need-1) || !s.hit(a, m, need) {
			t.Errorf("distance %d should need %d", d, need)
		}
	}
	s := missileShot{reach: 15, distance: 3}
	m.Guarding = true
	if s.hit(a, m, 10) || !s.hit(a, m, 11) {
		t.Fatal("guard modifier")
	}
	m.AC = 30
	if s.hit(a, m, 1) {
		t.Fatal("natural one hit")
	}
	m.AC = -30
	if !s.hit(a, m, 20) {
		t.Fatal("natural twenty missed")
	}
}

func TestMissileThrow(t *testing.T) {
	a := party()[4]
	if err := a.Ready(0); err != nil {
		t.Fatal(err)
	}
	b, m := missileBattle(a)
	if !b.shoot(a, m) || a.weaponName() != "149 Darts" {
		t.Fatal("expected three darts per round")
	}
	a.Items[0][0x39] = 2
	if !b.shoot(a, m) || a.weaponName() != "Unarmed" || a.Sides[0] != 2 {
		t.Fatal("last darts should leave mage unarmed")
	}
	a.Items = []model.Item{{0x2e: 2, 0x34: 1}}
	b.Actors = append(b.Actors, &Actor{Character: model.Character{X: 1, Enemy: true, HP: 1}})
	if s, ok := b.missile(a, m); !ok || s.projectile != 3 || !b.shoot(a, m) || len(a.Items) != 0 {
		t.Fatal("single hand axe can be thrown past an adjacent enemy")
	}
}

func TestMissileQuarrelsAndSling(t *testing.T) {
	a := &Actor{Character: model.Character{HP: 10, Sides: [2]int{4}, Dice: [2]int{1}, Items: []model.Item{
		{0x2e: 46, 0x34: 1}, {0x2e: 73, 0x34: 1, 0x39: 5},
	}}}
	b, m := missileBattle(a)
	if b.shoot(a, m) {
		t.Fatal("crossbow fired arrows")
	}
	a.Items[1][0x2e] = 28
	if !b.shoot(a, m) || a.Items[1][0x39] != 4 {
		t.Fatal("expected one quarrel per round")
	}
	a.Items = []model.Item{{0x2e: 47, 0x34: 1}}
	if s, ok := b.missile(a, m); !ok || s.projectile != 8 || !b.shoot(a, m) || len(a.Items) != 1 {
		t.Fatal("sling should not consume ammunition")
	}
}
