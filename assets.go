package main

import (
	"encoding/binary"
	"os"
	"strconv"
	"strings"
)

// DAX offsets are relative to the end of the directory. Records are immutable;
// doors and self-modifying ECL instructions operate on area-local copies.
var archives = map[string]map[int][]byte{}

func record(kind string, block, id int) []byte {
	name := kind
	if block > 0 {
		digit := strconv.Itoa(block)
		if strings.HasPrefix(kind, "mon") {
			name = "mon" + digit + kind[3:]
		} else {
			name += digit
		}
	}
	if _, ok := archives[name]; !ok {
		data, _ := os.ReadFile(name + ".dax")
		archives[name] = archive(data)
	}
	return archives[name][id]
}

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
