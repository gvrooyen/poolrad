// Package graphics decodes packed EGA records without a window or game state.
package graphics

import (
	"encoding/binary"
	"image"
	"image/color"
)

// Palette maps the four-bit pixel indices shared by the artwork and text.
var Palette = color.Palette{
	color.RGBA{0, 0, 0, 255}, color.RGBA{0, 0, 170, 255},
	color.RGBA{0, 170, 0, 255}, color.RGBA{0, 170, 170, 255},
	color.RGBA{170, 0, 0, 255}, color.RGBA{170, 0, 170, 255},
	color.RGBA{170, 85, 0, 255}, color.RGBA{170, 170, 170, 255},
	color.RGBA{85, 85, 85, 255}, color.RGBA{85, 85, 255, 255},
	color.RGBA{85, 255, 85, 255}, color.RGBA{85, 255, 255, 255},
	color.RGBA{255, 85, 85, 255}, color.RGBA{255, 85, 255, 255},
	color.RGBA{255, 255, 85, 255}, color.RGBA{255, 255, 255, 255},
}

// Block splits off one image block, including all its packed sub-images.
// Width is stored in eight-pixel cells; height is already in pixels.
func Block(data []byte) (w, h int, pixels, rest []byte) {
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

// Decode returns a zero-based frame or nil for a missing or malformed image.
// Static records share a header across sub-images. Animated records have a
// delay and a separate header for each frame, even for distance-based sprites.
func Decode(data []byte, kind string, id, frame int) image.Image {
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
		w, h, pixels, rest := Block(data)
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
		out := image.NewPaletted(image.Rect(0, 0, w, h), Palette)
		for j, b := range pixels[:size] {
			if base != nil {
				b ^= base[j] // FUN_5523_00a2: always relative to frame zero
			}
			out.Pix[2*j], out.Pix[2*j+1] = b>>4, b&15
		}
		return out
	}
}
