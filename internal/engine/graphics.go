package engine

import (
	"encoding/binary"
	"image"
	"image/color"
)

var egaPalette = color.Palette{
	color.RGBA{0, 0, 0, 255}, color.RGBA{0, 0, 170, 255},
	color.RGBA{0, 170, 0, 255}, color.RGBA{0, 170, 170, 255},
	color.RGBA{170, 0, 0, 255}, color.RGBA{170, 0, 170, 255},
	color.RGBA{170, 85, 0, 255}, color.RGBA{170, 170, 170, 255},
	color.RGBA{85, 85, 85, 255}, color.RGBA{85, 85, 255, 255},
	color.RGBA{85, 255, 85, 255}, color.RGBA{85, 255, 255, 255},
	color.RGBA{255, 85, 85, 255}, color.RGBA{255, 85, 255, 255},
	color.RGBA{255, 255, 85, 255}, color.RGBA{255, 255, 255, 255},
}

// imageBlock splits off a complete packed EGA image block (graphics.md,
// FUN_1464_0111). Width is stored in cells; height is already in pixels.
func imageBlock(data []byte) (w, h int, pixels, rest []byte) {
	if len(data) < 17 {
		return
	}
	h = int(binary.LittleEndian.Uint16(data))
	w = 8 * int(binary.LittleEndian.Uint16(data[2:]))
	n := int64(w/2) * int64(h) * int64(data[8])
	if n == 0 || n > int64(len(data)-17) {
		return 0, 0, nil, nil
	}
	return w, h, data[17 : 17+n], data[17+n:]
}

// Only advance visible PIC records. SPRIT frames encode distance, not time.
func (g *game) pictureTimer() (frames, milliseconds int) {
	if g.pic == 255 || g.head != 255 || g.sheet != nil || g.fight != nil || g.sprite != 0 && g.read(0x6dc1) != 0 {
		return 0, -1
	}
	d := library.Record("pic", g.disk(), g.pic)
	if len(d) < 5 || d[0] < 2 {
		return 0, -1
	}
	frames, d = int(d[0]), d[1:]
	for i := 0; len(d) >= 4; i++ {
		if i == g.picFrame {
			return frames, max(1, int(binary.LittleEndian.Uint32(d))) * 100
		}
		_, _, _, d = imageBlock(d[4:])
	}
	return 0, -1
}

// picture returns a zero-based PIC frame or static record sub-image.
func picture(kind string, block, id, frame int) image.Image {
	data := library.Record(kind, block, id)
	animated := kind == "pic" || kind == "sprit" || kind == "final" && (id == 2 || id == 7 || id == 8)
	if frame < 0 || len(data) == 0 {
		return nil
	}
	if animated {
		if frame >= int(data[0]) {
			return nil
		}
		data = data[1:]
	}
	var base []byte
	for i := 0; ; i++ {
		if animated {
			if len(data) < 4 {
				return nil
			}
			data = data[4:] // delay in tenths of a second
		}
		w, h, pixels, rest := imageBlock(data)
		if pixels == nil {
			return nil
		}
		size := w * h / 2
		if !animated {
			if frame >= len(pixels)/size {
				return nil
			}
			pixels = pixels[frame*size:]
		} else if i < frame {
			if i == 0 && kind != "sprit" {
				base = pixels[:size]
			}
			data = rest
			continue
		}
		if base != nil && len(base) != size {
			return nil
		}
		out := image.NewPaletted(image.Rect(0, 0, w, h), egaPalette)
		for j, b := range pixels[:size] {
			if base != nil {
				b ^= base[j] // FUN_5523_00a2: always relative to frame zero
			}
			out.Pix[2*j], out.Pix[2*j+1] = b>>4, b&15
		}
		return out
	}
}

type wallArt struct {
	faces [15][156]byte
	tiles [256][]byte
}

// maps-and-view.md, Tile bank (FUN_55a0_0e08). Multi-set records already
// number their tiles relative to the first slot they occupy.
func loadWallArt(block int, walls [3]int) *wallArt {
	art := new(wallArt)
	bank := func(file, id, start, count int) {
		w, h, pixels, _ := imageBlock(library.Record("8x8d", file, id))
		if w != 8 || h != 8 {
			return
		}
		for i := 0; i < count && len(pixels) >= 32; i++ {
			art.tiles[start+i], pixels = pixels[:32], pixels[32:]
		}
	}
	bank(1, 203, 1, 45)
	for slot := 0; slot < len(walls); {
		id := walls[slot]
		defs := library.Record("walldef", block, id)
		sets := len(defs) / 780
		if sets == 0 {
			slot++
			continue
		}
		for k := 0; k < sets && slot+k < len(walls); k++ {
			tileID := id
			if sets > 1 {
				if tileID == 0 {
					tileID = 10
				}
				tileID = tileID*10 + k + 1
			}
			bank(block, tileID, 46+70*(slot+k), 70)
			for i, tile := range defs[k*780 : (k+1)*780] {
				if tile >= 45 {
					tile += byte(70 * slot)
				}
				art.faces[5*(slot+k)+i/156][i%156] = tile
			}
		}
		slot += sets
	}
	return art
}

// Piece layout in each 156-byte face, FUN_55a0_0211.
var wallPieces = [...]struct{ start, w, h, col, row int }{
	{0, 1, 2, 5, 4}, {2, 1, 4, 4, 3}, {6, 1, 4, 6, 3},
	{10, 3, 4, 4, 3}, {22, 2, 8, 2, 1}, {38, 2, 8, 7, 1},
	{54, 7, 8, 2, 1}, {110, 2, 11, 0, 0}, {132, 2, 11, 9, 0},
	{154, 1, 2, 5, 4},
}

func (art *wallArt) piece(dst *image.Paletted, kind, wall, offset int) {
	if wall == 0 {
		return
	}
	p := wallPieces[kind]
	for i, id := range art.faces[wall-1][p.start : p.start+p.w*p.h] {
		col := p.col + offset + i%p.w
		if col < 0 || col > 10 || id == 0 {
			continue
		}
		origin := dst.PixOffset(col*8, (p.row+i/p.w)*8)
		for j, b := range art.tiles[id] {
			at := origin + j/4*dst.Stride + j%4*2
			if b>>4 != 13 {
				dst.Pix[at] = b >> 4
			}
			if b&15 != 13 {
				dst.Pix[at+1] = b & 15
			}
		}
	}
}

// The event bit under the party selects the alternate ceiling colour.
func (g *game) view(x, y, f int) image.Image {
	if len(g.Geo) < 770 {
		return nil
	}
	art := loadWallArt(g.disk(), g.Walls)
	alt := g.Geo[514+16*(y&15)+(x&15)] >> 7
	sky := [...]byte{0, 15, 12, 11, 13, 10, 9, 14}[g.Mem[0x49fd+int(alt)]&7]
	line, band, ground := byte(15), byte(7), byte(6)
	switch g.Mem[0xc05f] {
	case 8:
		line, band = 0, 8
	case 0x41:
		line = 0
	}
	switch g.Mem[0xc059] {
	case 11:
		ground = 8
	case 6:
		ground = 1
	}
	dst := image.NewPaletted(image.Rect(0, 0, 88, 88), egaPalette)
	for i := range dst.Pix {
		switch row := i / dst.Stride; {
		case row < 43:
			dst.Pix[i] = sky
		case row == 43:
			dst.Pix[i] = line
		case row < 46:
			dst.Pix[i] = band
		default:
			dst.Pix[i] = ground
		}
	}
	wrap := func(v int) int {
		if v < 0 {
			return 15
		}
		if v > 15 {
			return 0
		}
		return v
	}
	wall := func(p image.Point, dir int) int {
		if (g.Area == 0 || g.Area == 10) && !p.In(image.Rect(0, 0, 16, 16)) {
			return 0
		}
		b := g.Geo[2+wrap(p.Y)*16+wrap(p.X)+256*(dir/2)]
		if dir%2 == 0 {
			return int(b >> 4)
		}
		return int(b & 15)
	}
	// FUN_55a0_05fd: walk both halves of each depth, farthest first.
	vectors := [...]image.Point{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}
	pos := image.Pt(x, y)
	sides := [2]int{(f + 3) % 4, (f + 1) % 4}
	far := pos.Add(vectors[f].Mul(2))
	for i, dir := range sides {
		sign, step := 2*i-1, vectors[dir]
		prev := 0
		for k := 0; k <= 3; k++ {
			p := far.Add(step.Mul(k))
			w := wall(p, f)
			if !p.In(image.Rect(0, 0, 16, 16)) && wall(p, sides[1-i]) == 0 {
				prev = 0
			}
			if prev != 0 && (w != 0 || wall(p.Sub(step), dir) != 0) {
				art.piece(dst, 9, prev, sign*(2*k-1))
			}
			art.piece(dst, 0, w, sign*2*k)
			prev = w
		}
	}
	for i, dir := range sides {
		for k := 0; k <= 2; k++ {
			offset := 0
			if k > 0 {
				offset = (2*i - 1) * (2*k + 1)
			}
			art.piece(dst, 1+i, wall(far.Add(vectors[dir].Mul(k)), dir), offset)
		}
	}
	for depth := 1; depth >= 0; depth-- {
		center := pos.Add(vectors[f].Mul(depth))
		kind := 6 - 3*depth
		for i, dir := range sides {
			for k := depth + 1; k >= 0; k-- {
				p := center.Add(vectors[dir].Mul(k))
				offset := (2*i - 1) * k * wallPieces[kind].w
				art.piece(dst, kind, wall(p, f), offset)
				art.piece(dst, kind+1+i, wall(p, dir), offset)
			}
		}
	}
	return dst
}
