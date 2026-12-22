package engine

import (
	"bytes"
	"image"
	"testing"
)

func TestPictures(t *testing.T) {
	for _, tc := range []struct {
		kind                   string
		block, id, frame, w, h int
	}{
		{"title", 0, 1, 0, 320, 200},
		{"title", 0, 2, 0, 320, 200},
		{"cpic", 1, 2, 0, 24, 24},
		{"pic", 1, 1, 3, 88, 88},
	} {
		img := picture(tc.kind, tc.block, tc.id, tc.frame)
		if img == nil || img.Bounds() != image.Rect(0, 0, tc.w, tc.h) {
			t.Fatalf("missing or wrong dimensions for %+v", tc)
		}
	}
	if picture("title", 0, 99, 0) != nil || picture("title", 0, 1, 1) != nil || picture("pic", 1, 1, 4) != nil {
		t.Fatal("expected nil for missing record or invalid frame")
	}
	// Compare the third frame against the raw delta and the first frame,
	// not the intervening frame. Two pixels per byte, left pixel first.
	data := library.Record("pic", 1, 1)
	img := picture("pic", 1, 1, 2).(*image.Paletted)
	const size = 88 * 88 / 2
	for i := 0; i < size; i++ {
		want := data[22+i] ^ data[22+2*(21+size)+i]
		if img.Pix[2*i] != want>>4 || img.Pix[2*i+1] != want&15 {
			t.Fatalf("wrong delta or pixel order at byte %d", i)
		}
	}
}

func TestViewDirections(t *testing.T) {
	geo := make([]byte, 1026)
	g := &game{}
	g.Geo, g.Walls = geo, [3]int{1, 3, 5}
	g.Mem[block], g.Mem[0x49fd] = 1, 11
	empty := g.view(7, 8, 0).(*image.Paletted)
	if empty.Bounds() != image.Rect(0, 0, 88, 88) {
		t.Fatal("wrong viewport dimensions")
	}
	for y, want := range map[int]byte{42: 11, 43: 15, 44: 7, 45: 7, 46: 6} {
		if empty.ColorIndexAt(0, y) != want {
			t.Errorf("wrong background at row %d", y)
		}
	}
	var front []byte
	for dir, value := range []byte{0x10, 1, 0x10, 1} {
		i := 2 + 8*16 + 7 + 256*(dir/2)
		geo[i] = value
		img := g.view(7, 8, dir).(*image.Paletted)
		geo[i] = 0
		if bytes.Equal(empty.Pix, img.Pix) || bytes.Contains(img.Pix, []byte{13}) {
			t.Fatalf("missing wall or visible mask, direction %d", dir)
		}
		if front != nil && !bytes.Equal(front, img.Pix) {
			t.Fatalf("wall changed after rotation, direction %d", dir)
		}
		front = img.Pix
	}
	geo[514+8*16+7] = 0x80
	g.Mem[0x49fe], g.Mem[0xc05f], g.Mem[0xc059] = 10, 8, 6
	indoor := g.view(7, 8, 0).(*image.Paletted)
	for y, want := range map[int]byte{42: 12, 43: 0, 44: 8, 46: 1} {
		if indoor.ColorIndexAt(0, y) != want {
			t.Errorf("wrong interior background at row %d", y)
		}
	}
}

func TestMultiSetWallBanks(t *testing.T) {
	art := loadWallArt(3, [3]int{0, 65535, 65535})
	for k := 0; k < 3; k++ {
		bank := library.Record("8x8d", 3, 101+k)
		if len(bank) < 49 || !bytes.Equal(art.tiles[46+70*k], bank[17:49]) {
			t.Fatalf("wrong tile bank for slot %d", k+1)
		}
	}
}
