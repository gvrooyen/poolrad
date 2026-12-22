package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const saveDir = "saves"
const quicksave = saveDir + "/phlan.gob"

func (g *game) slotMenu(action string) bool {
	if g.replaying {
		return false // a camp save before an ambush has no gameplay effect
	}
	sheet, options, focus, text := g.sheet, g.options, g.focus, g.text
	g.inSlots, g.options, g.focus = true, nil, 0
	defer func() {
		g.inSlots, g.sheet, g.options, g.focus, g.text = false, sheet, options, focus, text
	}()
	s := &characterSheet{title: action + " game", list: make([]string, 10), plain: true}
	// Import is the only menu that reads the original installation. Even a
	// DOS export goes into a new directory alongside the native saves.
	dir := saveDir
	if action == "Import" {
		dir = library.Dir
	}
	files, _ := os.ReadDir(dir)
	names := map[string]bool{}
	for _, f := range files {
		names[strings.ToUpper(f.Name())] = true
	}
	for i := range s.list {
		letter := 'A' + i
		status := "Empty"
		switch action {
		case "Import":
			if names[fmt.Sprintf("SAVGAM%c.DAT", letter)] {
				status = "DOS world"
			} else if names[fmt.Sprintf("CHRDAT%c1.SAV", letter)] {
				status = "DOS party only"
			}
		case "Export":
			status = "New DOS copy"
		default:
			if names[fmt.Sprintf("PHLAN-%c.GOB", letter)] {
				status = "Saved game"
			}
		}
		s.list[i] = fmt.Sprintf("%c    %s", letter, status)
	}
	g.sheet = s
	g.text = "Choose A-J or use the arrow keys."
	if action == "Import" {
		s.title = "Import DOS save"
		g.text = "Party only starts in New Phlan.\nChoose A-J to import."
	}
	if action == "Export" {
		g.text = "New directory. Unclaimed loot stays\nin Go. Choose a DOS slot A-J."
	}
	for {
		key := g.key("slots")
		switch key {
		case "up", "left":
			s.selected = (s.selected + 9) % 10
			continue
		case "down", "right":
			s.selected = (s.selected + 1) % 10
			continue
		case "backspace", "x":
			return false
		case "enter":
		default:
			if len(key) != 1 || key[0] < 'a' || key[0] > 'j' {
				continue
			}
			s.selected = int(key[0] - 'a')
		}
		letter := byte('A' + s.selected)
		file := fmt.Sprintf("phlan-%c.gob", letter)
		var err error
		switch action {
		case "Save":
			if names[strings.ToUpper(file)] {
				g.text = fmt.Sprintf("Replace game %c?", letter)
				if g.choose("No", "Yes") == 0 {
					return false
				}
			}
			err = g.save(filepath.Join(saveDir, file))
			g.text = fmt.Sprintf("Saved game %c.", letter)
		case "Load":
			err = g.restore(filepath.Join(saveDir, file))
		case "Import":
			err = g.importDOS(library.Dir, letter)
		case "Export":
			if err = os.MkdirAll(saveDir, 0700); err == nil {
				var output string
				output, err = g.exportDOS(saveDir, letter)
				g.text = "DOS files written to " + output
			}
		}
		if err != nil {
			g.text = err.Error()
			g.pause()
			return false
		}
		if action == "Save" || action == "Export" {
			g.pause()
		}
		return true
	}
}
