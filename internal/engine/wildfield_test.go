package engine

import (
	"math/rand"
	"testing"

	"pool/internal/combat"
)

// Intn uses the high 31 bits of Int63. Unscripted rolls miss on d100,
// d20 and d255, leaving the rest of the field clear.
type wildDice struct {
	rand.Source
	rolls map[int]int64
	n     int
}

func (s *wildDice) Int63() int64 {
	s.n++
	if r, ok := s.rolls[s.n]; ok {
		return (r - 1) << 32
	}
	return 99 << 32
}

func TestWildRiver(t *testing.T) {
	// Area 27 (7,17) is tile 0xb9. Five ones put the river at column 26.
	for _, forced := range []bool{false, true} {
		dice := &wildDice{rolls: map[int]int64{1: 75, 2: 1, 3: 1, 4: 1, 5: 1, 6: 1}}
		ford := 0
		if forced {
			dice.rolls[31] = 9 // No natural fords in 24 rows: 16 - d9.
			ford = 7
		} else {
			dice.rolls[7] = 1
		}
		g := game{rng: rand.New(dice)}
		g.Area = 27
		g.Mem[0x49c3], g.Mem[0x49c4] = 7, 17
		var f combat.Field
		g.wildField(&f)
		for y := range 24 {
			left := byte(0x32)
			if y == ford || y == ford+1 {
				left = 0x34
			}
			if f[y][26+y] != left || f[y+(27+y)/50][(27+y)%50] != left+1 {
				t.Fatalf("forced=%v: wrong banks at row %d", forced, y)
			}
		}
	}
}

func TestWildAridReward(t *testing.T) {
	// Area 26 (5,18) is tile 0x6d. Even with no trees, all 1200
	// eligible cells roll before scatter starts at the top of column 0.
	dice := &wildDice{rolls: map[int]int64{2: 1, 3: 3, 1203: 15, 1204: 4}}
	g := game{rng: rand.New(dice)}
	g.Area = 26
	g.Mem[0x49c3], g.Mem[0x49c4], g.Mem[0x4ab3] = 5, 18, 254
	var f combat.Field
	g.wildField(&f)
	if f[0][0] != 0x41 || f[1][0] != 0x40 || dice.n != 2452 {
		t.Fatalf("expected tall cactus and 2452 rolls, got %x/%x and %d", f[0][0], f[1][0], dice.n)
	}
	dice.n = 0
	g.Mem[0x4ab3] = 255
	g.wildField(&f)
	if f[0][0] != 0x21 || f[1][0] != 0x25 {
		t.Fatalf("expected tree after reward, got %x/%x", f[0][0], f[1][0])
	}
}

func TestWildSwampForest(t *testing.T) {
	// Tile 0x3a: forest chance, swamp size override after d10 and d2.
	dice := &wildDice{rolls: map[int]int64{2: 7, 3: 9, 4: 2, 5: 1, 1204: 51, 1205: 10, 1206: 56, 1207: 4}}
	g := game{rng: rand.New(dice)}
	g.Area = 27
	g.Mem[0x49c3], g.Mem[0x49c4] = 10, 6
	var f combat.Field
	g.wildField(&f)
	for y, want := range []byte{0x23, 0x27, 0x3c, 0x31, 0x17} {
		if f[y][0] != want {
			t.Errorf("row %d: got %x, want %x", y, f[y][0], want)
		}
	}
}
