package engine

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"pool/internal/audio"
	"pool/internal/model"
	"pool/internal/world"
)

// ECL uses word variables and a byte-addressed, writable script in one address space.
func (g *game) read(a int) int {
	x, y, d := g.position()
	p := g.Party[g.Selected]
	switch a {
	case 0xc04e:
		w, _ := world.Wall(g.Geo, x, y, d)
		return w
	case 0xc04f:
		if len(g.Geo) > 0 {
			return int(g.Geo[514+16*(y&15)+(x&15)])
		}
		return 0
	case 0x33d:
		return d * 2
	case 0x6e3e:
		return len(g.Party)
	case 0x6db1, 0x6db4:
		return g.Selected
	case 0x6dcf:
		return []int{0, 0, 0, 0, 5, 10, 15, 20, 25, 25, 25, 25, 25, 30, 35, 40, 50, 55, 60}[min(18, p.Stats[5])]
	case 0x6b18:
		return p.Stats[4]
	case 0x6b9b:
		return p.Saves[1]
	case 0x6bd8:
		return p.Alignment
	case 0x6bb8:
		return p.Morale
	case 0x6c0c:
		if p.Enemy {
			return 129
		}
		if p.Controlled {
			return 128
		}
		return 0
	case 0x6ba5, 0x6ba6, 0x6ba7, 0x6ba8, 0x6ba9, 0x6baa, 0x6bab, 0x6bac:
		return p.Skills[a-0x6ba5]
	case 0x6c1b:
		return p.Move
	case 0x6ba0:
		return p.Level
	case 0x6c00:
		if p.HP <= 0 {
			return 128
		}
		return 1
	case 0x6bbb, 0x6bbd, 0x6bbf, 0x6bc1, 0x6bc3:
		return g.Money[(a-0x6bbb)/2]
	}
	return int(g.Mem[uint16(a)])
}
func (g *game) write(a, v int) {
	switch a {
	case direction:
		v &= 3
	case 0x49fb:
		if v != 0 {
			g.overhead = false
		}
	case 0x6e22, 0x6e24, 0x6e26:
		if v > 128 {
			g.Walls[(a-0x6e22)/2] = v & 127
		}
	case 0x6bbb, 0x6bbd, 0x6bbf, 0x6bc1, 0x6bc3:
		g.Money[(a-0x6bbb)/2] = v & 65535
	case 0x6bb8:
		if v > 178 {
			v -= 50
		}
		g.Party[g.Selected].Morale = v
	case 0x6c0c:
		p := g.Party[g.Selected]
		p.Enemy, p.Controlled = v == 129, v >= 128
	case 0x6c00:
		if v >= 128 {
			g.Party[g.Selected].HP = 0
		}
	}
	if a >= 0x6b20 && a <= 0x6b34 {
		g.Party[g.Selected].Spells[a-0x6b20] = byte(v)
	}
	if a >= base && a < 0xb700 {
		v &= 255
	}
	g.Mem[uint16(a)] = uint16(v)
}
func (g *game) storeString(a int, s string) {
	for i, ch := range []byte(s + "\x00") {
		g.write(a+i, int(ch))
	}
}

type operand struct {
	kind, addr, v int
	s             string
}

func (o operand) String() string {
	if o.kind >= 128 {
		return o.s
	}
	return strconv.Itoa(o.v)
}

// Each row covers sixteen opcodes. For menus and jump tables this counts
// just the fixed prefix, whose last argument supplies the remaining length.
var arity = [...]int{
	0, 1, 1, 2, 3, 3, 3, 3, 2, 2, 1, 3, 3, 0, 1, 2,
	2, 1, 1, 0, 4, 3, 0, 0, 0, 0, 0, 0, 0, 1, 6, 0,
	1, 3, 2, 4, 0, 2, 2, 8, 3, 14, 3, 2, 6, 1, 5, 3,
	3, 0, 1, 0, 1, 3, 2, 3, 1, 1, 0, 3, 1, 0,
}

type script struct {
	*game
	pc         int
	stack      []int
	comparison int
	hi         [65]int
}

func (s *script) next() int { v := int(s.Mem[s.pc]); s.pc++; return v }
func (s *script) operand(i int) operand {
	k, lo := s.next(), s.next()
	o := operand{kind: k, v: lo}
	switch k {
	case 1, 2, 3, 129:
		s.hi[i] = s.next() << 8
		o.v += s.hi[i]
	case 128:
		var text strings.Builder
		bits, n := 0, 0
		for range lo {
			bits = bits<<8 | s.next()
			n += 8
			for n >= 6 {
				n -= 6
				ch := (bits >> n) & 63
				if ch == 0 {
					continue
				}
				if ch < 32 {
					ch += 64
				}
				text.WriteByte(byte(ch))
			}
		}
		o.s = text.String()
	}
	o.addr = lo | s.hi[i]
	if k == 1 || k == 3 {
		o.v = s.read(o.addr)
	}
	if k == 129 {
		if o.addr == 0x6b00 {
			o.s = s.Party[s.Selected].Name
		} else {
			for j := 0; j < 255; j++ {
				c := s.read(o.addr + j)
				if c == 0 || c == 255 {
					break
				}
				o.s += string(byte(c))
			}
		}
	}
	return o
}
func (g *game) run(vector int) {
	pc := base + vector*4 + 2
	s := script{game: g, pc: int(g.Mem[pc] | g.Mem[pc+1]<<8)}
	selected := g.Party[g.Selected]
	defer func() { g.Selected = max(0, slices.Index(g.Party, selected)) }()
	var clearName, clearStatus, solo bool
	skip := false
	for steps := 0; !g.ended; steps++ {
		if steps > 100000 || s.pc < base || s.pc >= 0xb700 {
			panic(fmt.Sprintf("invalid ECL%d/%d at %04x", g.disk(), g.Area, s.pc))
		}
		op := s.next()
		if op >= len(arity) {
			panic(fmt.Sprintf("opcode %x at %x", op, s.pc-1))
		}
		var args [14]operand
		for i := range arity[op] {
			args[i] = s.operand(i)
		}
		a, b, c := args[0], args[1], args[2]
		x, y, z := a.v, b.v, c.v
		var list []operand
		if op == 0x15 || op == 0x25 || op == 0x26 || op == 0x2b {
			list = make([]operand, args[arity[op]-1].v)
			for i := range list {
				list[i] = s.operand(i)
			}
		}
		if skip {
			skip = false
			continue
		}
		switch op {
		case 0:
			return
		case 1, 2, 0x25, 0x26:
			target := a.addr
			if op >= 0x25 {
				if x >= len(list) {
					continue
				}
				target = list[x].addr
			}
			if op == 2 || op == 0x26 {
				s.stack = append(s.stack, s.pc)
			}
			s.pc = target
		case 3:
			s.comparison = cmp.Compare(x, y)
			if a.kind >= 128 || b.kind >= 128 {
				s.comparison = strings.Compare(a.s, b.s)
			}
		case 4:
			g.write(c.addr, x+y)
		case 5:
			g.write(c.addr, y-x)
		case 6:
			g.write(c.addr, x/y)
		case 7:
			g.write(c.addr, x*y)
		case 8:
			g.write(b.addr, g.rng.Intn(min(255, (x&255)+1)))
		case 9:
			if x == 0 && a.kind < 128 {
				clearName = clearName || b.addr == 0x6b00
				clearStatus = clearStatus || b.addr == 0x6c00
			}
			if a.kind >= 128 {
				g.storeString(b.addr, a.s)
			} else {
				g.write(b.addr, x)
			}
		case 10:
			if x&127 < len(g.Party) {
				g.Selected = x & 127
				if x&128 != 0 && clearName && clearStatus && len(g.Party) > 1 {
					g.Party = slices.Delete(g.Party, g.Selected, g.Selected+1)
					g.Selected = min(g.Selected, len(g.Party)-1)
					clearName, clearStatus = false, false
				}
			}
		case 11:
			if len(g.enemies) >= 63 {
				continue
			}
			if m := monster(g.disk(), x); m != nil {
				// DOS rolls the five variable colour pairs once per record,
				// even when CPIC supplies the actual image for the whole group.
				m.Icon = z
				m.Look.Colors[3] = 0xc4
				for _, i := range [...]int{0, 1, 2, 4, 5} {
					c := byte(1 + g.rng.Intn(6))
					m.Look.Colors[i] = (c+8)<<4 | c
				}
				for range min(max(1, y), 63-len(g.enemies)) {
					member := *m
					member.Items = slices.Clone(m.Items)
					g.enemies = append(g.enemies, &member)
				}
			}
		case 12:
			g.setup(x, y, z)
		case 13:
			if g.Mem[0x6dc1] > 0 {
				g.Mem[0x6dc1]--
			}
		case 14:
			g.clearArt()
			g.pic = x
			g.head = g.read(0x6de1)
		case 15, 16:
			input := g.readInput(40)
			if op == 15 {
				v, _ := strconv.Atoi(input)
				g.write(b.addr, v)
			} else {
				if input == "" {
					input = " "
				}
				g.storeString(b.addr, input)
			}
		case 17, 18:
			if op == 18 && g.text != "" {
				g.pause()
			}
			g.say(a.String())
		case 19:
			if n := len(s.stack); n > 0 {
				s.pc = s.stack[n-1]
				s.stack = s.stack[:n-1]
			}
		case 20:
			s.comparison = 0
			if x != y || z != args[3].v {
				s.comparison = 1
			}
		case 0x15, 0x2b:
			if op == 0x15 {
				g.text = b.s
			}
			opts := make([]string, len(list))
			for i, o := range list {
				opts[i] = o.String()
			}
			g.write(a.addr, g.choose(opts...))
			g.text = ""
		case 0x16, 0x17, 0x18, 0x19, 0x1a, 0x1b:
			r := s.comparison
			skip = ![6]bool{r == 0, r != 0, r < 0, r > 0, r <= 0, r >= 0}[op-0x16]
		case 0x1c:
			g.enemies = nil
			g.stock = nil
			g.coins = [7]int{}
		case 0x1d:
			power := 0
			for _, p := range g.Party {
				power += (p.HP + 5*max(-p.AC, 0) + 5*max(21-p.THAC0, 0) + 8*p.Mage + 4*p.Cleric) / 10
			}
			g.write(a.addr, power&255)
		case 0x1e:
			lo, hi, sum, found := 255, 0, 0, 0
			for _, p := range g.Party {
				v := 0
				switch {
				case a.kind == 0 && x == 0:
					// Effect 19 is Find Traps, spell 22 (not Shield).
					if y == 19 && p.Active(22) || y < len(p.Traits) && p.Traits[y] {
						found = 1
					}
				case a.addr == 0x6ba7:
					v = p.Skills[2]
				case a.addr == 0x6c1b:
					v = p.Move
				default:
					continue
				}
				lo = min(lo, v)
				hi = max(hi, v)
				sum += v
			}
			g.write(c.addr, lo)
			g.write(args[3].addr, hi)
			g.write(args[4].addr, sum/len(g.Party))
			g.write(args[5].addr, found)
		case 0x20:
			if x == 255 { // Unlinked edge exits in GEO 31.
				g.write(0x6dc9, 255)
				return
			}
			g.enter(x)
			return
		case 0x21:
			if x != 127 && x != 255 && g.Mem[0x49e6] != 0 {
				g.Geo = append([]byte(nil), library.Record("geo", g.disk(), x)...)
				g.write(0x49c5, x)
				g.write(0x6dc9, 0)
			}
		case 0x22:
			g.write(a.addr, 0)
			for _, p := range g.Party {
				if p.Class == 4 || p.Class == 10 {
					g.write(a.addr, 1)
				}
			}
			g.write(b.addr, 0)
		case 0x23:
			g.write(0x6dcb, 0)
			if 1+g.rng.Intn(6) <= args[3].v+2-x {
				g.write(0x6dcb, 1)
			}
			if 1+g.rng.Intn(6) <= y+2-z {
				g.write(0x6dcb, 2)
			}
		case 0x24:
			if solo {
				g.duel(g.Mem[0x6de6] != 0)
				solo = false
			} else {
				g.combat()
			}
		case 0x27:
			for i := range g.coins {
				g.coins[i] = args[i].v
			}
			if id := args[7].v; id < 128 {
				for _, it := range model.DecodeItems(library.Record("item", g.disk(), id)) {
					g.stock = append([]model.Item{it}, g.stock...)
				}
			} else if id < 255 {
				g.randomTreasure(id - 128)
			}
		case 0x28:
			g.rob(x != 0, y)
		case 0x29:
			g.encounter(args)
		case 0x2a:
			g.write(c.addr, g.read(a.addr+(y&255)))
		case 0x2c:
			i := g.choose("Haughty", "Sly", "Nice", "Meek", "Abusive")
			g.write(args[5].addr, args[i].v&255)
			g.text = ""
		case 0x2d:
			switch a.addr {
			case 0xba03:
				audio.Play(audio.Fireball)
			case 0xc01e:
				g.advance(true)
			case 0x2c90:
				g.clearArt()
			case 0x8000, 0x8001:
				// The script can load opponents between CALL and COMBAT.
				solo = true
				g.Mem[0x6de6] = uint16(0x8001 - a.addr)
			}
		case 0x2e:
			g.damage(x, y, z, args[3].v, args[4].v)
		case 0x2f, 0x30:
			v := x & y
			if op == 0x30 {
				v = x | y
			}
			g.write(c.addr, v&255)
			s.comparison = cmp.Compare(0, v&255)
		case 0x31:
			g.clearArt()
		case 0x32:
			s.comparison = 1
			for _, p := range g.Party {
				for _, item := range p.Items {
					if int(item[46]) == x {
						s.comparison = 0
					}
				}
			}
			for _, item := range g.Loot {
				if int(item[46]) == x {
					s.comparison = 0
				}
			}
		case 0x33:
			g.say("\n")
		case 0x34: // The shipped DELAY passes zero game minutes.
		case 0x3a:
			g.key("delay")
		case 0x35:
			g.write(b.addr+z, x)
		case 0x36:
			if p := monster(g.disk(), x); p != nil && len(g.Party) < 8 {
				p.Enemy = x == 24
				p.Morale = 128 | (y >> 1)
				g.Selected = len(g.Party)
				g.Party = append(g.Party, p)
			}
		case 0x37:
			g.Walls = [3]int{x, y, z}
			if x == 127 {
				g.Walls = [3]int{0, 255, 255}
			}
			if g.Mem[0x49e7] != 0 && g.Mem[0x49e8] != 0 {
				g.Walls[1] = 255
			}
		case 0x38:
			switch x {
			case 0:
				g.training()
			case 8:
				g.finale()
			case 9:
				g.camp()
				return
			}
		case 0x39:
			g.text = a.s
			var names []string
			for _, p := range g.Party {
				names = append(names, p.Name)
			}
			g.Selected = g.choose(names...)
			g.text = ""
		case 0x3b: // DOS truncates both destinations to unmapped addresses.
		case 0x3c:
			for j := 0; j < 40; j++ {
				v := g.read(a.addr + j)
				if v == 0 || v == 255 {
					break
				}
				g.say(string(rune(v)))
			}
			g.say("\n")
		case 0x3d:
			g.clearArt()
		default:
			panic(fmt.Sprintf("unsupported ECL %02x", op))
		}
	}
}
