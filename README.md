# Pool of Radiance in Go

Welcome back to Phlan! This is a hobby remake of the engine behind SSI’s 1988 DOS game *Pool of Radiance*. You can roll a party of first-level adventurers, take your first commission at City Hall and play all the way through the liberation of the city.

**You’ll need a valid copy of the original DOS game.** This repository contains the Go engine. You supply the game files, including the artwork, maps, monsters and adventure scripts.

![The original Pool of Radiance title artwork with the Go engine’s start menu](docs/screenshots/title.png)

## Getting started

Install Go 1.24 or newer, a C compiler, `pkg-config` and the SDL2 development files. On Debian or Ubuntu, the packages for the last three are `build-essential`, `pkg-config` and `libsdl2-dev`.

From the repository root, point the game at your DOS installation. It can be read-only, and filenames can be upper or lower case.

```sh
go run ./cmd/poolrad -data /path/to/your/dos/game
```

Alternatively, put your `.dax` archives, `items` and `start.exe` in `data/` and run `go run ./cmd/poolrad`. The engine reads the wilderness map from `start.exe` unless you already have `wilderness.map` there. It never executes DOS code. The map offset may differ in other releases.

The game creates `saves/` in the directory you launch it from. **Upgrading?** Move your existing `phlan*.gob` files into `saves/`. Keep DOS saves with the original game files for **Import**.

## Your first commission

Choose **Create Party** on the title screen. Press **C** for each new adventurer, then **B** when your party of one to six is ready. The title screen’s **Begin** shortcut is for an existing party in DOS slot B. You don’t need any old saves to start fresh.

Your new recruits arrive with gold and empty hands. Buy weapons and armour in New Phlan, ready them in **View → Items**, and give your spellcasters time to memorise their spells in camp. Then pay the council clerk a visit.

| The clerk’s first job | Across the boundary into the Slums |
| --- | --- |
| ![The council clerk asks the party to clear the Slums](docs/screenshots/commission.png) | ![First-person view down a narrow street as the party enters the Slums](docs/screenshots/slums.png) |

Use **↑** to walk, **←** and **→** to turn, and **↓** to turn around. Press **A** for the area map or **E** to make camp. The commands along the bottom of the screen change as you play. **Esc quits without saving.**

The [player and developer guide](docs/guide.md) covers the rest, from training a multiclass character to aiming a spell without putting your own party to sleep.

## Keeping the Gold Box feel

The original adventure scripts still decide what the clerk says, what waits behind a door and when you’ve earned a reward. A Go interpreter reads those scripts from your game archives. The movement, combat and spell rules are written in Go, so you can read and change them yourself.

The portraits, combat icons and even the little 8×8 letters come from the DOS archives. When a fight breaks out, the engine uses the walls and doors around you to build the battlefield. The alley you just walked down can become a useful choke point.

| A surprise in the Slums | Picking a target for Sleep |
| --- | --- |
| ![A bugbear leading a party of goblins surprises the adventurers](docs/screenshots/ambush.png) | ![Tarry aims Sleep at a goblin guard on the tactical map](docs/screenshots/sleep.png) |

Accuracy matters even when the computer makes a questionable move. The goal is to reproduce the original AI’s decisions, quirks included. The engine uses the same Turbo Pascal random number generator as the DOS game, so we can compare individual rolls as well as who won a fight.

We played a party from level one through the final reward in Go and compared sections of that journey against DOS from matching saves. All 4,251 random calls at Stojanow Gate matched, as did the 5,903 from the tower stairs through the return to the clerk. That’s a useful check on the rules, though it doesn’t cover every side quest, spell effect or possible party. The [comparison notes](docs/guide.md#limits-and-credits) explain what’s still approximate.

## Quality-of-life additions

Long battles and short evenings can coexist. **F5** quicksaves and **F9** brings you back. For a save you want to keep, use **F2** to pick one of ten slots, A–J, and **F3** to load it.

| Quicksaving mid-move | Keeping a separate save |
| --- | --- |
| ![Darren has 11 movement points left and the footer confirms Game saved](docs/screenshots/combat-quick.png) | ![The save menu offers ten slots and arrow-key selection](docs/screenshots/combat-slots.png) |

You can save whenever combat waits for input, even halfway through a move or while choosing a spell target. Press **Space** to take control back from Quick first. Loading returns you to the same prompt. Keep an exploration save before upgrading: combat saves replay your inputs behind the scenes and depend on the same rules and data.

Other conveniences you’ll find along the way:

- Manage your roster in one place. Review, modify or drop characters before setting out.
- Navigate menus with the arrows and **Enter**, or use the familiar letter shortcuts. In combat, **Enter** on the main menu approaches and attacks the nearest reachable foe.
- Spend gold from a shared party purse. The game also collects treasure that DOS would let you leave behind, so watch your encumbrance.
- Choose **Import** to bring over a DOS world save or start a new campaign with just the characters. **F4** exports a separate DOS copy during exploration. See the [transfer instructions](docs/guide.md#transfer-a-saved-game) before moving a party back.
- Resize the window, toggle PC speaker effects with **Ctrl-S**, or run `go run ./cmd/poolrad -square-pixels` if you prefer square pixels to the default 4:3 display.

## Curious about the code?

![Tarry chooses spells to memorise beside the campfire at Sokal Keep](docs/screenshots/spellbook.png)

For a look behind the campfire, start with [spell preparation](internal/magic/preparation.go). For a monster’s view of the battlefield, try [target selection](internal/ai/target.go). The [engine guide](docs/guide.md#change-the-rules) points to the other rules and explains how to replay the opening quests.

Want to check a rule change? The [campaign replay](docs/guide.md#replay-the-complete-campaign) creates six fighters and plays through to the liberation of Phlan. It runs without opening a window or loading a saved party. Put your DOS files in `data/` or set `PHLAN_DATA` to the absolute path of your installation, then run:

```sh
go test ./internal/engine -run '^TestLevelOneCampaign$' -count=1
```

## Licence and credits

The Go engine and its documentation are available under the [MIT License](LICENSE). This licence does not cover the original *Pool of Radiance* game files or the artwork shown in the screenshots. Those rights remain with their respective owners.

Thanks to the authors of the [GoldBox Rerolled specifications](https://github.com/tgreaves/goldbox-rerolled/tree/906447a336379111704ae7f8e7c09f78ca21f58b/spec/A-games/engine) for documenting the formats and rules. See the [third-party licence](THIRD_PARTY_LICENSE).
