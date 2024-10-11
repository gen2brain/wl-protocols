// Copyright © 2017 Red Hat Inc.
//
// Permission is hereby granted, free of charge, to any person obtaining a
// copy of this software and associated documentation files (the "Software"),
// to deal in the Software without restriction, including without limitation
// the rights to use, copy, modify, merge, publish, distribute, sublicense,
// and/or sell copies of the Software, and to permit persons to whom the
// Software is furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice (including the next
// paragraph) shall be included in all copies or substantial portions of the
// Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.  IN NO EVENT SHALL
// THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
// FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER
// DEALINGS IN THE SOFTWARE.

package zwp

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Context object for keyboard grab_manager
//
// A global interface used for inhibiting the compositor keyboard shortcuts.
type KeyboardShortcutsInhibitManagerV1 wl.Object

// Note: Do not modify this variable.
var KeyboardShortcutsInhibitManagerV1Interface = wl.Interface{
	ErrorStr: errorStrKeyboardShortcutsInhibitManagerV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_keyboard_shortcuts_inhibit_manager_v1",
}

func errorStrKeyboardShortcutsInhibitManagerV1(code uint32) string {
	return KeyboardShortcutsInhibitManagerV1Error(code).String()
}

type KeyboardShortcutsInhibitManagerV1Error int32

const (
	KeyboardShortcutsInhibitManagerV1ErrorAlreadyInhibited KeyboardShortcutsInhibitManagerV1Error = 0 // The shortcuts are already inhibited for this surface
)

const strKeyboardShortcutsInhibitManagerV1Error = "already_inhibited"

var idxKeyboardShortcutsInhibitManagerV1Error = [...]uint8{0, 17}

func (v KeyboardShortcutsInhibitManagerV1Error) String() string {
	if v < 0 || v >= KeyboardShortcutsInhibitManagerV1Error(len(idxKeyboardShortcutsInhibitManagerV1Error)-1) {
		return fmt.Sprintf("KeyboardShortcutsInhibitManagerV1Error(%d)", v)
	}
	return strKeyboardShortcutsInhibitManagerV1Error[idxKeyboardShortcutsInhibitManagerV1Error[v]:idxKeyboardShortcutsInhibitManagerV1Error[v+1]]
}

// # Destroy the keyboard shortcuts inhibitor object
//
// Destroy the keyboard shortcuts inhibitor manager.
func (S *KeyboardShortcutsInhibitManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create a new keyboard shortcuts inhibitor object
//
// Create a new keyboard shortcuts inhibitor object associated with
// the given surface for the given seat.
//
// If shortcuts are already inhibited for the specified seat and surface,
// a protocol error "already_inhibited" is raised by the compositor.
func (S *KeyboardShortcutsInhibitManagerV1) InhibitShortcuts(surface wl.Surface, seat wl.Seat) KeyboardShortcutsInhibitorV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &KeyboardShortcutsInhibitorV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteObject(wl.Object(seat), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "inhibit_shortcuts", wl.NewId(R), wl.Object(surface), wl.Object(seat))
	}
	return KeyboardShortcutsInhibitorV1(R)
}

// # Context object for keyboard shortcuts inhibitor
//
// A keyboard shortcuts inhibitor instructs the compositor to ignore
// its own keyboard shortcuts when the associated surface has keyboard
// focus. As a result, when the surface has keyboard focus on the given
// seat, it will receive all key events originating from the specified
// seat, even those which would normally be caught by the compositor for
// its own shortcuts.
//
// The Wayland compositor is however under no obligation to disable
// all of its shortcuts, and may keep some special key combo for its own
// use, including but not limited to one allowing the user to forcibly
// restore normal keyboard events routing in the case of an unwilling
// client. The compositor may also use the same key combo to reactivate
// an existing shortcut inhibitor that was previously deactivated on
// user request.
//
// When the compositor restores its own keyboard shortcuts, an
// "inactive" event is emitted to notify the client that the keyboard
// shortcuts inhibitor is not effectively active for the surface and
// seat any more, and the client should not expect to receive all
// keyboard events.
//
// When the keyboard shortcuts inhibitor is inactive, the client has
// no way to forcibly reactivate the keyboard shortcuts inhibitor.
//
// The user can chose to re-enable a previously deactivated keyboard
// shortcuts inhibitor using any mechanism the compositor may offer,
// in which case the compositor will send an "active" event to notify
// the client.
//
// If the surface is destroyed, unmapped, or loses the seat's keyboard
// focus, the keyboard shortcuts inhibitor becomes irrelevant and the
// compositor will restore its own keyboard shortcuts but no "inactive"
// event is emitted in this case.
type KeyboardShortcutsInhibitorV1 wl.Object

type KeyboardShortcutsInhibitorV1Listener struct {
	// # Shortcuts are inhibited
	//
	// This event indicates that the shortcut inhibitor is active.
	//
	// The compositor sends this event every time compositor shortcuts
	// are inhibited on behalf of the surface. When active, the client
	// may receive input events normally reserved by the compositor
	// (see zwp_keyboard_shortcuts_inhibitor_v1).
	//
	// This occurs typically when the initial request "inhibit_shortcuts"
	// first becomes active or when the user instructs the compositor to
	// re-enable and existing shortcuts inhibitor using any mechanism
	// offered by the compositor.
	Active func(data any, self KeyboardShortcutsInhibitorV1) error

	// # Shortcuts are restored
	//
	// This event indicates that the shortcuts inhibitor is inactive,
	// normal shortcuts processing is restored by the compositor.
	Inactive func(data any, self KeyboardShortcutsInhibitorV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var KeyboardShortcutsInhibitorV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchKeyboardShortcutsInhibitorV1Active, dispatchKeyboardShortcutsInhibitorV1Inactive},
	NumFd:    []int{0, 0},
	Name:     "zwp_keyboard_shortcuts_inhibitor_v1",
}

// SetListener sets the event listener for the KeyboardShortcutsInhibitorV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *KeyboardShortcutsInhibitorV1) SetListener(listener KeyboardShortcutsInhibitorV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchKeyboardShortcutsInhibitorV1Active(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(KeyboardShortcutsInhibitorV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "active")
		return nil
	}

	F := L.Active
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "active")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), KeyboardShortcutsInhibitorV1(O))
	}
	return R
}

func dispatchKeyboardShortcutsInhibitorV1Inactive(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(KeyboardShortcutsInhibitorV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "inactive")
		return nil
	}

	F := L.Inactive
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "inactive")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), KeyboardShortcutsInhibitorV1(O))
	}
	return R
}

// # Destroy the keyboard shortcuts inhibitor object
//
// Remove the keyboard shortcuts inhibitor from the associated wl_surface.
func (S *KeyboardShortcutsInhibitorV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
