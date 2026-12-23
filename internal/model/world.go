package model

// World uses the same layout for live actors and their saved Character records.
// The engine supplies the actor type so the model never needs combat pointers.
type World[A any] struct {
	Mem            [65536]uint16 // ECL memory, including quest flags and modified scripts
	Area, Selected int
	Walls          [3]int
	Geo            []byte
	Party          []*A
	Money          [7]int
	Loot           []Item
	Combat         *CombatReplay[A]
}

// CombatReplay records how to reach a prompt from the preceding exploration
// command. Start and End bracket the exact sequence of random rolls.
type CombatReplay[A any] struct {
	Command, Prompt string
	Start, End      Random
	Rest, Speed     int
	Enemies         []*A
	Stock           []Item
	Coins           [7]int
	Inputs          []CombatInput
}

type CombatInput struct{ Mode, Key string }

// Random is the saved Turbo Pascal generator state. Random(word) takes the
// remainder of the high word even for non-power-of-two dice (START.EXE 6bf4).
type Random uint32

func (s *Random) Intn(n int) int {
	*s = *s*0x08088405 + 1
	if n == 0 {
		return 0
	}
	return int(*s>>16) % n
}
