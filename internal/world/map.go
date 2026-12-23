// Package world interprets dungeon edges and overland travel on the original maps.
package world

// Wall returns the artwork index and passage code (0 blocked, 1 open, 2–3 locked).
// GEO packs two wall faces per byte and all four passage codes into one byte.
func Wall(geo []byte, x, y, d int) (int, int) {
	if len(geo) < 1026 {
		return 0, 1
	}
	i := 2 + 16*(y&15) + (x & 15)
	w := int(geo[i+256*(d/2)] >> ((1 - d%2) * 4) & 15)
	if w == 0 {
		return 0, 1
	}
	return w, int(geo[i+768] >> (d * 2) & 3)
}

func Ahead(x, y, d int) (int, int) { return x + [4]int{0, 1, 0, -1}[d], y + [4]int{-1, 0, 1, 0}[d] }

// Unlock changes both faces of a door, including doors across a map seam.
func Unlock(geo []byte, x, y, d int) {
	nx, ny := Ahead(x, y, d)
	for _, side := range []int{d, d ^ 2} {
		i := 770 + (y&15)*16 + (x & 15)
		geo[i] = geo[i]&^(3<<(2*side)) | 1<<(2*side)
		x, y = nx, ny
	}
}
