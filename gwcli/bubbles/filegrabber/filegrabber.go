/*************************************************************************
 * Copyright 2024 Gravwell, Inc. All rights reserved.
 * Contact: <legal@gravwell.io>
 *
 * This software may be modified and distributed under the terms of the
 * BSD 2-clause license. See the LICENSE file for details.
 **************************************************************************/

// Package filegrabber implements the filegrabber type, an upgraded filepicker bubble.
package filegrabber

import (
	"os"

	"github.com/charmbracelet/bubbles/filepicker"
	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// FileGrabber is a wrapper around the FilePicker bubble that bolts on additional functionality.
//
// Specifically, filegrabber:
// 1) fits the help interface,
// 2) enables path jumping,
// 3) and pre-builds each view separately (help, picker, path).
type FileGrabber struct {
	filepicker.Model
	help help.Model

	// PaneKeyMap is separate from the KeyMap of the embedded filepicker.
	PaneKeyMap PaneKeyMap
}

// PaneKeyMap defines the keys that filegrabber adds to the filepicker keys.
// Only Help is handled by filegrabber. The parent model must handle the others.
type PaneKeyMap struct {
	Help      key.Binding
	Quit      key.Binding
	NextPane  key.Binding
	PriorPane key.Binding
}

// DefaultPaneKeyMap returns ? for help, esc to quit, and tab and shift+tab to switch panes.
func DefaultPaneKeyMap() PaneKeyMap {
	return PaneKeyMap{
		Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "toggle help")),
		Quit:      key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "quit")),
		NextPane:  key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next pane")),
		PriorPane: key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "previous pane")),
	}
}

// DefaultKeyMap returns the filepicker keys: vim keys and arrows to move, enter to select.
func DefaultKeyMap() filepicker.KeyMap {
	return filepicker.KeyMap{
		GoToTop:  key.NewBinding(key.WithKeys("g"), key.WithHelp("g", "first")),
		GoToLast: key.NewBinding(key.WithKeys("G"), key.WithHelp("G", "last")),
		Down:     key.NewBinding(key.WithKeys("j", "down", "ctrl+n"), key.WithHelp("j/↓", "down")),
		Up:       key.NewBinding(key.WithKeys("k", "up", "ctrl+p"), key.WithHelp("k/↑", "up")),
		PageUp:   key.NewBinding(key.WithKeys("K", "pgup"), key.WithHelp("K/pgup", "page up")),
		PageDown: key.NewBinding(key.WithKeys("J", "pgdown"), key.WithHelp("J/pgdown", "page down")),
		Back:     key.NewBinding(key.WithKeys("h", "left"), key.WithHelp("h/←", "parent dir")),
		Open:     key.NewBinding(key.WithKeys("l", "right", "enter"), key.WithHelp("l/→", "open file/dir")),
		Select:   key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
	}
}

// DefaultStyles returns uncolored filepicker styles.
func DefaultStyles() filepicker.Styles {
	const (
		fileSizeWidth = 7
		paddingLeft   = 2
	)
	faint := lipgloss.NewStyle().Faint(true)
	return filepicker.Styles{
		DisabledCursor:   faint,
		Cursor:           lipgloss.NewStyle(),
		Symlink:          lipgloss.NewStyle().Italic(true),
		Directory:        lipgloss.NewStyle(),
		File:             lipgloss.NewStyle(),
		DisabledFile:     faint,
		DisabledSelected: faint,
		Permission:       faint,
		Selected:         lipgloss.NewStyle().Bold(true),
		FileSize:         faint.Width(fileSizeWidth).Align(lipgloss.Right),
		EmptyDirectory:   faint.PaddingLeft(paddingLeft).SetString("Bummer. No Files Found."),
	}
}

// ShortHelp returns keybindings to be shown in the mini help view. It's part
// of the key.Map interface.
func (fg FileGrabber) ShortHelp() []key.Binding {
	return []key.Binding{fg.PaneKeyMap.Help, fg.PaneKeyMap.Quit, fg.KeyMap.Select, fg.PaneKeyMap.NextPane}
}

// FullHelp returns keybindings for the expanded help view. It's part of the
// key.Map interface.
func (fg FileGrabber) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{fg.KeyMap.Up, fg.KeyMap.Down, fg.KeyMap.Back, fg.KeyMap.Open},
		{fg.KeyMap.GoToTop, fg.KeyMap.GoToLast, fg.KeyMap.PageUp, fg.KeyMap.PageDown},
		{fg.PaneKeyMap.NextPane, fg.PaneKeyMap.PriorPane},
		{fg.PaneKeyMap.Help, fg.PaneKeyMap.Quit},
	}
}

// New returns a new FileGrabber instance.
//
// If displayTabPaneSwitch, then help will also display "tab" to switch to the next composed views.
// If displayShiftTabPaneSwitch, then help will also display "shift tab" to switch to the prior composed view.
func New(displayTabPaneSwitch, displayShiftTabPaneSwitch bool) FileGrabber {
	h := FileGrabber{
		Model:      newfp(),
		help:       help.New(),
		PaneKeyMap: DefaultPaneKeyMap(),
	}
	if !displayTabPaneSwitch {
		h.PaneKeyMap.NextPane = key.NewBinding(key.WithDisabled())
	}
	if !displayShiftTabPaneSwitch {
		h.PaneKeyMap.PriorPane = key.NewBinding(key.WithDisabled())
	}
	var err error
	h.CurrentDirectory, err = os.Getwd()
	if err != nil {
		h.CurrentDirectory = "." // allow OS to decide where to drop us
	}
	return h
}

func newfp() filepicker.Model {
	fp := filepicker.New()
	fp.KeyMap = DefaultKeyMap()
	fp.Styles = DefaultStyles()
	fp.Cursor = ">"
	return fp
}

// Update handles ShowHelp key ('?') and passes any other messages to the file picker.
func (fg FileGrabber) Update(msg tea.Msg) (FileGrabber, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg: // check for show all key
		if key.Matches(msg, fg.PaneKeyMap.Help) {
			fg.help.ShowAll = !fg.help.ShowAll
			return fg, nil
		}
	case tea.WindowSizeMsg: // update maximum widths
		fg.Styles.File = fg.Styles.File.MaxWidth(msg.Width)
		fg.Styles.Selected = fg.Styles.Selected.MaxWidth(msg.Width)
		fg.Styles.Symlink = fg.Styles.Symlink.MaxWidth(msg.Width)
		fg.Styles.Directory = fg.Styles.Directory.MaxWidth(msg.Width)
		fg.Styles.DisabledFile = fg.Styles.DisabledFile.MaxWidth(msg.Width)
		fg.Styles.DisabledSelected = fg.Styles.DisabledSelected.MaxWidth(msg.Width)
	}

	var cmd tea.Cmd
	fg.Model, cmd = fg.Model.Update(msg)

	return fg, cmd
}

// View displays the file picker.
func (fg FileGrabber) View() string {
	return fg.Model.View()
}

// ViewHelp displays the help keys and text associated to the file picker.
func (fg FileGrabber) ViewHelp() string {
	return fg.help.View(fg)
}

// Reset destructively reset the filegrabber to its base state, given the values originally fed to it.
func (fg *FileGrabber) Reset() {
	// throw away fp and completely reinitialize it
	// NOTE(rlandau): this is because the filepicker bubble, in all its wisdom, has no way to reset
	loc := fg.CurrentDirectory
	km, sty, cur := fg.KeyMap, fg.Styles, fg.Cursor
	fg.Model = filepicker.New()
	// keep the keys and look, and return to the prior location
	fg.KeyMap, fg.Styles, fg.Cursor = km, sty, cur
	fg.CurrentDirectory = loc
}
