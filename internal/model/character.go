// Package model defines the records shared by the game rules, renderer and
// save files. It has no dependency on the game loop or the DOS installation.
package model

// Character is the persistent part of a party member, NPC or monster.
// Keep the exported field names stable: Go saves match them by name.
type Character struct {
	Name                         string
	Race, Gender, Age, Alignment int
	Look                         Appearance
	Icon                         int

	Class, ClassMask, Level, XP int
	Levels                      [8]int // per class, including each class of a multiclass character
	Cleric, Mage                int
	Stats                       [7]int // six abilities followed by exceptional strength
	Saves                       [5]int
	Skills                      [8]int
	Money                       [7]int
	Items                       []Item

	HP, MaxHP, AC, THAC0, Dex, SaveBonus int
	X, Y, Size, Move                     int
	Dice, Sides, Bonus, Attacks          [2]int // attack routines; Attacks counts half-attacks
	Kind, Reward, Morale, Undead         int
	Traits                               [256]bool
	Enemy, Controlled, Guarding          bool
	ImmuneSleep, Poisoned, Dead, Stoned  bool
	Sleeping, Drained, LostHP            int

	Spells  [21]byte // the high bit marks a spell awaiting preparation
	Known   [57]bool
	Slots   [6]int
	Effects [57]Enchantment

	// Preserve unmodelled DOS fields when exporting an imported character.
	DOSRecord, DOSExtras []byte
}

// Appearance selects portrait parts and the combat icon's six colour pairs.
type Appearance struct {
	Head, Body, IconHead, Weapon, Size int
	Colors                             [6]byte
}

// Enchantment lasts for Minutes (zero means absent, -1 until dispelled).
// Old and Percent restore attributes changed by the spell.
type Enchantment struct {
	Minutes, Power, Images int
	Old, Percent           int
	Enemy                  bool
}

// NaturalAttack reads the unarmed attack before equipment modifies the damage dice.
func (a *Character) NaturalAttack() (dice, sides, bonus int) {
	if d := a.DOSRecord; len(d) > 0xa7 {
		return int(d[0xa3]), int(d[0xa5]), int(int8(d[0xa7]))
	}
	return 1, 2, 0 // newly created PCs
}

func (a *Character) Active(id int) bool { return a.Effects[id].Minutes != 0 }
