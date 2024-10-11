// Copyright © 2012, 2013 Intel Corporation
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

// # Input method context
//
// Corresponds to a text input on the input method side. An input method context
// is created on text input activation on the input method side. It allows
// receiving information about the text input from the application via events.
// Input method contexts do not keep state after deactivation and should be
// destroyed after deactivation is handled.
//
// Text is generally UTF-8 encoded, indices and lengths are in bytes.
//
// Serials are used to synchronize the state between the text input and
// an input method. New serials are sent by the text input in the
// commit_state request and are used by the input method to indicate
// the known text input state in events like preedit_string, commit_string,
// and keysym. The text input can then ignore events from the input method
// which are based on an outdated state (for example after a reset).
//
// Warning! The protocol described in this file is experimental and
// backward incompatible changes may be made. Backward compatible changes
// may be added together with the corresponding interface version bump.
// Backward incompatible changes are done by bumping the version number in
// the protocol and interface names and resetting the interface version.
// Once the protocol is to be declared stable, the 'z' prefix and the
// version number in the protocol and interface names are removed and the
// interface version number is reset.
type InputMethodContextV1 wl.Object

type InputMethodContextV1Listener struct {
	// # Surrounding text event
	//
	// The plain surrounding text around the input position. Cursor is the
	// position in bytes within the surrounding text relative to the beginning
	// of the text. Anchor is the position in bytes of the selection anchor
	// within the surrounding text relative to the beginning of the text. If
	// there is no selected text then anchor is the same as cursor.
	SurroundingText func(data any, self InputMethodContextV1, text string, cursor uint32, anchor uint32) error

	Reset             func(data any, self InputMethodContextV1) error
	ContentType       func(data any, self InputMethodContextV1, hint uint32, purpose uint32) error
	InvokeAction      func(data any, self InputMethodContextV1, button uint32, index uint32) error
	CommitState       func(data any, self InputMethodContextV1, serial uint32) error
	PreferredLanguage func(data any, self InputMethodContextV1, language string) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var InputMethodContextV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchInputMethodContextV1SurroundingText, dispatchInputMethodContextV1Reset, dispatchInputMethodContextV1ContentType, dispatchInputMethodContextV1InvokeAction, dispatchInputMethodContextV1CommitState, dispatchInputMethodContextV1PreferredLanguage},
	NumFd:    []int{0, 0, 0, 0, 0, 0},
	Name:     "zwp_input_method_context_v1",
}

// SetListener sets the event listener for the InputMethodContextV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *InputMethodContextV1) SetListener(listener InputMethodContextV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchInputMethodContextV1SurroundingText(O wl.Object, M wl.Message) error {
	text, err := M.ReadString(false)
	if err != nil {
		return err
	}
	cursor, err := M.ReadUint()
	if err != nil {
		return err
	}
	anchor, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(InputMethodContextV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "surrounding_text", text, cursor, anchor)
		return nil
	}

	F := L.SurroundingText
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "surrounding_text", text, cursor, anchor)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), InputMethodContextV1(O), text, cursor, anchor)
	}
	return R
}

func dispatchInputMethodContextV1Reset(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(InputMethodContextV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "reset")
		return nil
	}

	F := L.Reset
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "reset")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), InputMethodContextV1(O))
	}
	return R
}

func dispatchInputMethodContextV1ContentType(O wl.Object, M wl.Message) error {
	hint, err := M.ReadUint()
	if err != nil {
		return err
	}
	purpose, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(InputMethodContextV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "content_type", hint, purpose)
		return nil
	}

	F := L.ContentType
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "content_type", hint, purpose)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), InputMethodContextV1(O), hint, purpose)
	}
	return R
}

func dispatchInputMethodContextV1InvokeAction(O wl.Object, M wl.Message) error {
	button, err := M.ReadUint()
	if err != nil {
		return err
	}
	index, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(InputMethodContextV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "invoke_action", button, index)
		return nil
	}

	F := L.InvokeAction
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "invoke_action", button, index)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), InputMethodContextV1(O), button, index)
	}
	return R
}

func dispatchInputMethodContextV1CommitState(O wl.Object, M wl.Message) error {
	serial, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(InputMethodContextV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "commit_state", serial)
		return nil
	}

	F := L.CommitState
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "commit_state", serial)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), InputMethodContextV1(O), serial)
	}
	return R
}

func dispatchInputMethodContextV1PreferredLanguage(O wl.Object, M wl.Message) error {
	language, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(InputMethodContextV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "preferred_language", language)
		return nil
	}

	F := L.PreferredLanguage
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "preferred_language", language)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), InputMethodContextV1(O), language)
	}
	return R
}

func (S *InputMethodContextV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Commit string
//
// Send the commit string text for insertion to the application.
//
// The text to commit could be either just a single character after a key
// press or the result of some composing (pre-edit). It could be also an
// empty text when some text should be removed (see
// delete_surrounding_text) or when the input cursor should be moved (see
// cursor_position).
//
// Any previously set composing text will be removed.
func (S *InputMethodContextV1) CommitString(serial uint32, text string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(serial)
	M.WriteString(text, false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "commit_string", serial, text)
	}
}

// # Pre-edit string
//
// Send the pre-edit string text to the application text input.
//
// The commit text can be used to replace the pre-edit text on reset (for
// example on unfocus).
//
// Previously sent preedit_style and preedit_cursor requests are also
// processed by the text_input.
func (S *InputMethodContextV1) PreeditString(serial uint32, text string, commit string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(serial)
	M.WriteString(text, false)
	M.WriteString(commit, false)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "preedit_string", serial, text, commit)
	}
}

// # Pre-edit styling
//
// Set the styling information on composing text. The style is applied for
// length in bytes from index relative to the beginning of
// the composing text (as byte offset). Multiple styles can
// be applied to a composing text.
//
// This request should be sent before sending a preedit_string request.
func (S *InputMethodContextV1) PreeditStyling(index uint32, length uint32, style uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(index)
	M.WriteUint(length)
	M.WriteUint(style)
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "preedit_styling", index, length, style)
	}
}

// # Pre-edit cursor
//
// Set the cursor position inside the composing text (as byte offset)
// relative to the start of the composing text.
//
// When index is negative no cursor should be displayed.
//
// This request should be sent before sending a preedit_string request.
func (S *InputMethodContextV1) PreeditCursor(index int32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteInt(index)
	M.WriteHeader(O.GetId(), 4)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "preedit_cursor", index)
	}
}

// # Delete text
//
// Remove the surrounding text.
//
// This request will be handled on the text_input side directly following
// a commit_string request.
func (S *InputMethodContextV1) DeleteSurroundingText(index int32, length uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteInt(index)
	M.WriteUint(length)
	M.WriteHeader(O.GetId(), 5)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "delete_surrounding_text", index, length)
	}
}

// # Set cursor to a new position
//
// Set the cursor and anchor to a new position. Index is the new cursor
// position in bytes (when >= 0 this is relative to the end of the inserted text,
// otherwise it is relative to the beginning of the inserted text). Anchor is
// the new anchor position in bytes (when >= 0 this is relative to the end of the
// inserted text, otherwise it is relative to the beginning of the inserted
// text). When there should be no selected text, anchor should be the same
// as index.
//
// This request will be handled on the text_input side directly following
// a commit_string request.
func (S *InputMethodContextV1) CursorPosition(index int32, anchor int32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteInt(index)
	M.WriteInt(anchor)
	M.WriteHeader(O.GetId(), 6)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "cursor_position", index, anchor)
	}
}

func (S *InputMethodContextV1) ModifiersMap(_map []byte) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteArray(_map)
	M.WriteHeader(O.GetId(), 7)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "modifiers_map", _map)
	}
}

// # Keysym
//
// Notify when a key event was sent. Key events should not be used for
// normal text input operations, which should be done with commit_string,
// delete_surrounding_text, etc. The key event follows the wl_keyboard key
// event convention. Sym is an XKB keysym, state is a wl_keyboard key_state.
func (S *InputMethodContextV1) Keysym(serial uint32, time uint32, sym uint32, state uint32, modifiers uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(serial)
	M.WriteUint(time)
	M.WriteUint(sym)
	M.WriteUint(state)
	M.WriteUint(modifiers)
	M.WriteHeader(O.GetId(), 8)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "keysym", serial, time, sym, state, modifiers)
	}
}

// # Grab hardware keyboard
//
// Allow an input method to receive hardware keyboard input and process
// key events to generate text events (with pre-edit) over the wire. This
// allows input methods which compose multiple key events for inputting
// text like it is done for CJK languages.
func (S *InputMethodContextV1) GrabKeyboard() wl.Keyboard {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &wl.KeyboardInterface)
	M.WriteHeader(O.GetId(), 9)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "grab_keyboard", wl.NewId(R))
	}
	return wl.Keyboard(R)
}

// # Forward key event
//
// Forward a wl_keyboard::key event to the client that was not processed
// by the input method itself. Should be used when filtering key events
// with grab_keyboard.  The arguments should be the ones from the
// wl_keyboard::key event.
//
// For generating custom key events use the keysym request instead.
func (S *InputMethodContextV1) Key(serial uint32, time uint32, key uint32, state uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(serial)
	M.WriteUint(time)
	M.WriteUint(key)
	M.WriteUint(state)
	M.WriteHeader(O.GetId(), 10)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "key", serial, time, key, state)
	}
}

// # Forward modifiers event
//
// Forward a wl_keyboard::modifiers event to the client that was not
// processed by the input method itself.  Should be used when filtering
// key events with grab_keyboard. The arguments should be the ones
// from the wl_keyboard::modifiers event.
func (S *InputMethodContextV1) Modifiers(serial uint32, modsDepressed uint32, modsLatched uint32, modsLocked uint32, group uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(serial)
	M.WriteUint(modsDepressed)
	M.WriteUint(modsLatched)
	M.WriteUint(modsLocked)
	M.WriteUint(group)
	M.WriteHeader(O.GetId(), 11)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "modifiers", serial, modsDepressed, modsLatched, modsLocked, group)
	}
}

func (S *InputMethodContextV1) Language(serial uint32, language string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(serial)
	M.WriteString(language, false)
	M.WriteHeader(O.GetId(), 12)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "language", serial, language)
	}
}

func (S *InputMethodContextV1) TextDirection(serial uint32, direction uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(serial)
	M.WriteUint(direction)
	M.WriteHeader(O.GetId(), 13)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "text_direction", serial, direction)
	}
}

// # Input method
//
// An input method object is responsible for composing text in response to
// input from hardware or virtual keyboards. There is one input method
// object per seat. On activate there is a new input method context object
// created which allows the input method to communicate with the text input.
type InputMethodV1 wl.Object

type InputMethodV1Listener struct {
	// # Activate event
	//
	// A text input was activated. Creates an input method context object
	// which allows communication with the text input.
	Activate func(data any, self InputMethodV1, id InputMethodContextV1) error

	// # Deactivate event
	//
	// The text input corresponding to the context argument was deactivated.
	// The input method context should be destroyed after deactivation is
	// handled.
	Deactivate func(data any, self InputMethodV1, context InputMethodContextV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var InputMethodV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchInputMethodV1Activate, dispatchInputMethodV1Deactivate},
	NumFd:    []int{0, 0},
	Name:     "zwp_input_method_v1",
}

// Destroy renders the InputMethodV1 inert and prepares to recycle its ID.
func (o *InputMethodV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

// SetListener sets the event listener for the InputMethodV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *InputMethodV1) SetListener(listener InputMethodV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchInputMethodV1Activate(O wl.Object, M wl.Message) error {
	id, err := M.ReadNewId(O, &InputMethodContextV1Interface)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(InputMethodV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "activate", wl.NewId(id))
		return nil
	}

	F := L.Activate
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "activate", wl.NewId(id))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), InputMethodV1(O), InputMethodContextV1(id))
	}
	return R
}

func dispatchInputMethodV1Deactivate(O wl.Object, M wl.Message) error {
	context, err := M.ReadObject(O.GetDisplay(), false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(InputMethodV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "deactivate", wl.Object(context))
		return nil
	}

	F := L.Deactivate
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "deactivate", wl.Object(context))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), InputMethodV1(O), InputMethodContextV1(context))
	}
	return R
}

// # Interface for implementing keyboards
//
// Only one client can bind this interface at a time.
type InputPanelV1 wl.Object

// Note: Do not modify this variable.
var InputPanelV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_input_panel_v1",
}

// Destroy renders the InputPanelV1 inert and prepares to recycle its ID.
func (o *InputPanelV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

func (S *InputPanelV1) GetInputPanelSurface(surface wl.Surface) InputPanelSurfaceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &InputPanelSurfaceV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_input_panel_surface", wl.NewId(R), wl.Object(surface))
	}
	return InputPanelSurfaceV1(R)
}

type InputPanelSurfaceV1 wl.Object

// Note: Do not modify this variable.
var InputPanelSurfaceV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_input_panel_surface_v1",
}

// Destroy renders the InputPanelSurfaceV1 inert and prepares to recycle its ID.
func (o *InputPanelSurfaceV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

type InputPanelSurfaceV1Position int32

const (
	InputPanelSurfaceV1PositionCenterBottom InputPanelSurfaceV1Position = 0
)

const strInputPanelSurfaceV1Position = "center_bottom"

var idxInputPanelSurfaceV1Position = [...]uint8{0, 13}

func (v InputPanelSurfaceV1Position) String() string {
	if v < 0 || v >= InputPanelSurfaceV1Position(len(idxInputPanelSurfaceV1Position)-1) {
		return fmt.Sprintf("InputPanelSurfaceV1Position(%d)", v)
	}
	return strInputPanelSurfaceV1Position[idxInputPanelSurfaceV1Position[v]:idxInputPanelSurfaceV1Position[v+1]]
}

// # Set the surface type as a keyboard
//
// Set the input_panel_surface type to keyboard.
//
// A keyboard surface is only shown when a text input is active.
func (S *InputPanelSurfaceV1) SetToplevel(output wl.Output, position uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(output), false)
	M.WriteUint(position)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_toplevel", wl.Object(output), position)
	}
}

// # Set the surface type as an overlay panel
//
// Set the input_panel_surface to be an overlay panel.
//
// This is shown near the input cursor above the application window when
// a text input is active.
func (S *InputPanelSurfaceV1) SetOverlayPanel() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_overlay_panel")
	}
}
