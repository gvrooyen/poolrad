package magic

import "pool/internal/model"

func Helpless(a *model.Character) bool {
	return a.Sleeping > 0 || a.Active(23) || a.Active(49) || a.Active(27) || a.Effects[34].Power > 1
}

func Speed(a *model.Character, rate int) int {
	if a.Active(48) {
		return rate * 2
	}
	if a.Active(55) {
		return rate / 2
	}
	return rate
}

func ArmorClass(a *model.Character) int {
	ac := a.AC
	if a.Active(19) {
		ac = min(ac, 3)
	}
	if a.Active(38) {
		ac += 4
	}
	if a.Active(34) {
		ac += 2
	}
	return ac
}

func RollModifier(a *model.Character) int {
	n := 0
	if a.Active(38) {
		n -= 4
	}
	if a.Active(44) {
		n -= 4
	}
	if a.Active(42) {
		if a.Effects[42].Enemy == a.Enemy {
			n++
		} else {
			n--
		}
	}
	return n
}
