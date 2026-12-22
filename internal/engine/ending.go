package engine

import (
	"encoding/binary"
	"image"

	"pool/internal/graphics"
)

type endingScene struct {
	image *image.RGBA
	delay int
}

// PROGRAM 8 plays the dragon sequence. The tower script still owns the
// journey home and the clerk decides when the commission is closed.
func (g *game) finale() {
	c := canvas{image.NewRGBA(image.Rect(0, 0, 120, 120))}
	g.ending = &endingScene{image: c.RGBA}
	defer func() { g.ending = nil; g.text = "" }()
	draw := func(id, frame, x, y int) {
		img := picture("final", 5, id, frame)
		if img != nil {
			c.blit(img, x, y, img.Bounds().Dx(), img.Bounds().Dy())
		}
	}
	animate := func(id, y, cycles int) {
		data := library.Record("final", 5, id)
		if len(data) == 0 {
			return
		}
		for range cycles {
			rest := data[1:]
			for frame := 0; frame < int(data[0]) && len(rest) >= 4; frame++ {
				g.ending.delay = 55 * (g.speed + 3) * int(binary.LittleEndian.Uint32(rest))
				draw(id, frame, 16, y)
				if g.key("ending") == "enter" {
					return
				}
				_, _, _, rest = graphics.Block(rest[4:])
			}
		}
	}
	cycles := max(1, (10-g.speed)*5/2)
	g.text = "Mortally wounded, the dragon roars!\nThe spirit of Tyranthraxus flares up\nfrom the dragon's body."
	draw(1, 0, 0, 0)
	animate(2, 32, cycles)
	draw(3, 0, 0, 0)
	for i, pt := range []image.Point{{0, 88}, {104, 72}, {0, 72}} {
		if i+1 < len(g.Party) {
			draw(4+i, 0, pt.X, pt.Y)
		}
	}
	g.text = "\"Fools, you have but slain the body\nI possessed. I cannot be defeated!\"\nWith the power of the pool of radiance\nwhich I moved here, to my lair,\nI will still rule, by possessing one\nof you!\""
	animate(7, 0, cycles)
	g.text = "\"No Lord Bane! I can still rule here!\nI have not failed. Do not call me back\nthrough the pool!\"\nNoooo..."
	animate(8, 0, 1)
	g.pause()
}
