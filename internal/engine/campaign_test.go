package engine

import (
	"hash/crc32"
	"os"
	"slices"
	"strings"
	"testing"

	"pool/internal/model"
)

// Supply compass directions through the normal keyboard loop. A repeated
// direction can be a second bash attempt, or a move after a script interruption.
func walk(t *testing.T, g *game, route string, respond func(*game) string) {
	steps := 0
	g.show = func(g *game) string {
		steps++
		if steps > 200000 {
			t.Fatalf("stalled in %d: %s %v", g.Area, g.mode, g.options)
		}
		switch g.mode {
		case "explore":
			if strings.HasPrefix(route, "!") {
				route = route[1:]
				if key := respond(g); key != "" {
					return key
				}
			}
			if route == "" {
				g.ended = true
				return ""
			}
			x, y, d := g.position()
			t.Logf("area %d (%d,%d) %s", g.Area, x, y, route[:1])
			if route[0] == 'L' {
				route = route[1:]
				return "l"
			}
			if route[0] == 'R' {
				route = route[1:]
				return "e" // encamp
			}
			turn := (strings.IndexByte("NESW", route[0]) - d) & 3
			if turn == 0 {
				route = route[1:]
			}
			return [4]string{"up", "right", "down", "left"}[turn]
		case "turn":
			return "alt-q"
		case "end":
			return ""
		}
		return respond(g)
	}
	g.play()
	if route != "" {
		t.Fatalf("game ended before %s", route)
	}
}

func TestLevelOneCampaign(t *testing.T) {
	t.Run("Defeat", func(t *testing.T) { levelOneCampaign(t, "lux") })
	t.Run("SokalKeep", func(t *testing.T) { levelOneCampaign(t, "shestni") })
}

func levelOneCampaign(t *testing.T, password string) {
	g := newGame(42, nil)
	dice := &recordedDice{state: *g.rng.(*model.Random)}
	g.rng = dice
	// Create human fighters and use Modify for STR, DEX, CON and HP.
	keys := "c"
	inc := strings.Repeat("i", 16)
	for _, name := range []string{"alun", "bart", "carl", "dirk", "erik", "finn"} {
		keys += "c6121y" + name + ".kkma" + strings.Repeat("i", 116) + "nnn" + inc + "n" + inc + "nn" + inc + "ke"
	}
	keys += "b"
	route := "EEEEEEESSSSSSSEWNNNNNNNNEEENENEE" + // armory, then pier
		"EENNNEENNNNNNWW" // Keep courtyard
	rolls, checksum := 35534, uint32(0xc2ce25c1)
	if password == "shestni" {
		// Ferran, boat, Look at the pier and return to the clerk.
		route += "SSSESWSNENWNNNEESSSSSSWWSSSSSLWWWWSWSWWWWWWSSE"
		route += "WNWWWWWWSSSWWNNNSSEENNN" + // four Slums encounters
			"EEEENEEENEEEEWNN!" // return to the fighters' school
		route += "SSWWWSEESSSSSSSSSWENNNNNNNNWWWWWWWW" + strings.Repeat("L", 28) + "!"
		route += "EEEEEEEESSSSSSSSWENNNNNNNNWWWWWWWW!" // rest and return
		route += "WSSSWNNNNNENWESWWWWN!SWWSWWNWWNNEEE!WSWWSWWNNWWESWSNENESSEESSWN!"
		route += "SEENEENEEEEEESSSSSENNNEEEEEEEEESSSSSSSE" + // sell the spoils
			"WNNNNNNNNWWNEEENNSSWWWSEESSSSSSSSSWENNNNNNNNWWWWWWWW!" // train and rest
		route += "WSSSWNNNNNWWWWWSSSSSWWWSWWWWWNNNEWSSSEESSSE!"
		route += "RWNNNEEEESSSSWWWWSSWSWN!"                               // rest before the trolls
		route += "SENENNEEEENNNNWNEEENNNNNEEEEESSSSSENNNEEEEENEENEEENN" + // school
			"SSWWWSEESSSSSSSSSWENNNNNNNNWWNWWSWWWWWW" + // inn
			"WSSSWNNNNNWWWWWSSSSSWWWSESSSSSSEENNESSENNEENEE!SE!" // last fight
		route += "WNWWSWWSSWNNWSSWWNNNNNNWNEEENNNNNEEEEESSSSSENNNEEEEEESE!" // clerk
		rolls, checksum = 36971, 0x51181bc8
	}
	checkpoint := 0
	free := false
	walk(t, g, route, func(g *game) string {
		if g.mode == "explore" {
			checkpoint++
			switch checkpoint {
			case 1:
				checkFirstPromotion(t, g, dice, password, rolls, checksum)
			case 2:
				checkSlumsEntrance(t, g, dice)
			case 3:
				if dice.state != 0x923587f5 {
					t.Fatal("unexpected seed after resting")
				}
			case 4:
				checkSlumsRolls(t, dice, 2563, 0x09dd385e)
			case 5:
				checkSlumsRolls(t, dice, 2602, 0xa915ac02)
			case 6:
				checkSlumsRolls(t, dice, 5793, 0xab0d3ad0)
				checkSlumsParty(t, g, 20, [6]int{10, 25, 8, 14, 14, 14})
			case 7:
				if dice.state != 0x7823223a || g.goldValue() != 11318 {
					t.Fatalf("after training: %08x, %d GP", dice.state, g.goldValue())
				}
			case 8:
				checkSlumsRolls(t, dice, 20369, 0xd8a1ce13)
				checkSlumsParty(t, g, 23, [6]int{9, 17, 27, 22, 15, 22})
			case 9:
				checkSlumsRolls(t, dice, 2215, 0x3474ed8c)
				checkSlumsParty(t, g, 24, [6]int{0, 10, 0, 2, 21, 24})
				for i, name := range []string{"Short Sword", "Fauchard", "Jo Stick"} {
					if it := g.Loot[len(g.Loot)-3+i]; it.Name() != name || it.Price() != []int{4000, 4000, 2000}[i] {
						t.Fatalf("unexpected troll treasure: %s %d GP", it.Name(), it.Price())
					}
				}
			case 10:
				if dice.state != 0xe2de215b {
					t.Fatal("unexpected seed before final Slums fight")
				}
			case 11:
				checkSlumsRolls(t, dice, 1583, 0xa464b82c)
				checkSlumsParty(t, g, 254, [6]int{25, 32, 28, 38, 27, 34})
			case 12:
				if g.Area != 8 || g.Mem[0x4abb] != 255 || g.Mem[0x4ac1] != 2 || g.goldValue() != 9287 {
					t.Fatalf("Slums reward: area %d, flag %d, progress %d, %d GP", g.Area, g.Mem[0x4abb], g.Mem[0x4ac1], g.goldValue())
				}
				g.show = liberationReplay(t, dice, &free)
				return g.show(g)
			default:
				t.Fatalf("unexpected Slums count %d", g.Mem[0x4abb])
			}
			dice.tape = nil
			return ""
		}
		if keys == "" && slices.Contains(g.options, "Rest") {
			keys = "ry" + strings.Repeat("i", 70) + "re"
			if checkpoint == 8 {
				keys = "ry" + strings.Repeat("i", 30) + "re"
			} else if checkpoint == 9 {
				keys = "ry" + strings.Repeat("i", 70) + "h" + strings.Repeat("i", 16) + "re"
			}
		}
		if keys == "" && slices.Contains(g.options, "Sell") && checkpoint == 6 {
			keys = "vl"
			skip, taken := 0, 0
			for _, item := range g.Loot {
				if item.Price() < 600 {
					skip++
					continue
				}
				keys += strings.Repeat("n", skip) + "t."
				skip = 0
				taken++
			}
			keys += "eesnnn" + strings.Repeat("s.", taken) + "ee"
		}
		if keys == "" && slices.Contains(g.options, "Sell") {
			// Buy and ready a long sword, splint mail and shield for each fighter.
			keys = strings.Repeat("b"+strings.Repeat("n", 35)+"b."+strings.Repeat("n", 18)+"b.nnnb.evir.nr.nr.ene", 6) + "e"
		}
		if keys != "" {
			k := keys[:1]
			keys = keys[1:]
			if k != "." {
				return k
			}
		} else if g.Area == 20 && slices.Contains(g.options, "Combat") {
			return "c"
		} else if slices.Contains(g.options, "ATTACK") {
			return "a"
		} else if g.Area == 11 && (strings.Contains(g.text, "DUEL?") || strings.Contains(g.text, "PARTNER")) {
			return "n"
		} else if slices.Contains(g.options, "Train") {
			if checkpoint == 9 {
				keys = "nnty.nty.nty.e"
				return "n"
			}
			if checkpoint == 6 {
				keys = strings.Repeat("y.nt", 5) + "y.e"
				return "t"
			}
			if g.Selected == 0 {
				keys = "ty.e" // train Bart, confirm, acknowledge, exit
				return "n"
			}
			t.Fatalf("unexpected trainee: %s", g.text)
		} else if slices.Contains(g.options, "Parlay") {
			return "p"
		} else if g.mode == "input" {
			word := password
			if g.Mem[0x4aa7] == 254 {
				word = "samosud"
			} else if g.Mem[posX] == 8 && g.Mem[posY] == 10 {
				word = "lux"
			}
			if len(g.input) < len(word) {
				return string(word[len(g.input)])
			}
		}
		return "enter"
	})
	if password != "shestni" {
		checkFirstPromotion(t, g, dice, password, rolls, checksum)
		return
	}
	if !free || g.Area != 8 || g.Mem[0x4aba] != 255 || g.Money[5] != 204 || g.Money[6] != 117 || g.goldValue() != 10192 {
		t.Fatalf("liberation: area %d, flag %d, purse %v", g.Area, g.Mem[0x4aba], g.Money)
	}
	if len(dice.tape) != 5903*4 || crc32.ChecksumIEEE(dice.tape) != 0x86b5bbb0 {
		t.Fatalf("tower to clerk: %d rolls %08x", len(dice.tape)/4, crc32.ChecksumIEEE(dice.tape))
	}
	for i, hp := range []int{16, 42, 39, 47, 6, 51} {
		p := g.Party[i]
		if p.HP != hp || p.Level != 8 || p.XP != []int{189199, 189319, 188913, 189407, 189285, 189121}[i] {
			t.Errorf("%s: level %d, HP %d, XP %d", p.Name, p.Level, p.HP, p.XP)
		}
	}
}

// The recording starts at the clerk. A-F select a duelist and return to
// the school; X leaves and re-enters without fighting. No save is loaded.
func liberationReplay(t *testing.T, dice *recordedDice, free *bool) func(*game) string {
	data, err := os.ReadFile("testdata/liberation.keys")
	if err != nil {
		t.Fatal(err)
	}
	keys := strings.Join(strings.Fields(string(data)), "")
	for i, duel := range "ABCDEF" {
		keys = strings.ReplaceAll(keys, string(duel), "U.y"+string("123456"[i])+".VUUVU")
	}
	keys = strings.ReplaceAll(keys, "X", "VUVU")
	special := map[byte]string{'U': "up", 'V': "down", 'L': "left", 'R': "right", '.': "enter"}
	checkpoint, steps := 0, 0
	return func(g *game) string {
		steps++
		if steps > 50000 {
			t.Fatalf("stalled in area %d: %s %s", g.Area, g.mode, g.text)
		}
		switch g.mode {
		case "auto":
			if g.Area == 7 && !g.fight.Actors[g.fight.Turn].Enemy {
				return " " // leave Quick for the tower
			}
		case "explore", "choice", "move", "turn":
			if strings.Contains(g.text, "PHLAN IS FREE!") {
				*free = true
			}
			if strings.HasPrefix(keys, "!") {
				keys = keys[1:]
				checkpoint++
				// DOS checkpoints: Stojanow Gate, its victory, tower stairs.
				if dice.state != []model.Random{0x4f95abdc, 0xd2867153, 0x1ec692ef}[checkpoint-1] {
					t.Fatalf("checkpoint %d: seed %08x", checkpoint, dice.state)
				}
				if checkpoint == 2 && (len(dice.tape) != 4251*4 || crc32.ChecksumIEEE(dice.tape) != 0xc9d85ba2) {
					t.Fatalf("gate: %d rolls %08x", len(dice.tape)/4, crc32.ChecksumIEEE(dice.tape))
				}
				dice.tape = nil
			}
			if keys == "" {
				if g.mode != "explore" || checkpoint != 3 {
					t.Fatalf("unexpected end: %s %s", g.mode, g.text)
				}
				g.ended = true
				return ""
			}
			k := keys[0]
			keys = keys[1:]
			if key := special[k]; key != "" {
				return key
			}
			return string(k)
		}
		return "enter"
	}
}

func checkSlumsParty(t *testing.T, g *game, wins int, health [6]int) {
	t.Helper()
	if int(g.Mem[0x4abb]) != wins {
		t.Fatalf("expected %d Slums victories", wins)
	}
	for i, hp := range health {
		if p := g.Party[i]; p.HP != hp || p.Dead {
			t.Errorf("%s: %d HP, dead %v, DOS %d HP", p.Name, p.HP, p.Dead, hp)
		}
	}
}

// Reload DOS from matching saves between legs: it leaves declined coins
// behind, while Go pools them and slows the lead fighter under their weight.
func checkSlumsRolls(t *testing.T, dice *recordedDice, rolls int, checksum uint32) {
	t.Helper()
	if got := crc32.ChecksumIEEE(dice.tape); len(dice.tape) != rolls*4 || got != checksum {
		t.Fatalf("Slums: %d rolls %08x, DOS %d rolls %08x", len(dice.tape)/4, got, rolls, checksum)
	}
}

func checkSlumsEntrance(t *testing.T, g *game, dice *recordedDice) {
	t.Helper()
	// DOS loaded the rested party at the Slums entrance (seed fc938c64).
	if len(dice.tape) != (31+28128)*4 || crc32.ChecksumIEEE(dice.tape[31*4:]) != 0x1eee15d9 || g.Mem[0x4abb] != 15 {
		t.Fatalf("Slums: %d rolls, %d victories", len(dice.tape)/4, g.Mem[0x4abb])
	}
	for i, hp := range []int{0, 8, 0, 7, 0, 5} {
		if p := g.Party[i]; p.HP != hp || p.Dead {
			t.Errorf("%s: %d HP, dead %v, DOS %d HP", p.Name, p.HP, p.Dead, hp)
		}
	}
}

func checkFirstPromotion(t *testing.T, g *game, dice *recordedDice, password string, rolls int, checksum uint32) {
	t.Helper()
	// The DOS recordings begin at (13,1) facing east, after creation,
	// shopping and 32 moves. The exported party's RNG state was b27394d6.
	const beforePier = 724
	if got := len(dice.tape)/4 - beforePier; got != rolls {
		t.Fatalf("%d rolls since pier, DOS %d", got, rolls)
	}
	if got := crc32.ChecksumIEEE(dice.tape[4*beforePier:]); got != checksum {
		t.Fatalf("rolls %08x, DOS %08x", got, checksum)
	}
	if password == "shestni" {
		// DOS resumed from its own saves at the clerk and after two fights.
		for n, want := range map[int]uint32{27800: 0xd6caf84c, 32519: 0x75f5b404} {
			if got := crc32.ChecksumIEEE(dice.tape[4*beforePier : 4*(beforePier+n)]); got != want {
				t.Errorf("rolls through %d: %08x, DOS %08x", n, got, want)
			}
		}
		if p := g.Party[1]; p.Level != 2 || p.THAC0 != 16 || g.Mem[0x4abb] != 4 {
			t.Fatalf("Bart level %d THAC0 %d, Slums victories %d", p.Level, p.THAC0, g.Mem[0x4abb])
		}
	}
	for i, p := range g.Party {
		hp, xp := 0, 64
		if password == "shestni" {
			hp, xp = [6]int{0, 23, 5, 1, 7, 14}[i], 2066
			if i == 0 {
				xp = 0
			}
		}
		if p.HP != hp || p.XP != xp {
			t.Errorf("%s: HP %d XP %d, DOS HP %d XP %d", p.Name, p.HP, p.XP, hp, xp)
		}
	}
}

func TestTowerCampaign(t *testing.T) {
	t.Run("DOSDefeat", func(t *testing.T) { towerCampaign(t, false) })
	t.Run("Liberation", func(t *testing.T) { towerCampaign(t, true) })
}

func towerCampaign(t *testing.T, upgraded bool) {
	// The fixed route needs a patrol schedule that doesn't displace the party.
	g := newGame(95, nil)
	// A late-game fixture: six fighters with the slot B leader's equipment,
	// advanced to the level cap. No map, combat or quest state is seeded.
	fighter := *g.Party[0]
	if upgraded {
		// The winning fixture carries a cloak, plate, shield and long sword
		// from the treasure archives. Ready them only at the tower stairs.
		for _, item := range []model.Item{model.DecodeItems(library.Record("item", 2, 3))[1], model.DecodeItems(library.Record("item", 4, 29))[7],
			model.DecodeItems(library.Record("item", 3, 27))[2], model.DecodeItems(library.Record("item", 5, 35))[0]} {
			item[0x34] = 0
			fighter.Items = append(fighter.Items, item)
		}
	}
	for _, p := range g.Party {
		name := p.Name
		*p = fighter
		p.Name, p.Items = name, slices.Clone(fighter.Items)
		for p.Level < 8 {
			g.promote(p, classBits[2])
		}
	}
	g.text = ""
	dice := &recordedDice{state: *g.rng.(*model.Random)}
	g.rng = dice
	route := "W" + "WSSSWNNNNNWWWWWSWWNWWWWWSSWW" + // Slums
		"WWWWWSWWWWWNWWWWWW" + "WNWNWWNNN" + // Kuto's Well and Podal Plaza
		"NWWWWNNNNNENNNNEEN" + "NNNWWWWWWWWNNNNNNNNNNNNN" + // gate and old city
		"NNNNNNNE" + "EEEEEEESSSSSSEESE" + "NNNWSSWS" // castle and tower
	if upgraded {
		route += "EEEESE" // return to the clerk
	}
	wins, frames := 0, 0
	towerEnd := 0
	free, defeated := false, false
	walk(t, g, route, func(g *game) string {
		if g.Area == 7 && g.fight != nil && g.fight.Done && !g.fight.Won {
			defeated = true
		}
		if g.mode == "ending" {
			frames++
			return ""
		}
		if g.fight != nil && g.fight.Won && g.Area == 7 {
			wins++
			towerEnd = len(dice.tape)
			if wins > 2 || !strings.Contains(g.fight.Log, []string{"receives 10068\n", "receives 1835\n"}[wins-1]) {
				t.Fatalf("tower victory %d: %s", wins, g.fight.Log)
			}
		}
		if strings.Contains(g.text, "PHLAN IS FREE!") {
			free = true
		}
		if strings.Contains(g.text, "DOWN THESE STAIRS") && g.Mem[posX] == 5 {
			if upgraded {
				for _, p := range g.Party {
					for _, i := range []int{10, 11, 12, 13, 8} { // equipment and Potion of Speed
						if err := p.Ready(i); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
			return "n"
		}
		if len(g.options) > 2 && g.options[2] == "ATTACK" {
			return "a"
		}
		if g.Area != 7 && g.Area != 9 && slices.Contains(g.options, "Flee") {
			return "f"
		}
		return "enter"
	})
	// The DOS save starts at the west gate, one d6 after the opening tour.
	if !upgraded {
		trace := dice.tape[4:]
		if !defeated || !g.Party[5].Dead || len(trace) != 9619*4 || crc32.ChecksumIEEE(trace) != 0xe5e4a22f {
			t.Fatalf("tower defeat %v, Carry dead %v, %d rolls, CRC %08x", defeated, g.Party[5].Dead, len(trace)/4, crc32.ChecksumIEEE(trace))
		}
		return
	}
	if wins != 2 || frames != 156 || !free || g.Area != 8 || g.Mem[0x4aba] != 255 || g.Money[5] != 263 || g.Money[6] != 105 {
		t.Fatalf("wins %d frames %d free %v area %d commission %d purse %v", wins, frames, free, g.Area, g.Mem[0x4aba], g.Money)
	}
	// DOS: 6,064 calls to the stairs, then 6,440 from the upgraded save.
	trace := dice.tape[4:towerEnd]
	if len(trace) != 12504*4 || crc32.ChecksumIEEE(trace) != 0x5aae2a6e {
		t.Errorf("tower victory: %d rolls, CRC %08x", len(trace)/4, crc32.ChecksumIEEE(trace))
	}
	for i, hp := range []int{0, 0, 26, 48, 0, 0} {
		if p := g.Party[i]; p.HP != hp {
			t.Errorf("%s: %d HP, DOS has %d", p.Name, p.HP, hp)
		}
	}
}

func TestSokalCommission(t *testing.T) {
	g := newGame(42, nil)
	route := "EENEEEEEEEENENEEEE" + "NNNEENNNNNNWWSSSESWS" + "NENWNNNEESSSSSSWWSSSSS" + "WWWWSWSWWWWWWSSE"
	walk(t, g, route, func(g *game) string {
		if g.mode == "choice" {
			t.Log(g.text, g.options)
		}
		if slices.Contains(g.options, "Parlay") {
			return "p"
		}
		if g.mode == "input" {
			word := "lux"
			if g.Mem[0x4aa7] == 254 {
				word = "samosud"
			}
			if len(g.input) < len(word) {
				return string(word[len(g.input)])
			}
		}
		return "enter"
	})
	if g.Mem[0x4aa7] != 255 || g.Mem[0x4ac1] != 1 || g.Money[4] != 1646 || g.Money[6] != 8 {
		t.Fatalf("commission %d progress %d", g.Mem[0x4aa7], g.Mem[0x4ac1])
	}
}
