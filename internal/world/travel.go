package world

// The three wilderness areas overlap by three columns on a single 44×36 map.
func OverlandX(area, x int) int { return x + (area-25)*13 }

func Terrain(tiles []byte, area, x, y int) byte { return tiles[y*44+OverlandX(area, x)] }

type Passage int

const (
	Open Passage = iota
	Blocked
	PoisonedRiver
)

func Travel(tiles []byte, area, x, y, d int, riverClean bool) (int, int, Passage) {
	x, y = Ahead(x, y, d)
	x = min(15, max(0, x))
	y = min(35, max(0, y))
	t := Terrain(tiles, area, x, y)
	switch t {
	case 0x4e, 0x7e, 0x7f, 0x80, 0x82, 0x83, 0x84, 0xa8, 0xa9, 0xaa, 0xab, 0xac, 0xae, 0xaf,
		0xb0, 0xb1, 0xb2, 0xb3, 0xbc, 0xdd, 0xde, 0xe1, 0xe2, 0xe3,
		0xe4, 0xe5, 0xe6, 0xe7, 0xe8, 0xe9, 0xf5:
		return x, y, Blocked
	case 0x66, 0x67, 0x68, 0x69, 0x6a, 0x6b, 0x6c, 0x72:
		if !riverClean {
			return x, y, PoisonedRiver
		}
	}
	return x, y, Open
}
