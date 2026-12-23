package engine

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"strings"

	"pool/internal/combat"
	"pool/internal/graphics"
	"pool/internal/magic"
	"pool/internal/world"

	xdraw "golang.org/x/image/draw"
)

var (
	night   = graphics.Palette[0]
	magenta = graphics.Palette[13]
	green   = graphics.Palette[10]
	aqua    = graphics.Palette[11]
	red     = graphics.Palette[12]
	gold    = graphics.Palette[14]
	white   = graphics.Palette[15]
)

type canvas struct{ *image.RGBA }

func (c canvas) box(x, y, w, h int, col color.Color) {
	draw.Draw(c, image.Rect(x, y, x+w, y+h), image.NewUniform(col), image.Point{}, draw.Src)
}

// Inclusive coordinates on the DOS 40 by 25 text grid.
func (c canvas) frame(left, top, right, bottom int) {
	corner := picture("8x8d", 1, 202, 20)
	vertical := picture("8x8d", 1, 202, 21)
	horizontal := picture("8x8d", 1, 202, 22)
	for _, x := range []int{left, right} {
		for y := top + 1; y < bottom; y++ {
			c.blit(vertical, x*16, y*16, 16, 16)
		}
	}
	for _, y := range []int{top, bottom} {
		for x := left; x <= right; x++ {
			tile := horizontal
			if x == left || x == right {
				tile = corner
			}
			c.blit(tile, x*16, y*16, 16, 16)
		}
	}
}
func (c canvas) label(x, y int, col color.Color, text string) {
	c.glyphs(x, y+2, 1, col, text)
}

// 8X8D1 #201 uses six-bit screen codes, not ASCII. After Z come
// frame pieces, so use parentheses for the interface's key hints.
func (c canvas) glyphs(x, y, scale int, col color.Color, text string) {
	font := library.Record("8x8d", 1, 201)
	for _, ch := range strings.ToUpper(text) {
		switch {
		case ch >= 'A' && ch <= 'Z':
			ch -= '@'
		case ch == '[':
			ch = '('
		case ch == ']':
			ch = ')'
		case ch == '_':
			ch = '-'
		case ch < ' ' || ch > '@':
			ch = '?'
		}
		for row, bits := range font[ch*8 : ch*8+8] {
			for i := range 8 {
				if bits&(128>>i) != 0 {
					if scale == 1 {
						c.Set(x+i, y+row, col)
					} else {
						c.box(x+i*scale, y+row*scale, scale, scale, col)
					}
				}
			}
		}
		x += 8 * scale
	}
}
func (c canvas) blit(img image.Image, x, y, w, h int) {
	if img != nil {
		xdraw.NearestNeighbor.Scale(c, image.Rect(x, y, x+w, y+h), img, img.Bounds(), draw.Over, nil)
	}
}
func lines(s string, width int) []string {
	var result []string
	for _, p := range strings.Split(s, "\n") {
		line := ""
		for _, word := range strings.Fields(p) {
			if len(line)+len(word)+1 > width && line != "" {
				result = append(result, line)
				line = ""
			}
			if line != "" {
				line += " "
			}
			line += word
		}
		result = append(result, line)
	}
	return result
}
func (g *game) scenery() image.Image {
	if g.outside() && g.pic == 255 && g.sprite == 0 {
		return g.landscape()
	}
	x, y, d := g.position()
	disk := g.disk()
	scene := image.NewRGBA(image.Rect(0, 0, 88, 88))
	c := canvas{scene}
	if g.overhead && g.pic == 255 && g.sprite == 0 {
		g.mapView(c)
		return scene
	}
	c.blit(g.view(x, y, d), 0, 0, 88, 88)
	distance := g.read(0x6dc1)
	if g.pic != 255 && (g.sprite == 0 || distance == 0) {
		if g.head != 255 {
			h, b := picture("head", disk, g.head, 0), picture("body", disk, g.pic, 0)
			if h != nil && b != nil {
				c.blit(h, 0, 0, 88, 40)
				c.blit(b, 0, 40, 88, 48)
				return scene
			}
		}
		if p := picture("pic", disk, g.pic, g.picFrame); p != nil {
			c.blit(p, 0, 0, 88, 88)
			return scene
		}
	}
	if g.sprite != 0 {
		if p, ok := picture("sprit", disk, g.sprite, distance).(*image.Paletted); ok {
			p.Palette = append(color.Palette(nil), p.Palette...)
			p.Palette[0] = color.Transparent
			p.Palette[13] = color.Black
			w, h := p.Rect.Dx(), p.Rect.Dy()
			c.blit(p, (88-w)/2, 8, w, h)
		}
	}
	return scene
}
func (g *game) mapView(c canvas) {
	px, py, facing := g.position()
	left, top := min(5, max(0, px-5)), min(5, max(0, py-5))
	var tiles [20]image.Image
	for y := range 11 {
		for x := range 11 {
			id := 4
			for d := range 4 {
				if w, _ := world.Wall(g.Geo, left+x, top+y, d); w != 0 {
					id += 1 << d
				}
			}
			if left+x == px && top+y == py {
				id = facing
			}
			if tiles[id] == nil {
				tiles[id] = picture("8x8d", 1, 202, id)
			}
			c.blit(tiles[id], x*8, y*8, 8, 8)
		}
	}
}
func absInt(i int) int { return max(i, -i) }

func terrainTile(id byte, outside bool) image.Image {
	switch {
	case id >= 26 && id <= 31:
		return picture("randcom", 0, 1, int(id)-26)
	case id >= 32:
		return picture("wildcom", 0, 1, int(id)-32)
	case outside:
		return picture("wildcom", 0, 1, 22)
	default:
		return picture("dungcom", 0, 1, int(id)-1)
	}
}

func (g *game) field(c canvas) {
	b := g.fight
	const cols, rows = 7, 7
	active := b.Actors[b.Turn]
	focus := active
	if b.target != nil {
		focus = b.target
	}
	if b.pose.action != nil {
		focus = b.pose.action
	}
	cx, cy := focus.X, focus.Y
	if b.pose.sprite != nil {
		px, py := b.pose.point.X/3, b.pose.point.Y/3
		if absInt(px-cx) > 3 || absInt(py-cy) > 3 {
			cx, cy = px, py
		}
	}
	left, top := max(0, min(combat.Width-cols, cx-3)), max(0, min(combat.Height-rows, cy-3))
	var tiles [66]image.Image
	for y := range rows {
		for x := range cols {
			id := b.field[top+y][left+x]
			if b.inCloud(left+x, top+y) && b.field.Open(left+x, top+y) {
				id = 30
			}
			if tiles[id] == nil {
				tiles[id] = terrainTile(id, g.outside())
			}
			c.blit(tiles[id], 16+48*x, 16+48*y, 48, 48)
		}
	}
	field := canvas{c.SubImage(image.Rect(16, 16, 352, 352)).(*image.RGBA)}
	for _, a := range b.Actors {
		r := a.footprint()
		if a.HP <= 0 || a.ran || !r.Overlaps(image.Rect(left, top, left+cols, top+rows)) {
			continue
		}
		x, y := 16+48*(a.X-left), 16+48*(a.Y-top)
		col := aqua
		var pic image.Image
		if a.Look.Size == 0 {
			if a.Enemy {
				col = red
			}
			if b.pose.action == a {
				pic = picture("cpic", g.disk(), a.Icon+128, 0)
			}
			if pic == nil {
				pic = picture("cpic", g.disk(), a.Icon, 0)
			}
		} else {
			pic = combatIcon(a.Look, b.pose.action == a)
		}
		if a == focus && !b.Done {
			for p := range combat.Cells(r) {
				field.blit(picture("comspr", 0, 25, 0), 16+48*(p.X-left), 16+48*(p.Y-top), 48, 48)
			}
		}
		if pic != nil {
			field.blit(orient(pic, a.facing >= 4), x, y, 48*r.Dx(), 48*r.Dy())
		} else {
			field.label(x+10, y+6, col, a.Name[:min(1, len(a.Name))])
		}
	}
	if p := b.pose; p.sprite != nil {
		if p.fallen != nil {
			for cell := range combat.Cells(p.fallen.footprint()) {
				field.blit(p.sprite, 16+48*(cell.X-left), 16+48*(cell.Y-top), 48, 48)
			}
		} else {
			field.blit(p.sprite, 16+(p.point.X-3*left)*16, 16+(p.point.Y-3*top)*16, 48, 48)
		}
	}
}
func (g *game) render() *image.RGBA {
	c := canvas{image.NewRGBA(image.Rect(0, 0, 640, 400))}
	c.box(0, 0, 640, 400, night)
	if g.sheet != nil {
		g.drawSheet(c)
	} else if g.fight != nil && g.fight.Won {
		c.frame(0, 0, 39, 23)
		for i, line := range lines(g.fight.Log, 38) {
			c.glyphs(16, 48+16*i, 2, green, line)
		}
	} else if len(g.Geo) == 0 && g.Mem[base] == 0 {
		c.blit(picture("title", 0, 2, 0), 0, 0, 640, 368)
		if g.text != "" {
			c.label(16, 368, red, g.text)
		}
	} else {
		side, bottom := 16, 16
		text := g.text
		if b := g.fight; b != nil {
			side, bottom = 22, 22
			g.field(c)
			text = b.Log
			if !b.Done {
				a := b.Actors[b.Turn]
				if b.target != nil {
					a = b.target
				}
				if b.pose.action != nil {
					a = b.pose.action
				}
				c.glyphs(368, 16, 2, aqua, a.Name)
				c.glyphs(368, 48, 2, green, "Hitpoints")
				c.glyphs(528, 48, 2, hpColor(a), fmt.Sprint(a.HP))
				c.glyphs(368, 80, 2, green, fmt.Sprintf("AC %d", magic.ArmorClass(&a.Character)))
				if !a.Enemy || a.Look.Size != 0 {
					for i, s := range lines(a.weaponName(), 16) {
						c.glyphs(368, 112+i*16, 2, green, s)
					}
				}
				if magic.Helpless(&a.Character) {
					c.glyphs(368, 160, 2, white, "Helpless")
				} else {
					for id, e := range a.Effects {
						if e.Minutes != 0 {
							c.glyphs(368, 160, 2, white, lines(magic.Spells[id].Name, 16)[0])
							break
						}
					}
				}
			}
			if g.mode == "choice" && g.text != "" {
				text = g.text
			}
			if g.mode == "aim" {
				c.glyphs(0, 368, 2, green, fmt.Sprintf("Range = %d", missileDistance(b.Actors[b.Turn], b.target)))
			}
			for i, s := range lines(text, 16) {
				if i >= 7 {
					break
				}
				c.glyphs(368, 192+i*16, 2, green, s)
			}
			c.glyphs(368, 320, 2, white, fmt.Sprintf("Round %d", b.Round))
			if b.dying() != nil {
				c.glyphs(368, 336, 2, red, "Teammate dying!")
			}
			text = ""
		} else {
			if g.ending != nil {
				c.blit(g.ending.image, 16, 16, 240, 240)
			} else {
				c.frame(2, 2, 14, 14)
				c.blit(g.scenery(), 48, 48, 176, 176)
			}
			c.glyphs(272, 32, 2, white, "Name            AC  HP")
			x, y, d := g.position()
			detail := fmt.Sprintf("%d,%d %c %02d:%02d", x, y, "NESW"[d], g.Mem[0x49c9], g.Mem[0x49c8]*10+g.Mem[0x49c7])
			if g.pic == 29 {
				detail += " Camping"
			} else if g.Mem[0x6dca]&1 != 0 && !g.looking {
				detail += " Search"
			}
			c.glyphs(272, 240, 2, green, detail)
		}
		if g.fight == nil {
			c.frame(0, bottom, 39, 23)
			g.roster(c)
		}
		c.frame(0, 0, side, bottom)
		c.frame(side, 0, 39, bottom)
		if g.mode == "input" {
			text += "  > " + g.input + "_"
		}
		rows := lines(text, 37)
		if len(rows) <= 22-bottom {
			for i, line := range rows {
				c.glyphs(16, (bottom+1+i)*16, 2, green, line)
			}
		} else {
			for i, line := range lines(text, 76) {
				c.glyphs(16, (bottom+1)*16+9*i, 1, green, line)
			}
		}
	}
	g.commands(c)
	if g.notice != "" {
		c.box(0, 368, 640, 16, night)
		c.glyphs(0, 368, 2, white, g.notice[:min(40, len(g.notice))])
	}
	// DOS toggles EGA registers 0 and 8 for the whole combat screen.
	if g.fight != nil && !g.fight.Won && g.sheet == nil {
		for i := 0; i < len(c.Pix); i += 4 {
			p := c.Pix[i : i+3]
			if p[0] == p[1] && p[1] == p[2] && (p[0] == 0 || p[0] == 85) {
				p[0], p[1], p[2] = 85-p[0], 85-p[0], 85-p[0]
			}
		}
	}
	if g.squarePixels {
		return c.RGBA
	}
	out := canvas{image.NewRGBA(image.Rect(0, 0, 640, 480))}
	out.blit(c.RGBA, 0, 0, 640, 480)
	return out.RGBA
}

func hpColor(p *Actor) color.Color {
	if p.HP <= 0 {
		return red
	}
	if p.HP < p.MaxHP {
		return gold
	}
	return green
}

func (g *game) roster(c canvas) {
	for i, p := range g.Party {
		col := aqua
		if p.HP <= 0 {
			col = red
		} else if i == g.Selected {
			col = white
		}
		y := 64 + i*16
		c.glyphs(272, y, 2, col, p.Name)
		c.glyphs(512, y, 2, green, fmt.Sprintf("%3d", magic.ArmorClass(&p.Character)))
		c.glyphs(576, y, 2, hpColor(p), fmt.Sprintf("%3d", p.HP))
	}
}

func (g *game) commands(c canvas) {
	items := []string{"Area", "Cast", "View", "Encamp", "Search", "Look"}
	prefix := ""
	switch g.mode {
	case "explore":
		if g.outside() {
			items = items[1:]
		}
	case "ending":
		return
	case "slots":
		items = []string{"Select", "A-J", "X to exit"}
	case "pick":
		items = []string{"Select", "Next", "Prev", "Exit"}
	case "modify":
		items = []string{"Next", "Prev", "Increase", "Decrease", "Keep", "Exit"}
	case "choice":
		items = g.options
		if g.sheet != nil && g.sheet.viewing {
			prefix = "View:"
		} else if g.pic == 29 && g.sheet == nil && len(items) > 0 && items[0] == "Save" {
			prefix = "Camp: "
		}
		if len(items) == 1 {
			c.glyphs(0, 384, 2, white, "Press <Enter>/<Return> to continue")
			return
		}
	case "turn":
		items = []string{"Move", "View", "Aim"}
		a := g.fight.Actors[g.fight.Turn]
		if g.fight.canCast(a) && len(magic.ReadySpells(&a.Character, true)) > 0 {
			items = append(items, "Cast")
		}
		if a.Cleric > 0 && !a.usedTurn {
			items = append(items, "Turn")
		}
		items = append(items, "Quick", "Done")
	case "aim":
		prefix = "Aim:"
		items = []string{"Next", "Prev", "Target", "Center", "Exit"}
	case "move", "step":
		c.glyphs(0, 384, 2, green, fmt.Sprintf("Move/Attack, Move Left = %d", g.fight.Moves/2))
		return
	case "auto":
		items = []string{"Quick off"}
	case "delay", "swing", "flight", "effect", "fall", "result":
		return
	case "input":
		c.glyphs(0, 384, 2, white, "Press <Enter> to confirm")
		return
	case "end":
		c.glyphs(0, 384, 2, white, "The End")
		return
	}
	labels := append([]string(nil), items...)
	seen := map[byte]bool{}
	for i, s := range labels {
		if s == "" {
			continue
		}
		key := strings.ToUpper(s)[0]
		if g.mode == "choice" && seen[key] {
			labels[i] = fmt.Sprintf("%d %s", i+1, s)
		}
		seen[key] = true
	}
	scale := 2
	if len(prefix)+len(strings.Join(labels, " ")) > 40 {
		scale = 1
	}
	x, y := len(prefix)*8*scale, 384
	c.glyphs(0, y, scale, magenta, prefix)
	for i, s := range labels {
		if s == "" {
			continue
		}
		if x+len(s)*8*scale > 640 {
			x, y = 0, y+8*scale
		}
		n := 1
		if i == g.focus && g.mode == "choice" && (g.focus != 0 || prefix == "" && (g.sheet == nil || !g.sheet.inventory)) {
			n = len(s)
		}
		c.glyphs(x, y, scale, white, s[:n])
		c.glyphs(x+n*8*scale, y, scale, green, s[n:])
		x += (len(s) + 1) * 8 * scale
	}
}
