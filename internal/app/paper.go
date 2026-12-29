package app

import (
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"

	"leanvoyage/internal/art"
	"leanvoyage/internal/curriculum"
)

// paper is the file behind an editor. Another program may write to the same
// file, so nothing is overwritten that was not read first.
type paper struct {
	path     string
	disk     string // the file as we last read or wrote it
	written  int    // editor version saved last
	touched  float64
	looked   float64
	conflict bool // the player is being asked which version to keep
}

// theirs returns the file's text if another program changed it.
func (b *bench) theirs() (string, bool) {
	raw, err := os.ReadFile(b.path)
	return string(raw), err == nil && string(raw) != b.disk
}

// save writes the file if the editor holds something new. It returns false if
// the file could not be written or was changed by someone else.
func (b *bench) save(a *App) bool {
	if b.conflict {
		return false
	}
	text := b.text()
	if other, changed := b.theirs(); changed && other != text {
		return false // the next look asks what to do
	}
	if text != b.disk {
		if err := curriculum.WriteFile(b.path, []byte(text)); err != nil {
			a.say("Could not write your file: "+err.Error(), art.Worried)
			return false
		}
	}
	b.disk, b.written = text, b.ed.Version()
	return true
}

// settle makes the editor and the file agree, taking over what another program
// wrote. It returns false if the player has to decide something first.
func (b *bench) settle(a *App, reread func(a *App) tea.Cmd) (tea.Cmd, bool) {
	if b.save(a) {
		return nil, true
	}
	cmd := reread(a)
	return cmd, !b.conflict && b.save(a)
}

func (b *bench) unsaved() bool { return b.ed.Version() != b.written }

// autosave saves a moment after the last edit.
func (b *bench) autosave(a *App) {
	if b.unsaved() && a.t-b.touched > 1.2 {
		b.save(a)
	}
}

// look notices changes made by another program. take puts a text into the
// editor.
func (b *bench) look(a *App, take func(text string)) tea.Cmd {
	b.looked = a.t
	theirs, changed := b.theirs()
	if !changed || b.conflict {
		return nil
	}
	if text := b.text(); text == b.disk || text == theirs {
		take(theirs)
		a.say("Loaded the changes made outside the game.", art.Calm)
		return nil
	}
	b.conflict = true
	return a.push(&confirm{
		heading: "Two versions", text: "This file was changed by another program while you were editing it here. Which one do you want to keep?",
		yes: "Mine", no: "The other one",
		act:  func(a *App) tea.Cmd { b.conflict, b.disk = false, theirs; b.save(a); return a.enter() },
		back: func(a *App) tea.Cmd { b.conflict = false; take(theirs); return a.enter() },
	})
}

// close saves for the last time. With two versions and nobody to ask, the
// other program's stays in place and ours goes beside it.
func (b *bench) close(a *App) {
	if !b.unsaved() && !b.conflict || b.save(a) {
		return
	}
	if _, changed := b.theirs(); !changed {
		return // the write failed, and save said so
	}
	beside := strings.TrimSuffix(b.path, ".lean") + a.Now().Format("-from-the-game-20060102-150405") + ".lean"
	if err := curriculum.WriteFile(beside, []byte(b.text())); err != nil {
		a.say("Could not write your file: "+err.Error(), art.Worried)
		return
	}
	a.say("Another program changed this file too. Your version is beside it as "+filepath.Base(beside)+".", art.Worried)
}
