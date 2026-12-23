//go:build ci

/*************************************************************************
 * Copyright 2026 Gravwell, Inc. All rights reserved.
 * Contact: <legal@gravwell.io>
 *
 * This software may be modified and distributed under the terms of the
 * BSD 2-clause license. See the LICENSE file for details.
 **************************************************************************/

package filegrabber_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/gravwell/gravwell/v4/gwcli/bubbles/filegrabber"
)

func TestNew_PaneKeys(t *testing.T) {
	tests := []struct {
		name                     string
		tab, shiftTab            bool
		wantNext, wantPriorShown bool
	}{
		{"neither", false, false, false, false},
		{"tab only", true, false, true, false},
		{"both", true, true, true, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fg := filegrabber.New(tt.tab, tt.shiftTab)

			if got := fg.PaneKeyMap.NextPane.Enabled(); got != tt.wantNext {
				t.Errorf("next pane enabled = %v, want %v", got, tt.wantNext)
			}
			if got := fg.PaneKeyMap.PriorPane.Enabled(); got != tt.wantPriorShown {
				t.Errorf("prior pane enabled = %v, want %v", got, tt.wantPriorShown)
			}
		})
	}
}

func TestUpdate_HelpTogglesFullHelp(t *testing.T) {
	fg := filegrabber.New(true, false)
	if strings.Contains(fg.ViewHelp(), "page up") {
		t.Fatal("short help should not list page up")
	}

	fg, _ = fg.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}})

	if !strings.Contains(fg.ViewHelp(), "page up") {
		t.Fatalf("full help should list page up:\n%s", fg.ViewHelp())
	}
}

func TestReset_KeepsKeysLookAndDirectory(t *testing.T) {
	dir := t.TempDir()
	fg := filegrabber.New(true, false)
	fg.CurrentDirectory = dir
	fg.Cursor = "*"
	fg.Styles.File = lipgloss.NewStyle().Bold(true)
	fg.KeyMap.GoToTop.SetKeys("t")

	fg.Reset()

	if fg.CurrentDirectory != dir {
		t.Errorf("directory = %q, want %q", fg.CurrentDirectory, dir)
	}
	if fg.Cursor != "*" {
		t.Errorf("cursor = %q, want %q", fg.Cursor, "*")
	}
	if !fg.Styles.File.GetBold() {
		t.Error("file style lost its bold attribute")
	}
	if keys := fg.KeyMap.GoToTop.Keys(); len(keys) != 1 || keys[0] != "t" {
		t.Errorf("go to top keys = %v, want [t]", keys)
	}
}
