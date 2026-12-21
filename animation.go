package main

import (
	"image"
	"image/color"
	"slices"
)

// Positions use thirds of a tile, the DOS projectile step (eight pixels).
type combatPose struct {
	action *Actor
	fallen *Actor
	point  image.Point
	sprite image.Image
}

func orient(img image.Image, mirror bool) image.Image {
	p, ok := img.(*image.Paletted)
	if !ok {
		return img
	}
	p.Palette = append(color.Palette(nil), p.Palette...)
	p.Palette[0] = color.Transparent
	if mirror {
		for y := range p.Rect.Dy() {
			slices.Reverse(p.Pix[y*p.Stride : y*p.Stride+p.Rect.Dx()])
		}
	}
	return p
}

func combatSprite(id, frame, dir int) image.Image {
	mirror := frame%4 == 1 || frame%4 == 2
	if id == 0 {
		id = [8]int{0, 1, 2, 129, 128, 129, 130, 1}[dir]
		mirror = dir == 5 || dir == 7
	} else if frame%4 >= 2 {
		id += 128
	}
	return orient(picture("comspr", 0, id, 0), mirror)
}

func bearing(dx, dy int) int {
	if absInt(dx) > 2*absInt(dy) {
		dy = 0
	} else if absInt(dy) > 2*absInt(dx) {
		dx = 0
	}
	return [3][3]int{{7, 0, 1}, {6, 0, 2}, {5, 4, 3}}[1+max(-1, min(1, dy))][1+max(-1, min(1, dx))]
}

func (b *Battle) animate(a, t *Actor, projectile int) {
	dx, dy := t.X-a.X, t.Y-a.Y
	if a != t {
		a.facing = bearing(dx, dy)
		if a.Enemy != t.Enemy && t.Sleeping == 0 {
			t.facing = (a.facing + 4) % 8
		}
	}
	if b.show == nil {
		return
	}
	b.pose = combatPose{action: a}
	b.show("swing")
	if projectile >= 0 {
		if projectile == 0 {
			playSound(6)
		} else if projectile != 5 {
			playSound(12)
		}
		n := 3 * max(absInt(dx), absInt(dy))
		for i := 1; i <= n; i++ {
			b.pose.point = image.Pt((3*(a.X*n+i*dx)+n/2)/n, (3*(a.Y*n+i*dy)+n/2)/n)
			b.pose.sprite = combatSprite(projectile, i-1, a.facing)
			b.show("flight")
		}
	}
	b.pose = combatPose{}
}

func (b *Battle) effect(t *Actor, id int) {
	if b.show == nil {
		return
	}
	b.pose.point = image.Pt(t.X*3, t.Y*3)
	if id == 11 {
		b.pose.fallen = t
		playSound(5)
	}
	for frame := range 4 {
		b.pose.sprite = combatSprite(id, frame, 0)
		if id == 11 {
			b.show("fall")
			break
		}
		b.show("effect")
	}
	b.pose = combatPose{}
}
