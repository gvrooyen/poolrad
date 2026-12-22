package assets

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallation(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, data []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	// Minimal one-record archives: 22 script bytes and 520 font bytes.
	write("ECL3.DAX", []byte{9, 0, 0, 0, 0, 0, 0, 22, 0, 2, 0, 234, 1})
	write("8X8D1.Dax", []byte{9, 0, 201, 0, 0, 0, 0, 8, 2, 10, 0, 128, 1, 128, 2, 128, 3, 128, 4, 248, 5})
	write("ITEMS", make([]byte, 2050))
	// A literal pair, three repeats and a single literal, at a nonzero offset.
	write("MON2CHA.DAX", []byte{9, 0, 7, 1, 0, 0, 0, 6, 0, 7, 0, 0, 1, 'a', 'b', 253, 'c', 0, 'd'})
	exe := make([]byte, 44434+1584+1)
	exe[44434], exe[len(exe)-2] = 12, 93
	write("Start.EXE", exe)
	s, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(s.Terrain, exe[44434:len(exe)-1]) {
		t.Fatal("wrong wilderness map boundaries")
	}
	if _, err := os.Stat(filepath.Join(dir, "wilderness.map")); !os.IsNotExist(err) {
		t.Fatal("extraction should leave the installation unchanged")
	}
	if got := string(s.Record("moncha", 2, 7)); got != "abcccd" {
		t.Fatalf("monster record = %q", got)
	}
	write("WILDERNESS.MAP", make([]byte, 1584))
	s, err = Open(dir)
	if err != nil || s.Terrain[0] != 0 {
		t.Fatalf("expected the standalone map to take precedence: %v", err)
	}
	write("WILDERNESS.MAP", make([]byte, 1583))
	if _, err := Open(dir); err == nil {
		t.Fatal("accepted a truncated map")
	}
}
