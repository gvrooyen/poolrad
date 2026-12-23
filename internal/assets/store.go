// Package assets reads the DOS installation and unpacks its DAX archives.
package assets

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"pool/internal/model"
)

// Store indexes one installation. Its archive cache belongs to the game loop.
type Store struct {
	Dir      string
	files    map[string]string
	archives map[string]map[int][]byte
	Items    model.ItemTable
	Terrain  []byte
}

// Open checks the startup resources and leaves area-specific archives on disk
// until the party needs them.
func Open(dir string) (*Store, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	s := &Store{Dir: dir, files: make(map[string]string), archives: make(map[string]map[int][]byte)}
	// DOS ignores filename case, even when the host filesystem doesn't.
	for _, entry := range entries {
		s.files[strings.ToLower(entry.Name())] = entry.Name()
	}
	if len(s.Record("ecl", 3, 0)) < 22 || len(s.Record("8x8d", 1, 201)) < 65*8 {
		return nil, fmt.Errorf("missing or invalid DAX archives in %s", dir)
	}
	s.Items, err = s.ReadFile("items")
	if err != nil {
		return nil, err
	}
	if len(s.Items) < 2+128*16 {
		return nil, fmt.Errorf("incomplete ITEMS table in %s", dir)
	}
	s.Terrain, err = s.wilderness()
	if err != nil {
		return nil, err
	}
	return s, nil
}

// ReadFile resolves a DOS filename using the installation's original casing.
func (s *Store) ReadFile(name string) ([]byte, error) {
	if actual, ok := s.files[strings.ToLower(name)]; ok {
		name = actual
	}
	return os.ReadFile(filepath.Join(s.Dir, name))
}

// This DOS edition stores the 44×36 wilderness tiles among START.EXE's
// constants. Prefer an existing extraction and never write into the installation.
func (s *Store) wilderness() ([]byte, error) {
	const offset, size = 44434, 44 * 36
	data, err := s.ReadFile("wilderness.map")
	if os.IsNotExist(err) {
		exe, err := s.ReadFile("start.exe")
		if err != nil {
			return nil, fmt.Errorf("need wilderness.map or start.exe: %w", err)
		}
		if len(exe) < offset+size {
			return nil, fmt.Errorf("start.exe is too short for the wilderness map")
		}
		return exe[offset : offset+size], nil
	}
	if err != nil {
		return nil, err
	}
	if len(data) != size {
		return nil, fmt.Errorf("wilderness.map: expected %d bytes, got %d", size, len(data))
	}
	return data, nil
}

// Record returns shared bytes. Doors and self-modifying ECL instructions
// operate on area-local copies so they never change the cached originals.
func (s *Store) Record(kind string, block, id int) []byte {
	name := kind
	if block > 0 {
		digit := strconv.Itoa(block)
		if strings.HasPrefix(kind, "mon") {
			name = "mon" + digit + kind[3:]
		} else {
			name += digit
		}
	}
	if _, ok := s.archives[name]; !ok {
		data, _ := s.ReadFile(name + ".dax")
		s.archives[name] = archive(data)
	}
	return s.archives[name][id]
}

// Each nine-byte directory entry points into the compressed data following
// the directory, not relative to the start of the file.
func archive(data []byte) map[int][]byte {
	le := binary.LittleEndian
	if len(data) < 2 {
		return nil
	}
	end := 2 + int(le.Uint16(data))
	if end > len(data) || (end-2)%9 != 0 {
		return nil
	}
	records := map[int][]byte{}
	for p := 2; p < end; p += 9 {
		start := end + int(le.Uint32(data[p+1:]))
		size := int(le.Uint16(data[p+5:]))
		stop := start + int(le.Uint16(data[p+7:]))
		if start < end || stop > len(data) {
			return nil
		}
		out := unpack(data[start:stop], size)
		if out == nil {
			return nil
		}
		records[int(data[p])] = out
	}
	return records
}

// DAX run lengths are asymmetric: -n repeats the next byte n times,
// while +n copies n+1 literal bytes. Zero therefore copies one byte.
func unpack(src []byte, size int) []byte {
	out := make([]byte, 0, size)
	for len(src) > 0 {
		run := int(int8(src[0]))
		src = src[1:]
		if run >= 0 {
			if len(src) < run+1 {
				return nil
			}
			out = append(out, src[:run+1]...)
			src = src[run+1:]
		} else {
			if len(src) == 0 {
				return nil
			}
			for range -run {
				out = append(out, src[0])
			}
			src = src[1:]
		}
		if len(out) > size {
			return nil
		}
	}
	if len(out) != size {
		return nil
	}
	return out
}
