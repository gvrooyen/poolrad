# Player and developer guide

[Back to the README and installation instructions](../README.md)

## Starting a game

Choose **Create Party** for new level-one characters, **Begin** for the party from DOS slot B, **Load** for the quicksave or **Slots** for a Go save. The game leaves DOS saves untouched. Run all commands in this guide from the repository root.

The default display stretches the original 320×200 proportions to 4:3. Run `go run ./cmd/poolrad -square-pixels` to turn off that correction. The game synthesizes PC speaker effects and runs silently when SDL cannot open an audio device. This DOS release has no music.

Start a new adventure if your Go save predates the spellbook system. Those saves lack the character spell lists and slot limits.

| Keys | Action |
| --- | --- |
| Up, Left, Right, Down | Walk forward, turn left, turn right, turn around |
| Arrows, Enter, letters or numbers | Highlight and select a menu option |
| A, L, S | Area map, look, search |
| V, E | View the selected character, encamp |
| N, I, J in View | Next character, inventory, quest journal |
| Up, Down, R in inventory | Select an item and ready or unready it |
| F2, F3 | Save or load Go slots A–J during exploration or combat |
| F4 | Export a new DOS save during exploration |
| F5, F9 | Replace or restore the quicksave `saves/phlan.gob` |
| Ctrl-S | Toggle sound |
| Esc | Quit without saving |

F2, F3, F5 and F9 work whenever combat waits for your input, including Move, Aim, spell selection and inventory. During Quick, press Space to regain control first. Load a combat save from the title screen or while playing. The game silently replays the encounter from the preceding exploration command, using the saved random state and inputs to return to the same prompt. Changes to the rules or game data can invalidate combat saves, so keep a separate exploration save before upgrading.

## Transfer a saved game

Choose **Import** (I) at the title screen to open **Import DOS Save**. A full slot needs `SAVGAMH.DAT` and matching `CHRDATH1.SAV`, `.ITM` and `.SPC` files for each party member (example: H). Without the world file, the imported party starts a new campaign. Use the slot letter or arrows and Enter. X or Backspace cancels.

F4 creates a separate `saves/dos-export-*` directory. Copy its contents into a **spare copy** of the DOS installation using an empty slot. Go pools money and exports it starting with the first character. Claim loot before transferring. Keep a Go save as well: some active effects, NPCs and calculated stats may differ in DOS. A New Phlan save went from Go to DOS and back with the correct party, position, time and facing. Other areas have not been checked in DOS.

## Create a party and train

Press C on the title screen, then C for each adventurer. Select race, gender, class and alignment with the arrow keys and Enter. N rerolls abilities, HP and gold. Y accepts the roll. Enter a unique name of up to 15 characters. Choose a portrait and combat icon, using K to keep each. Modify lets you change abilities and HP with the arrow keys before starting. K keeps your edits and E cancels them.

Use B to begin with one to six characters. They start with pooled gold and no equipment. Buy gear in New Phlan and prepare spells before visiting the Slums. Save after the introductory tour to keep the party. V then S shows the selected character's sheet.

Experience includes monster rewards and treasure. Single-class characters with a primary ability above 15 earn a 10% bonus. Multiclass characters split each award between their classes. Visit the training school for the class you want to advance. Each session costs 1,000 GP from the party purse. As in DOS, asking to train can trim excess XP to just below the following level, even if you decline.

## Prepare and cast spells

Press E to camp, N to select a character and M for Magic. Choose M to memorize known spells or S to copy from a scroll. Use N/P to change pages, 1–4 to select, then E and Y to confirm. Rest with R and accept the suggested time with R. D shows effects and remaining spells. C casts a spell in camp.

Readied scrolls appear under Cast when no memorized copy remains. A mage may need Read Magic first. Quick never spends scrolls. Taking damage before a spell finishes interrupts it and costs the copy. Shield blocks Magic Missile, and area spells such as Fireball can hurt allies.

## Fight a battle

| Keys | Action |
| --- | --- |
| M, then arrows or keypad | Move or attack an adjacent foe. Use 1, 3, 7 and 9 for diagonals. E leaves movement mode. |
| Enter on the main battle menu | Approach and attack the nearest reachable foe |
| V | Ready equipment. For a bow, ready both the bow and arrows. |
| A or C | Aim a weapon or cast a spell. C toggles the view back to the attacker when aiming a weapon. For spells, select with N/P and confirm with C. N/P cycle targets, T confirms, E cancels. |
| T on the main battle menu | Turn undead once per battle as a cleric |
| D | Guard, delay, quit the turn, bandage a dying ally or change combat speed |
| Q or Alt-Q | Automate this character or the entire party. Space returns control. |
| Alt-M | Toggle automatic spellcasting for the party. Starts off each battle. |

Walking away from an adjacent enemy can provoke an attack. Guard lets a character strike an enemy that moves into reach. A dying character loses one hit point per round and dies at −10. Bandage stops the loss without restoring hit points.

## Change the rules

The [command](../cmd/poolrad/main.go) parses the launch options and starts [the engine](../internal/engine). The engine runs the game loop, interprets adventure scripts in `ecl.go` and handles the screens. It also coordinates actions that need live game state, such as taking a combat turn, resolving a spell or visiting a shop.

To change a rule, start with the package that makes the decision:

- [world](../internal/world) reads walls, unlocks both sides of doors and checks wilderness travel. The engine’s `world.go` handles player choices and runs the scripts for each step.
- [combat](../internal/combat) turns dungeon maps and wilderness tiles into battlefields, finds deployment positions and checks lines of sight. The engine’s `deployment.go` fits creatures into those positions in roster order.
- [ai](../internal/ai) ranks targets, scores weapons and shields, and defines movement orders and spell priorities. The engine’s `ai.go` runs the turn and makes the random draws.
- [magic](../internal/magic) defines spells, calculates enchantment modifiers and schedules scroll copying and memorization. The engine’s `campmagic.go` advances the clock and handles interruptions.

These packages provide the records, game data and presentation:

- [model](../internal/model) defines characters, inventory, world state and combat replay records. The engine adds live targeting and turn state to each character. `native_save.go` keeps those temporary fields out of saves, and `dos_save.go` handles transfers to and from DOS.
- [assets](../internal/assets) finds DOS files, unpacks DAX records and reads the wilderness map.
- [graphics](../internal/graphics) decodes EGA images and animation frames. The engine’s `view.go` assembles the scene and `screen.go` draws text from `8x8d1.dax`, record 201. No installed font is needed.
- [audio](../internal/audio) synthesizes the PC speaker effects and sends them to SDL.

Run `go run ./cmd/poolrad` after editing. You can build the binary without any DOS files using `go build ./cmd/poolrad`. To run the engine tests or demo with an external installation, set `PHLAN_DATA` to its absolute path.

## Replay the complete campaign

This is the first check to run after changing the rules. It needs the [original game files](../README.md#getting-started) but no saved characters. If you keep the files outside `data/`, set `PHLAN_DATA` to the same absolute directory you pass to `-data` when playing.

```sh
go test ./internal/engine -run '^TestLevelOneCampaign$' -count=1
```

The test feeds keyboard inputs to the Go engine without opening a window. Add `-v` to see the route and both outcomes. **Defeat** checks a loss at Sokal Keep. **SokalKeep** is the winning branch and continues all the way to the council clerk’s final reward.

The [campaign test](../internal/engine/campaign_test.go) starts with seed 42. It creates six human fighters, uses Modify during creation, buys equipment and frees Sokal Keep. After the party clears the Slums and collects its reward, the test reads [the remaining keystrokes](../internal/engine/testdata/liberation.keys). Those include 992 arena victories and a switch from Quick to manual control in the tower. All six fighters finish at level eight.

### What a passing replay tells you

The Go campaign runs continuously. The DOS reference runs started from matching saves between segments. The test compares the number of random calls and a checksum of their results and bounds, so even a victory can fail the test if the engine used different rolls.

| Checkpoint | What the test checks |
| --- | --- |
| Sokal Keep | 35,534 rolls on the losing branch and 27,800 through the clerk on the winning branch |
| Slums | All 25 victories across several recordings, plus the clerk’s reward |
| Stojanow Gate | 4,251 rolls and the random state after victory |
| Tower stairs to the clerk | 5,903 rolls, the liberation flag, party funds and each fighter’s HP, level and XP |

The comparison doesn’t cover every arena duel or side quest. If a checkpoint fails, start with the first mismatch. An extra random draw during terrain generation can change the entire fight that follows.

## Replay the opening quests

The full suite and highlights video require the specific experienced party used during development (`chrdatb1` through `chrdatb6`, both `.sav` and `.itm`). Those files are not included. If you don’t have them, use the [complete campaign replay](#replay-the-complete-campaign) instead.

```sh
go test -count=1 ./...
sh scripts/demo.sh highlights.mp4
```

The second command requires FFmpeg with libx264 and a new output filename. It records `TestJourney` using a fixed random seed and keyboard inputs, then cuts the footage to highlights. The replay accepts the commissions, fights in the Slums and at Sokal Keep, and prepares spells in camp. It does not finish either quest. If you change the pacing or encounters, check the input sequence in `internal/engine/journey_test.go` and the frame numbers in `scripts/demo.sh`.

## Combat and DOS comparisons

Combat uses a 50×25 battlefield with a scrolling 7×7 view. [Dungeon terrain](../internal/combat/field.go) comes from the surrounding GEO walls and doors. [Outdoor terrain](../internal/combat/wilderness.go) depends on the current overland tile. In the engine, `tactics.go` handles reactions and morale, and `missiles.go` checks range, line of sight and ammunition.

Creatures occupy 1×1, 1×2, 2×1 or 2×2 cells according to their monster records. Monsters, NPCs and Quick pick randomly from a distance-sorted list, remember targets even behind walls and try one of six movement orders. Only the manual Enter shortcut uses shortest-path pursuit. `ai_magic.go` checks readied powers before queued spells, turning and new spells. During Quick, 2 also toggles magic.

`go test ./internal/engine -run 'TestAI|TestOgreRoom'` checks individual decisions and the six-orc and ogre encounter. With `start.exe` present, a test also compares 67 spell and item priority records against its data bytes. Exact DOS parity is unverified for crowded deployment, reactions, item charges, interrupted casting and monster effects. The AI can use readied wands and potions and pick multiple Hold Person targets. Manual casting still selects one Hold Person target and has no Use command.

Go uses this DOS edition's Turbo Pascal random generator. `go run ./cmd/poolrad -seed 42` sets its starting state instead of reading the clock. `TestOgreRoom` starts after the recorded slot I title and load rolls (`0xe0a11820`). It compares all 1,650 monster loading, terrain and battle rolls against a checksum of the DOS recording, then checks the party's HP and XP.

`TestTowerCampaign` compares the sequence of random bounds and results against recordings from an instrumented DOS copy. Six level-eight fighters start with the slot B leader's equipment. From the west gate after the tour (RNG state `0x559ce9f2`), they cross the Slums and Stojanow Gate. The two runs share the first 6,064 calls up to the tower stairs.

- `DOSDefeat` matches all 9,619 calls through defeat by the guards. Carry dies from poison before that fight.
- `Liberation` compares the shared approach plus 6,440 calls from a separate DOS save with upgraded equipment and a Potion of Speed readied at the stairs. The guards award 10,068 XP per survivor and Tyranthraxus awards 1,835. Only Alfred (26 HP) and Tina (48 HP) survive. The checksum stops at victory because the return walks differ.

`go test ./internal/engine -run 'SokalCommission|TowerCampaign' -v` runs the keyboard replays. The winning Go replay continues through the ending from `final5.dax` and returns to the clerk for the reward. Enter skips the current animation. A separate Go replay uses the original slot B party to free Sokal Keep and collect its reward. None of the replays sets quest flags or overrides battle outcomes.

## Limits and credits

Go pools treasure that DOS lets the player leave behind, which can change encumbrance. Random treasure, sound timing and status effects remain approximate or incomplete. Some menus and long text use layouts that differ from DOS.

The [GoldBox Rerolled specifications](https://github.com/tgreaves/goldbox-rerolled/tree/906447a336379111704ae7f8e7c09f78ca21f58b/spec/A-games/engine) informed the format and rules implementation. See `THIRD_PARTY_LICENSE`. That licence does not cover the original game data, including the wilderness map.
