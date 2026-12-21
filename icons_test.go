package main

import (
	"image"
	"testing"
)

func TestHeroIcons(t *testing.T) {
	if heroIcon(-1) != nil || heroIcon(6) != nil {
		t.Fatal("expected nil outside party")
	}
	for slot, parts := range [][2]int{{0, 24}, {5, 17}, {0, 4}, {9, 7}, {6, 28}, {6, 30}} {
		icon, ok := heroIcon(slot).(*image.Paletted)
		if !ok || icon.Bounds() != image.Rect(0, 0, 24, 24) {
			t.Fatalf("invalid icon for slot %d", slot)
		}
		head := picture("chead", 0, 64+parts[0], 0).(*image.Paletted)
		body := picture("cbody", 0, 64+parts[1], 0).(*image.Paletted)
		for i, c := range body.Pix {
			if i < len(head.Pix) {
				c |= head.Pix[i]
			}
			if icon.Pix[i] != c {
				t.Fatalf("slot %d pixel %d: got %d, want %d", slot, i, icon.Pix[i], c)
			}
		}
		_, _, _, alpha := icon.Palette[0].RGBA()
		_, _, _, black := body.Palette[0].RGBA()
		if alpha != 0 || black != 65535 {
			t.Fatal("only icon backgrounds should be transparent")
		}
	}
}

func TestSmallIconColours(t *testing.T) {
	ch := make([]byte, 0xc7)
	ch[0xc0] = 1
	copy(ch[0xc1:], []byte{0x29, 0x91, 0x43, 0x5e, 0xe6, 0xf7})
	icon := characterIcon(ch).(*image.Paletted)
	for p, want := range map[image.Point]byte{{10, 5}: 14, {13, 6}: 5, {8, 10}: 9, {10, 10}: 9, {11, 10}: 2, {8, 22}: 8} {
		if got := icon.ColorIndexAt(p.X, p.Y); got != want {
			t.Errorf("%v: got %d, want %d", p, got, want)
		}
	}
}
