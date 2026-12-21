package main

import (
	"fmt"
	"image"
	"image/color"
	"os"
)

// heroIcon returns the ready pose in the original save-B party order.
func heroIcon(slot int) image.Image {
	return heroPose(slot, false)
}
func heroPose(slot int, action bool) image.Image {
	if slot < 0 || slot >= 6 {
		return nil
	}
	ch, err := os.ReadFile(fmt.Sprintf("chrdatb%d.sav", slot+1))
	if err != nil || len(ch) < 0xc7 {
		return nil
	}
	if action {
		ch[0xbd] += 128
		ch[0xbe] += 128
	}
	return characterIcon(ch)
}

// Combat icons (rendering.md §6, FUN_45c5_0482): combine the raw indices
// before applying the character's six pairs of foreground colours.
func characterIcon(ch []byte) image.Image {
	offset := 0
	if ch[0xc0] == 2 {
		offset = 0x40
	}
	head, _ := picture("chead", 0, offset+int(ch[0xbd]), 0).(*image.Paletted)
	body, _ := picture("cbody", 0, offset+int(ch[0xbe]), 0).(*image.Paletted)
	if head == nil || body == nil || body.Rect != image.Rect(0, 0, 24, 24) || head.Rect.Dx() != 24 || head.Rect.Dy() > 24 {
		return nil
	}
	for i, pixel := range head.Pix {
		body.Pix[i] |= pixel
	}
	var remap = [16]byte{5: 5, 8: 8, 13: 13}
	for i, c := range [...]int{1, 2, 3, 4, 6, 7} {
		pair := ch[0xc1+i]
		remap[c], remap[c+8] = pair&15, pair>>4
	}
	for i, pixel := range body.Pix {
		body.Pix[i] = remap[pixel]
	}
	body.Palette = append(color.Palette(nil), body.Palette...)
	body.Palette[0] = color.Transparent
	return body
}
