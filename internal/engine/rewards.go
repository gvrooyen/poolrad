package engine

import (
	"slices"

	"pool/internal/model"
)

func treasureXP(coins [7]int, loot []model.Item) int {
	xp := coins[0]/200 + coins[1]/20 + coins[2]/2 + coins[3] + 5*coins[4] + 250*coins[5] + 2200*coins[6]
	for _, it := range loot {
		xp += 400 * max(0, int(int8(it[0x32])))
	}
	return xp
}

func (b *Battle) victoryShare() int {
	if b.duel {
		b.coins, b.loot = [7]int{}, nil
		for _, a := range b.Actors {
			if !a.Enemy && !a.ran {
				return 100 * a.Level
			}
		}
		return 0
	}
	xp, receivers := 0, 0
	for _, a := range b.Actors {
		if a.ran {
			continue
		}
		if !a.Enemy {
			if a.HP > 0 && !a.Active(36) {
				receivers++
			}
			continue
		}
		xp += a.Reward
		for i, n := range a.Money {
			b.coins[i] += n
		}
		if b.noLoot {
			continue
		}
		// The DOS inventory list is built head-first from the monster record.
		// Its order determines when the eight-item cutoff stops loot rolls.
		for _, it := range slices.Backward(a.Items) {
			if it[0x3a] == 0 && (len(b.loot) >= 8 || b.roll(1, 10) > 3) {
				continue
			}
			it[0x34] = 0
			b.loot = append(b.loot, it)
		}
	}
	return (xp + treasureXP(b.coins, b.loot)) / max(1, receivers)
}
