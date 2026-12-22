package engine

import (
	"image"
	"image/color"
)

type appearance struct {
	Head, Body, IconHead, Weapon, Size int
	Colors                             [6]byte
}

func savedLook(ch []byte) appearance {
	l := appearance{Head: int(ch[0xbb]), Body: int(ch[0xbc]), IconHead: int(ch[0xbd]), Weapon: int(ch[0xbe]), Size: int(ch[0xc0])}
	copy(l.Colors[:], ch[0xc1:])
	return l
}

// Combat icons (rendering.md §6, FUN_45c5_0482): combine the raw indices
// before applying the character's six pairs of foreground colours.
func (l appearance) pose(action bool) image.Image {
	offset := 0
	if l.Size == 2 {
		offset = 0x40
	}
	if action {
		offset += 128
	}
	head, _ := picture("chead", 0, offset+l.IconHead, 0).(*image.Paletted)
	body, _ := picture("cbody", 0, offset+l.Weapon, 0).(*image.Paletted)
	if head == nil || body == nil || body.Rect != image.Rect(0, 0, 24, 24) || head.Rect.Dx() != 24 || head.Rect.Dy() > 24 {
		return nil
	}
	for i, pixel := range head.Pix {
		body.Pix[i] |= pixel
	}
	var remap = [16]byte{5: 5, 8: 8, 13: 13}
	for i, c := range [...]int{1, 2, 3, 4, 6, 7} {
		pair := l.Colors[i]
		remap[c], remap[c+8] = pair&15, pair>>4
	}
	for i, pixel := range body.Pix {
		body.Pix[i] = remap[pixel]
	}
	body.Palette = append(color.Palette(nil), body.Palette...)
	body.Palette[0] = color.Transparent
	return body
}
