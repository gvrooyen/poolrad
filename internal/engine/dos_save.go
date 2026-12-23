package engine

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"pool/internal/model"
)

const dosWorldSize = 0x3209 + 8*41

// The three word arrays are followed by bytecode, including in-place edits.
var dosArrays = [...]struct{ addr, offset, words int }{
	{0x4900, 1, 1024}, {0x6b00, 0x801, 1024}, {0x9700, 0x1001, 512},
}

// SPC effect numbers differ from spellbook indices.
var effectSpell = [256]int{1: 1, 2: 2, 5: 5, 8: 6, 9: 7, 10: 8, 11: 10, 12: 12, 13: 13, 14: 14, 16: 18, 17: 19, 19: 22, 20: 24, 21: 25, 22: 26, 23: 28, 24: 29, 25: 30, 28: 32, 29: 33, 30: 34, 32: 36, 33: 38, 34: 40, 35: 42, 36: 44, 37: 45, 38: 35, 39: 48, 41: 54, 42: 55, 45: 52, 46: 53, 51: 27, 52: 23, 53: 21}

func dosActor(ch, inventory, effects []byte) (*Actor, error) {
	if len(ch) != 285 || len(inventory)%len(model.Item{}) != 0 || len(effects)%9 != 0 {
		return nil, fmt.Errorf("incomplete DOS character")
	}
	p := decodeActor(ch)
	if p == nil || p.Name == "" || p.Class >= len(classNames) || p.Gender >= len(genders) || p.Alignment >= len(alignments) || p.Race >= len(raceNames) {
		return nil, fmt.Errorf("invalid DOS character")
	}
	p.Look = savedLook(ch)
	if p.Look.Head >= len(portraitHeads) || p.Look.Body >= len(portraitBodies) {
		return nil, fmt.Errorf("invalid portrait for %s", p.Name)
	}
	p.Dead, p.Enemy, p.Controlled = ch[0x10c] == 6, ch[0x10e] != 0, ch[0x10f] != 0
	p.Stoned = ch[0x10c] == 7
	p.Items = model.DecodeItems(inventory)
	for _, it := range p.Items {
		if library.Items.Entry(it) == nil {
			return nil, fmt.Errorf("invalid item for %s", p.Name)
		}
	}
	for len(effects) > 0 {
		typ := effects[0]
		id := effectSpell[typ]
		if id == 0 {
			p.Traits[typ] = true
			p.DOSExtras = append(p.DOSExtras, effects[:5]...)
		} else {
			minutes := int(binary.LittleEndian.Uint16(effects[1:]))
			if minutes == 0 {
				minutes = -1
			}
			p.Effects[id] = model.Enchantment{Minutes: minutes, Power: int(effects[3])}
		}
		effects = effects[9:]
	}
	p.DOSRecord = ch
	return p, nil
}

// DOS filenames are case-insensitive. Never use a path from a save file.
func (g *game) importDOS(dir string, slot byte) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	files := map[string]string{}
	for _, entry := range entries {
		files[strings.ToUpper(entry.Name())] = filepath.Join(dir, entry.Name())
	}
	read := func(name string) ([]byte, error) {
		if files[name] == "" {
			return nil, nil
		}
		return os.ReadFile(files[name])
	}
	d, err := read(fmt.Sprintf("SAVGAM%c.DAT", slot))
	if err != nil {
		return err
	}
	var w World
	w.Mem[block] = 3
	count := 8
	if d != nil {
		if len(d) != dosWorldSize || d[0x3208] == 0 || d[0x3208] > 8 || d[0x3203] > 6 || d[0x3203]%2 != 0 {
			return fmt.Errorf("invalid DOS world %c", slot)
		}
		count = int(d[0x3208])
		for _, a := range dosArrays {
			for i := range a.words {
				w.Mem[a.addr+i] = binary.LittleEndian.Uint16(d[a.offset+2*i:])
			}
		}
		for i, b := range d[0x1401:0x3201] {
			w.Mem[base+i] = uint16(b)
		}
		w.Mem[posX], w.Mem[posY], w.Mem[direction] = uint16(d[0x3201]), uint16(d[0x3202]), uint16(d[0x3203]/2)
		disk := int(w.Mem[block])
		w.Area = int(w.Mem[0x49f2])
		// Some releases retain the previous area in 49F2. Identify the
		// running script by its five immutable entry vectors instead.
		matches := func(id int) bool {
			r := library.Record("ecl", disk, id)
			return len(r) >= 22 && bytes.Equal(r[2:22], d[0x1401:0x1415])
		}
		if !matches(w.Area) {
			w.Area = -1
			for id := range 256 {
				if matches(id) {
					w.Area = id
					break
				}
			}
		}
		if disk < 1 || disk > 8 || w.Area < 0 || w.Mem[0x49fc] > 9 {
			return fmt.Errorf("invalid DOS area")
		}
		for i := range w.Walls {
			w.Walls[i] = int(byte(w.Mem[0x4afa+i]))
		}
		if w.Area >= 25 && w.Area <= 27 && w.Mem[0x49e6] == 0 {
			if w.Mem[0x49c3] > 15 || w.Mem[0x49c4] > 35 {
				return fmt.Errorf("invalid wilderness position")
			}
		} else {
			w.Geo = bytes.Clone(library.Record("geo", disk, int(w.Mem[0x49c5])))
			if len(w.Geo) != 1026 || w.Mem[posX] > 15 || w.Mem[posY] > 15 {
				return fmt.Errorf("invalid DOS map")
			}
		}
	}
	var group []*Actor
	for i := range count {
		stem := fmt.Sprintf("CHRDAT%c%d", slot, i+1)
		if d != nil {
			s := d[0x3209+41*i:]
			if s[0] != 8 || !strings.EqualFold(string(s[1:9]), stem) {
				return fmt.Errorf("invalid DOS party entry %d", i+1)
			}
		}
		ch, err := read(stem + ".SAV")
		if err != nil {
			return err
		}
		if ch == nil && d == nil {
			break
		}
		inv, err := read(stem + ".ITM")
		if err != nil {
			return err
		}
		spc, err := read(stem + ".SPC")
		if err != nil {
			return err
		}
		p, err := dosActor(ch, inv, spc)
		if err != nil {
			return fmt.Errorf("%s: %w", stem, err)
		}
		group = append(group, p)
	}
	if len(group) == 0 {
		return fmt.Errorf("no DOS party in slot %c", slot)
	}
	g.resume(w)
	g.setParty(group)
	if d != nil {
		g.speed = int(w.Mem[0x49fc])
	}
	return nil
}

func (p *Actor) dosFiles(index int, funds [7]int) ([]byte, []byte, []byte) {
	d := make([]byte, 285)
	if len(p.DOSRecord) == 285 {
		copy(d, p.DOSRecord)
	} else {
		d[0x72], d[0xa3], d[0xa5], d[0xa9], d[0xaa] = 12, 1, 2, 50, 1
	}
	d[0] = byte(copy(d[1:16], p.Name))
	for i, v := range p.Stats {
		d[16+i] = byte(v)
	}
	copy(d[0x17:], p.Spells[:])
	d[0x2d], d[0x2e], d[0x2f] = byte(60-p.baseTHAC0()), byte(p.Race), byte(p.Class)
	binary.LittleEndian.PutUint16(d[0x30:], uint16(p.Age))
	d[0x32] = byte(p.MaxHP)
	for i, v := range p.Known {
		if v {
			d[0x32+i] = 1
		}
	}
	d[0x6b], d[0x6c] = byte(max(1, p.Levels[2])), byte(p.Size)
	for i, v := range p.Saves {
		d[0x6d+i] = byte(v)
	}
	d[0x73], d[0x74], d[0x75], d[0x76] = byte(p.Level), byte(p.Drained), byte(p.LostHP), byte(p.Undead)
	for i, v := range p.Skills {
		d[0x77+i] = byte(v)
	}
	d[0x84] = byte(p.Morale)
	for i, v := range funds {
		binary.LittleEndian.PutUint16(d[0x88+2*i:], uint16(v))
	}
	for i, v := range p.Levels {
		d[0x96+i] = byte(v)
	}
	d[0x9e], d[0x9f], d[0xa0] = byte(p.Gender), byte(p.Kind), byte(p.Alignment)
	binary.LittleEndian.PutUint32(d[0xac:], uint32(p.XP))
	d[0xb0] = byte(p.ClassMask)
	for i, v := range p.Slots {
		d[0xb2+i] = byte(v)
	}
	l := p.Look
	d[0xbb], d[0xbc], d[0xbd], d[0xbe], d[0xbf], d[0xc0] = byte(l.Head), byte(l.Body), byte(l.IconHead), byte(l.Weapon), byte(index), byte(l.Size)
	copy(d[0xc1:], l.Colors[:])
	d[0xc7], d[0x101] = byte(len(p.Items)), byte(p.SaveBonus)
	d[0x10c], d[0x10d], d[0x10e], d[0x10f] = 0, 1, 0, 0
	if p.HP <= 0 {
		d[0x10c], d[0x10d] = 4, 0
		if p.Dead {
			d[0x10c] = 6
		} else if p.Stoned {
			d[0x10c] = 7
		}
	}
	if p.Enemy {
		d[0x10e] = 1
	}
	if p.Controlled {
		d[0x10f] = 1
	}
	d[0x110], d[0x111], d[0x112] = byte(60-p.THAC0), byte(60-p.AC), byte(60-p.AC)
	for i, v := range p.Attacks {
		d[0xa1+i], d[0x113+i], d[0x115+i], d[0x117+i], d[0x119+i] = byte(v), byte(v), byte(p.Dice[i]), byte(p.Sides[i]), byte(p.Bonus[i])
	}
	d[0x11b], d[0x11c] = byte(max(0, p.HP)), byte(p.Move)
	var inventory, effects []byte
	for _, it := range p.Items {
		inventory = append(inventory, it[:]...)
	}
	for extra := p.DOSExtras; len(extra) >= 5; extra = extra[5:] {
		effects = append(effects, extra[:5]...)
		effects = append(effects, 0, 0, 0, 0)
	}
	for typ, id := range effectSpell {
		if id != 0 && p.active(id) {
			e := p.Effects[id]
			n := max(0, e.Minutes)
			effects = append(effects, byte(typ), byte(n), byte(n>>8), byte(e.Power), 1, 0, 0, 0, 0)
		}
	}
	return d, inventory, effects
}

// Always export into a fresh directory, never over the user's DOS files.
func (g *game) exportDOS(parent string, slot byte) (string, error) {
	d := make([]byte, dosWorldSize)
	d[0] = byte(g.disk())
	m := g.Mem
	m[0x49f2], m[0x49fc], m[0x49ff], m[0x6e3e] = uint16(g.Area), uint16(g.speed), 3, uint16(len(g.Party))
	for i, v := range g.Walls {
		// A single record can fill all three banks. DOS marks both words
		// of each unused loader entry as -1, not the ECL byte sentinel 255.
		if v == 255 {
			m[0x4afa+i], m[0x4afd+i] = 0xffff, 0xffff
		} else {
			m[0x4afa+i], m[0x4afd+i] = uint16(v), uint16(i+1)
		}
	}
	for _, a := range dosArrays {
		for i := range a.words {
			binary.LittleEndian.PutUint16(d[a.offset+2*i:], m[a.addr+i])
		}
	}
	for i := range 0x1e00 {
		d[0x1401+i] = byte(m[base+i])
	}
	d[0x3201], d[0x3202], d[0x3203] = byte(m[posX]), byte(m[posY]), byte(m[direction]*2)
	d[0x3204], d[0x3205], d[0x3206], d[0x3207], d[0x3208] = byte(g.read(0xc04e)), byte(g.read(0xc04f)), 1, 2, byte(len(g.Party))
	if g.outside() {
		d[0x3206] = byte(g.Area - 23)
	}
	dir, err := os.MkdirTemp(parent, "dos-export-")
	if err != nil {
		return "", err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(dir)
		}
	}()
	write := func(name string, data []byte) {
		if err == nil && len(data) > 0 {
			err = os.WriteFile(filepath.Join(dir, name), data, 0600)
		}
	}
	remaining := g.Money
	for i, p := range g.Party {
		stem := fmt.Sprintf("CHRDAT%c%d", slot, i+1)
		s := d[0x3209+41*i:]
		s[0] = byte(copy(s[1:], stem))
		var funds [7]int
		for j, v := range remaining {
			funds[j] = min(v, 65535)
			remaining[j] -= funds[j]
		}
		ch, it, sp := p.dosFiles(i, funds)
		write(stem+".SAV", ch)
		write(stem+".ITM", it)
		write(stem+".SPC", sp)
	}
	if remaining != [7]int{} {
		err = fmt.Errorf("too much treasure for DOS")
	}
	write(fmt.Sprintf("SAVGAM%c.DAT", slot), d)
	return dir, err
}
