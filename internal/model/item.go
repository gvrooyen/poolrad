package model

import (
	"encoding/binary"
	"fmt"
	"strings"
)

// Item preserves the entire DOS inventory record, including unidentified
// properties and bytes that must survive a round trip through a save.
type Item [63]byte

// DecodeItems copies complete records so equipping an item never edits the archive.
func DecodeItems(data []byte) []Item {
	out := make([]Item, len(data)/len(Item{}))
	for i := range out {
		out[i] = Item(data)
		data = data[len(Item{}):]
	}
	return out
}

// Buy prices are per lot. The shop raises zero-valued lots to one gp.
func (it Item) Price() int { return max(1, int(binary.LittleEndian.Uint16(it[0x3a:]))) }

// Word numbers used by ITEM3 shops (records.md, town.md and expected-values §1).
var itemWords = [256]string{
	1: "Battle Axe", "Hand Axe", "Bardiche", "Bec De Corbin", "Bill-Guisarme", "Bo Stick", "Club", "Dagger", "Dart",
	"Fauchard", "Fauchard-Fork", "Flail", "Military Fork", "Glaive", "Glaive-Guisarme", "Guisarme", "Guisarme-Voulge", "Halberd", "Lucern Hammer", "Hammer",
	"Javelin", "Jo Stick", "Mace", "Morning Star", "Partisan", "Military Pick", "Awl Pike", "Quarrel", "Ranseur", "Scimitar",
	"Spear", "Spetum", "Quarter Staff", "Bastard Sword", "Broad Sword", "Long Sword", "Short Sword", "Two-Handed Sword", "Trident", "Voulge",
	"Composite Long Bow", "Composite Short Bow", "Long Bow", "Short Bow", "Fine Composite Long Bow", "Light Crossbow", "Sling",
	"Mail", "Armor", "Leather", "Padded", "Studded", "Ring", "Scale", "Chain", "Splint", "Banded", "Plate", "Shield",
	61: "Arrow", 64: "Potion", 66: "Ring", 98: "Figurine", 99: "Flask", 118: "Mirror", 119: "Necklace", 122: "Pearl", 132: "Scarab", 134: "Sphere", 141: "Wings", 148: "Iron", 152: "Holy Symbol", 153: "Holy Water Vial", 156: "Dragon", 157: "Lightning",
	162: "+1", "+2", "+3", "+4", "+5", "of", 172: "Oil", 177: "Silver", 179: "Gold", 180: "Platinum", 185: "Healing", 190: "Jewelled", 195: "Statuette", 197: "Chain", 198: "Pendant", 199: "Broach", 215: "Fine", 218: "Brass", 245: "Diamond", 246: "Emerald", 247: "Opal", 249: "of Tyr", "of Tempus", "of Sune", "Wooden", "+3 vs Undead",
}

// Name prefers the saved display name. Shop stock instead stores up to three
// word indices and a mask hiding properties the party hasn't identified yet.
func (it Item) Name() string {
	if it[0] <= 41 {
		name := strings.TrimSpace(string(it[1 : 1+it[0]]))
		for _, prefix := range []string{"Yes  ", "No   ", "* "} {
			name = strings.TrimSpace(strings.TrimPrefix(name, prefix))
		}
		if name != "" {
			return name
		}
	}
	var words []string
	for n := 0; n < 3; n++ {
		if w := itemWords[it[0x31-n]]; w != "" && it[0x35]&(1<<n) == 0 {
			words = append(words, w)
		}
	}
	if len(words) == 0 {
		return fmt.Sprintf("Item %d", it[0x2e])
	}
	name := strings.Join(words, " ")
	if count := it[0x39]; count != 0 {
		if count > 1 {
			name += "s"
		}
		name = fmt.Sprintf("%d %s", count, name)
	}
	return name
}

// ItemTable holds the shared type definitions from ITEMS, not the party's inventory.
type ItemTable []byte

// Entry skips the two-byte header and returns the definition for this item type.
// An invalid type in an imported record has no definition.
func (table ItemTable) Entry(it Item) []byte {
	off := 2 + 16*int(it[0x2e])
	if off+16 > len(table) {
		return nil
	}
	return table[off : off+16]
}

// Only types 61 and 62 have scroll slots (11 and 12) in ITEMS. Other
// items use the same bytes for charges and properties, not spell ids.
func (it Item) IsScroll() bool { return it[0x2e] == 61 || it[0x2e] == 62 }
