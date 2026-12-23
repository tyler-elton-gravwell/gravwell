/*************************************************************************
 * Copyright 2026 Gravwell, Inc. All rights reserved.
 * Contact: <legal@gravwell.io>
 *
 * This software may be modified and distributed under the terms of the
 * BSD 2-clause license. See the LICENSE file for details.
 **************************************************************************/

package hotkeys_test

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gravwell/gravwell/v4/gwcli/bubbles/confirmation"
	"github.com/gravwell/gravwell/v4/gwcli/bubbles/multiselectlist"
	"github.com/gravwell/gravwell/v4/gwcli/internal/stylesheet/hotkeys"
	"github.com/gravwell/gravwell/v4/gwcli/internal/stylesheet/sigils"
	"github.com/gravwell/gravwell/v4/gwcli/internal/testsupport"
)

func TestApplyToConfirmation(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.KeyMsg
	}{
		{"invoke presses", testsupport.SendHotkey(hotkeys.Invoke)},
		{"select presses", testsupport.SendHotkey(hotkeys.Select)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := confirmation.New()
			hotkeys.ApplyToConfirmation(&m.KeyMap)
			m.Init([]string{"a"}, 80, 20)

			_, _, done, submit, _ := m.Update(tt.msg)
			if !done || !submit {
				t.Fatalf("expected submit to be pressed: done=%v submit=%v", done, submit)
			}
		})
	}

	t.Run("press help is the invoke help", func(t *testing.T) {
		km := confirmation.DefaultKeyMap()
		hotkeys.ApplyToConfirmation(&km)

		if got := km.Press.Help(); got != hotkeys.Invoke.Help() {
			t.Fatal("incorrect press help", testsupport.ExpectedActual(hotkeys.Invoke.Help(), got))
		}
	})

	t.Run("cancel hint names the soft quit key", func(t *testing.T) {
		m := confirmation.New()
		hotkeys.ApplyToConfirmation(&m.KeyMap)
		m.Init([]string{"a"}, 80, 20)

		want := "Press " + hotkeys.SoftQuit.Help().Key + " to cancel"
		if !strings.Contains(m.View(), want) {
			t.Fatalf("view does not contain %q:\n%s", want, m.View())
		}
	})
}

func TestApplyToMultiSelectList(t *testing.T) {
	msl := multiselectlist.New([]multiselectlist.SelectableItem[int]{
		&multiselectlist.DefaultSelectableItem[int]{Title_: "0", ID_: 0},
	}, 80, 20, multiselectlist.Options{})
	hotkeys.ApplyToList(&msl.KeyMap)
	hotkeys.ApplyToMultiSelectList(&msl.SelectKeyMap)

	lines := strings.Split(msl.View(), "\n")
	want := "space select • " + sigils.Enter + " continue"
	if got := strings.TrimSpace(lines[len(lines)-1]); got != want {
		t.Fatal("incorrect hint line", testsupport.ExpectedActual(want, got))
	}

	msl, _ = msl.Update(testsupport.SendHotkey(hotkeys.Select))
	if n := len(msl.GetSelectedItems()); n != 1 {
		t.Fatal("select did not toggle the item", testsupport.ExpectedActual(1, n))
	}

	msl, _ = msl.Update(testsupport.SendHotkey(hotkeys.Invoke))
	if !msl.Done() {
		t.Fatal("invoke did not mark the list as done")
	}
}
