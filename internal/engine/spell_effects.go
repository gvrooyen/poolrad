package engine

import (
	"fmt"

	"pool/internal/audio"
	"pool/internal/magic"
	"pool/internal/model"
)

func (b *Battle) applyMagic(a, t *Actor, id, level int) {
	s := magic.Spells[id]
	e := model.Enchantment{Minutes: s.Minutes + s.MinutesPerLevel*level, Power: level, Enemy: a.Enemy}
	if e.Minutes == 0 {
		e.Minutes = -1
	}
	t.removeMagic(id)
	switch id {
	case 3:
		heal := min(t.MaxHP-t.HP, b.roll(1, 8))
		if t.HP == 0 && !b.camp {
			t.recovery = heal
			t.bleeding = 0
		} else {
			t.HP += heal
		}
		b.Log = fmt.Sprintf("%s heals %s +%d", a.Name, t.Name, heal)
		return
	case 10:
		e.Enemy, t.Enemy = t.Enemy, a.Enemy
	case 12, 35:
		t.removeMagic(12)
		t.removeMagic(35)
		e.Old, e.Percent = t.Stats[0], t.Stats[6]
		if id == 12 {
			t.changeStrength(18, [6]int{0, 1, 51, 76, 91, 100}[min(6, level)-1])
		} else {
			sides := 6
			if t.Class == 5 {
				sides = 4
			} else if t.Class == 2 {
				sides = 8
			}
			str, pct := e.Old+b.roll(1, sides), e.Percent
			if str > 18 && t.Class == 2 {
				pct = min(100, pct+10*(str-18))
			}
			t.changeStrength(min(18, str), pct)
		}
	case 13:
		t.removeMagic(12)
		return
	case 14:
		e.Old = t.Stats[5]
		t.Stats[5] = min(25, e.Old+b.roll(2, 4))
	case 21:
		t.Sleeping = e.Minutes
		b.Log = t.Name + " falls asleep"
	case 26:
		t.HP = max(t.HP, 1)
		t.bleeding = 0
	case 28:
		var hammer model.Item
		hammer[0x2e], hammer[0x31], hammer[0x32], hammer[0x3e] = 20, 20, 1, 0x89
		hammer[0] = byte(copy(hammer[1:], "Spiritual Hammer"))
		t.Items = append(t.Items, hammer)
		if err := t.Ready(len(t.Items) - 1); err != nil {
			t.Items = t.Items[:len(t.Items)-1]
			b.Log = err.Error()
			return
		}
	case 32:
		e.Images = b.roll(1, 4)
	case 34:
		b.breathe(t)
		return
	case 36:
		e.Enemy, e.Old = t.Enemy, t.Undead
		t.Enemy, t.Dead, t.Undead, t.HP = a.Enemy, false, 2, max(1, t.MaxHP)
	case 37:
		t.removeMagic(38)
		return
	case 39:
		t.removeMagic(40)
		return
	case 40:
		e.Minutes = 10 * b.roll(1, 6)
	case 41, 46:
		for other, old := range t.Effects {
			if old.Minutes == 0 {
				continue
			}
			diff := level - old.Power
			if b.roll(1, 100) <= 50+max(5*diff, 2*diff) {
				t.removeMagic(other)
			}
		}
		return
	case 43:
		if t.Active(44) {
			t.removeMagic(44)
			return
		}
		for i := range t.Items {
			if t.Items[i][0x36] != 0 {
				t.Items[i][0x36] = 0
				break
			}
		}
		return
	case 48, 55:
		opposite := 48 + 55 - id
		if t.Active(opposite) {
			t.removeMagic(opposite)
			return
		}
		if id == 48 {
			t.Age++
		}
	case 56:
		class, cost := -1, 0
		for c, l := range t.Levels {
			if l > 0 && l+1 < len(thresholds[c]) && (class < 0 || thresholds[c][l+1] < cost) {
				class, cost = c, thresholds[c][l+1]
			}
		}
		if class < 0 {
			return
		}
		gain := t.LostHP / t.Drained
		t.changeLevels(classBits[class], 1)
		t.XP = max(t.XP, cost)
		t.HP += gain
		t.MaxHP += gain
		return
	}
	t.Effects[id] = e
	audio.Play(audio.Enchantment)
	b.effect(t, 9)
}
