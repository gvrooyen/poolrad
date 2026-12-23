package engine

import (
	"encoding/binary"

	"pool/internal/model"
)

// TREASURE generates items before COMBAT builds the field, even on defeat.
func (g *game) randomTreasure(n int) {
	loot := make([]model.Item, n)
	var kind byte
	for i := range n {
		switch r := g.dice(1, 100); {
		case r <= 60:
			switch v := g.dice(1, 100); {
			case v == 45:
				kind = 59
			case v == 48 || v == 49:
				// DOS leaves the previous type in the local variable.
			case v <= 59:
				kind = byte(v)
			case v <= 90:
				kind = [...]byte{36, 36, 36, 36, 35, 35, 35, 34, 37, 38}[g.rng.Intn(10)]
			case v <= 94:
				kind = 73
			case v <= 97:
				kind = 93
			default:
				kind = 77
			}
		case r <= 85:
			kind = 61
		case r <= 92:
			kind = 62
		case r <= 98:
			kind = [...]byte{71, 71, 71, 71, 71, 71, 71, 70, 70, 84, 78, 78, 79, 79, 92, 67}[g.rng.Intn(16)]
		default:
			kind = 69
		}
		loot[n-1-i] = g.randomItem(kind)
	}
	g.stock = append(loot, g.stock...)
}

// Per-unit weights in type order. Random quarrels and arrows weigh 40 each.
var randomWeight = [...]uint16{
	0, 75, 50, 125, 100, 150, 15, 30, 10, 25,
	60, 80, 150, 75, 75, 100, 80, 150, 175, 150,
	50, 20, 40, 100, 125, 80, 60, 80, 40, 50,
	40, 50, 50, 50, 100, 75, 60, 35, 250, 50,
	125, 80, 50, 100, 50, 100, 50, 80, 0, 0,
	150, 100, 200, 250, 400, 300, 400, 350, 450, 50,
	73: 40, 77: 10, 93: 1,
}

func (g *game) randomItem(kind byte) model.Item {
	it := model.Item{46: kind, 53: 6}
	var weight, value uint16
	switch {
	case kind == 0:
		return it
	case kind <= 59 || kind == 73 || kind == 77 || kind == 93:
		plus := byte(1)
		if roll := g.dice(1, 20); roll == 20 {
			plus = 3
		} else if roll >= 15 {
			plus = 2
		}
		if kind == 21 && g.dice(1, 5) == 5 {
			// DOS indexes one word before the Cloak of Elvenkind entry.
			return model.Item{46: 21, 48: 229, 49: 167, 50: 1, 51: 1, 53: 6, 55: 88, 58: 25, 60: 112, 62: 72}
		}
		weight = randomWeight[kind]
		it[49], it[48], it[50] = kind, 161+plus, plus
		switch kind {
		case 9:
			it[57] = 5
		case 28:
			it[57] = 10
		case 50, 51, 52, 53, 54, 55, 56, 57, 58:
			it[47], it[48], it[53] = it[48], [...]byte{49, 49, 50, 48, 48, 48, 48, 48, 48}[kind-50], 4
		case 73:
			it[49], it[57] = 61, 10
		case 77:
			it[49], it[48], it[47], it[50] = 79, 167, [...]byte{221, 222, 220}[plus-1], 2*plus+2
		case 93:
			it[49], it[48], it[47] = 66, 224, it[48]
		}
		price := uint16(2000)
		switch kind {
		case 59:
			price = 2500
		case 28, 73:
			price = 150
		case 53, 54, 77:
			price = 3000
		case 55, 56:
			price = 3500
		case 57:
			price = 4000
		case 58:
			price = 5000
		}
		value = price * uint16(it[50])
	case kind == 61 || kind == 62:
		n := g.dice(1, 3)
		it[49], it[48], it[50], weight = 209, 209+byte(n), 1, 25
		first, count := [3]int{9, 29, 45}, [3]int{13, 7, 11}
		if kind == 62 {
			it[49] = 208
			first, count = [3]int{1, 22, 36}, [3]int{8, 7, 9}
		}
		for i := range n {
			level := g.rng.Intn(3)
			it[60+i] = byte(first[level] + g.rng.Intn(count[level]))
			value += uint16(300 * (level + 1))
		}
	default:
		// DS:0972, indexed by the original word offsets. Zero denotes
		// a blank potion or wand, which still occupies a treasure slot.
		var m int
		switch kind {
		case 71:
			m = [...]int{17, 17, 17, 17, 17, 1, 1, 1, 25, 81, 0}[g.rng.Intn(11)]
		case 70:
			m = 89
			if g.dice(1, 10) > 7 {
				m = 137
			}
		case 84:
			m = 9
		case 78:
			m = [...]int{65, 113, 0}[g.rng.Intn(3)]
		case 79:
			m = 57
		case 92:
			m = 97
		case 67:
			m = 145
		case 69:
			m = [...]int{41, 121, 121, 121, 121, 121, 129, 129, 129, 129}[g.rng.Intn(10)]
		}
		if m == 0 {
			return it
		}
		row := magicTreasure[m]
		for j := range 3 {
			it[47+j], it[60+j] = byte(row[j]), byte(row[5+j])
		}
		it[50], it[51] = 1, 1
		if kind == 92 {
			it[50], it[51] = 2, 2
		}
		weight, value = row[3], row[4]
	}
	binary.LittleEndian.PutUint16(it[55:], weight)
	binary.LittleEndian.PutUint16(it[58:], value)
	return it
}

// Three name words, weight, price and three property bytes.
var magicTreasure = map[int][8]uint16{
	1: {187, 167, 64, 1, 800, 3, 3, 0}, 9: {239, 167, 64, 1, 1100, 1, 82, 0},
	17: {185, 167, 64, 1, 400, 1, 85, 0}, 25: {173, 167, 64, 1, 450, 1, 80, 0},
	41: {238, 167, 66, 1, 5000, 0, 27, 128}, 57: {206, 167, 69, 1, 11000, 30, 88, 0},
	65: {225, 167, 69, 1, 5000, 20, 84, 0}, 81: {0, 111, 182, 1, 10000, 5, 81, 0},
	89: {228, 167, 119, 1, 16000, 20, 87, 0}, 97: {170, 167, 88, 25, 17500, 0, 89, 133},
	113: {242, 167, 69, 1, 5000, 20, 47, 0}, 121: {205, 167, 66, 1, 5000, 0, 61, 129},
	129: {227, 167, 66, 1, 7500, 0, 56, 139}, 137: {186, 167, 73, 150, 25000, 0, 0, 0},
	145: {229, 167, 88, 25, 6000, 0, 72, 134},
}
