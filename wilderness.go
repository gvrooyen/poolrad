package main

import (
	_ "embed"
	"image"
)

// The supplied edition stores the map among its constant data, not in GEO.
// Extracted once at offset 0xad92, 44 columns by 36 rows, one tile per byte.
//
//go:embed wilderness.map
var terrain []byte

func (g *game) outside() bool { return g.Area >= 25 && g.Area <= 27 && g.Mem[0x49e6] == 0 }
func (g *game) travel() {
	x, y, d := g.position()
	x, y = ahead(x, y, d)
	x = min(15, max(0, x))
	y = min(35, max(0, y))
	t := terrain[y*44+x+(g.Area-25)*13]
	switch t {
	case 0x4e, 0x7e, 0x7f, 0x80, 0x82, 0x83, 0x84, 0xa8, 0xa9, 0xaa, 0xab, 0xac, 0xae, 0xaf, 0xb0, 0xb1, 0xb2, 0xb3, 0xbc, 0xdd, 0xde, 0xe1, 0xe2, 0xe3, 0xe4, 0xe5, 0xe6, 0xe7, 0xe8, 0xe9, 0xf5:
		return
	case 0x66, 0x67, 0x68, 0x69, 0x6a, 0x6b, 0x6c, 0x72:
		if g.Mem[0x4aa2] == 0 {
			g.text = "The river's stench drives you back."
			return
		}
	}
	g.Mem[0x49c3] = uint16(x)
	g.Mem[0x49c4] = uint16(y)
	g.clearArt()
}

func (g *game) landscape() image.Image {
	m := &g.Mem
	x, y, _ := g.position()
	x += (g.Area - 25) * 13
	left, top := max(0, min(39, x-2)), max(0, min(31, y-2))
	scene := canvas{image.NewRGBA(image.Rect(0, 0, 120, 120))}
	for j := range 5 {
		for i := range 5 {
			u, v := left+i, top+j
			id := int(terrain[v*44+u])
			switch {
			case u == 12 && v == 31 && m[0x4a8c] != 255:
				id = 2
			case u == 25 && v == 11 && (m[0x4ad2] != 0 || m[0x4a7c]&8 != 0 || m[0x4a9f] == 0):
				id = 1
			case u == 32 && v == 15 && m[0x4aa0]&2 == 0:
				id = 165
			case u == 33 && v == 23:
				id = 157
			case u == 37 && v == 8 && m[0x4aa0]&1 == 0:
				id = 147
			case u == 19 && v == 16 && m[0x4ab3] > 253:
				id = 247
			case u == 25 && v == 27 && m[0x4ab3] > 253:
				id = 256
			}
			scene.blit(picture("sqrpaci", 0, 1+(id-1)/128, (id-1)%128), i*24, j*24, 24, 24)
			if u == x && v == y {
				scene.blit(picture("icon", 0, 0, 0), i*24, j*24, 24, 24)
			}
		}
	}
	return scene.RGBA
}
