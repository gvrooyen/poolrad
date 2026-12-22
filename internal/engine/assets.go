package engine

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// The game loop uses one read-only DOS installation. Keep its resource cache
// separate from World: neither saves nor encounter replays own these bytes.
var library *Store

type Store struct {
	Dir      string
	files    map[string]string
	archives map[string]map[int][]byte
	Items    []byte
	Terrain  []byte
}

func openStore(dir string) (*Store, error) {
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
// the directory. Negative runs repeat one byte; positive runs copy n+1 bytes.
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
		out := make([]byte, 0, size)
		for start < stop {
			n := int(int8(data[start]))
			start++
			if n >= 0 {
				if start+n >= stop {
					return nil
				}
				out = append(out, data[start:start+n+1]...)
				start += n + 1
			} else {
				if start == stop {
					return nil
				}
				for ; n < 0; n++ {
					out = append(out, data[start])
				}
				start++
			}
			if len(out) > size {
				return nil
			}
		}
		if len(out) != size {
			return nil
		}
		records[int(data[p])] = out
	}
	return records
}
