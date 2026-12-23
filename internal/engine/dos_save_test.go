package engine

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"pool/internal/model"
)

func TestDOSPartyImport(t *testing.T) {
	dir := t.TempDir()
	for _, ext := range []string{"sav", "itm"} {
		data, err := library.ReadFile("chrdatb1." + ext)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "ChrDatD1."+ext), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	g := newGame(42, nil)
	g.enter(0)
	if err := g.importDOS(dir, 'D'); err != nil {
		t.Fatal(err)
	}
	if len(g.Party) != 1 || len(g.Party[0].Items) == 0 || g.Mem[base] != 0 || g.disk() != 3 {
		t.Fatal("expected one equipped adventurer starting in Phlan")
	}
}

func TestDOSWorld(t *testing.T) {
	g := newGame(42, func(*game) string { return "enter" })
	g.enter(0)
	g.arrival()
	g.Mem[0x4abb], g.Mem[direction], g.Mem[base+300] = 17, 3, 123
	g.Party[0].Effects[1] = model.Enchantment{Minutes: 301, Power: 2}
	parent := t.TempDir()
	dir, err := g.exportDOS(parent, 'J')
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "SAVGAMJ.DAT")
	d, err := os.ReadFile(file)
	if err != nil || len(d) != 13137 || d[0x3203] != 6 || string(d[0x320a:0x3212]) != "CHRDATJ1" {
		t.Fatal("incorrect DOS world layout", err)
	}
	if string(d[0x3f5:0x401]) != "\x00\x00\xff\xff\xff\xff\x01\x00\xff\xff\xff\xff" {
		t.Fatal("New Phlan must load WALLDEF3 record zero once")
	}
	r := newGame(1, nil)
	if err := r.importDOS(dir, 'J'); err != nil {
		t.Fatal(err)
	}
	if r.Mem[0x4abb] != 17 || r.Mem[direction] != 3 || r.Mem[base+300] != 123 || r.Area != g.Area || r.Walls != g.Walls || !slices.Equal(r.Geo, g.Geo) || r.Money != g.Money || len(r.Party) != 6 {
		t.Fatal("lost campaign progress")
	}
	for i, p := range r.Party {
		q := g.Party[i]
		if p.Name != q.Name || p.HP != q.HP || p.Stats != q.Stats || p.Effects != q.Effects || !slices.Equal(p.Items, q.Items) {
			t.Fatalf("lost character data for %s", q.Name)
		}
	}
	for _, name := range []string{"CHRDATJ6.SAV", "SAVGAMJ.DAT"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte{1}, 0600); err != nil {
			t.Fatal(err)
		}
		r.Mem[0x4abb] = 24
		if r.importDOS(dir, 'J') == nil || r.Mem[0x4abb] != 24 {
			t.Fatalf("corrupt %s should leave the current adventure untouched", name)
		}
	}
}
