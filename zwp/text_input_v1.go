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

// # Text input
//
// An object used for text input. Adds support for text input and input
// methods to applications. A text_input object is created from a
// wl_text_input_manager and corresponds typically to a text entry in an
// application.
//
// Requests are used to activate/deactivate the text_input object and set
// state information like surrounding and selected text or the content type.
// The information about entered text is sent to the text_input object via
// the pre-edit and commit events. Using this interface removes the need
// for applications to directly process hardware key events and compose text
// out of them.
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
type TextInputV1 wl.Object

type TextInputV1Listener struct {
	// # Enter event
	//
	// Notify the text_input object when it received focus. Typically in
	// response to an activate request.
	Enter func(data any, surface wl.Surface)

	// # Leave event
	//
	// Notify the text_input object when it lost focus. Either in response
	// to a deactivate request or when the assigned surface lost focus or was
	// destroyed.
	Leave func(data any)

	// # Modifiers map
	//
	// Transfer an array of 0-terminated modifier names. The position in
	// the array is the index of the modifier as used in the modifiers
	// bitmask in the keysym event.
	ModifiersMap func(data any, _map []byte)

	// # State of the input panel
	//
	// Notify when the visibility state of the input panel changed.
	InputPanelState func(data any, state uint32)

	// # Pre-edit
	//
	// Notify when a new composing text (pre-edit) should be set around the
	// current cursor position. Any previously set composing text should
	// be removed.
	//
	// The commit text can be used to replace the preedit text on reset
	// (for example on unfocus).
	//
	// The text input should also handle all preedit_style and preedit_cursor
	// events occurring directly before preedit_string.
	PreeditString func(data any, serial uint32, text string, commit string)

	// # Pre-edit styling
	//
	// Sets styling information on composing text. The style is applied for
	// length bytes from index relative to the beginning of the composing
	// text (as byte offset). Multiple styles can
	// be applied to a composing text by sending multiple preedit_styling
	// events.
	//
	// This event is handled as part of a following preedit_string event.
	PreeditStyling func(data any, index uint32, length uint32, style TextInputV1PreeditStyle)

	// # Pre-edit cursor
	//
	// Sets the cursor position inside the composing text (as byte
	// offset) relative to the start of the composing text. When index is a
	// negative number no cursor is shown.
	//
	// This event is handled as part of a following preedit_string event.
	PreeditCursor func(data any, index int32)

	// # Commit
	//
	// Notify when text should be inserted into the editor widget. The text to
	// commit could be either just a single character after a key press or the
	// result of some composing (pre-edit). It could also be an empty text
	// when some text should be removed (see delete_surrounding_text) or when
	// the input cursor should be moved (see cursor_position).
	//
	// Any previously set composing text should be removed.
	CommitString func(data any, serial uint32, text string)

	// # Set cursor to new position
	//
	// Notify when the cursor or anchor position should be modified.
	//
	// This event should be handled as part of a following commit_string
	// event.
	CursorPosition func(data any, index int32, anchor int32)

	// # Delete surrounding text
	//
	// Notify when the text around the current cursor position should be
	// deleted.
	//
	// Index is relative to the current cursor (in bytes).
	// Length is the length of deleted text (in bytes).
	//
	// This event should be handled as part of a following commit_string
	// event.
	DeleteSurroundingText func(data any, index int32, length uint32)

	// # Keysym
	//
	// Notify when a key event was sent. Key events should not be used
	// for normal text input operations, which should be done with
	// commit_string, delete_surrounding_text, etc. The key event follows
	// the wl_keyboard key event convention. Sym is an XKB keysym, state a
	// wl_keyboard key_state. Modifiers are a mask for effective modifiers
	// (where the modifier indices are set by the modifiers_map event)
	Keysym func(data any, serial uint32, time uint32, sym uint32, state uint32, modifiers uint32)

	// # Language
	//
	// Sets the language of the input text. The "language" argument is an
	// RFC-3066 format language tag.
	Language func(data any, serial uint32, language string)

	// # Text direction
	//
	// Sets the text direction of input text.
	//
	// It is mainly needed for showing an input cursor on the correct side of
	// the editor when there is no input done yet and making sure neutral
	// direction text is laid out properly.
	TextDirection func(data any, serial uint32, direction TextInputV1TextDirection)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var TextInputV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTextInputV1Enter, dispatchTextInputV1Leave, dispatchTextInputV1ModifiersMap, dispatchTextInputV1InputPanelState, dispatchTextInputV1PreeditString, dispatchTextInputV1PreeditStyling, dispatchTextInputV1PreeditCursor, dispatchTextInputV1CommitString, dispatchTextInputV1CursorPosition, dispatchTextInputV1DeleteSurroundingText, dispatchTextInputV1Keysym, dispatchTextInputV1Language, dispatchTextInputV1TextDirection},
	NumFd:    []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	Name:     "zwp_text_input_v1",
}

// Destroy renders the TextInputV1 inert and prepares to recycle its ID.
func (o *TextInputV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

// SetListener sets the event listener for the TextInputV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TextInputV1) SetListener(listener TextInputV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

// # Content hint
//
// Content hint is a bitmask to allow to modify the behavior of the text
// input.
type TextInputV1ContentHint uint32

const (
	TextInputV1ContentHintNone               TextInputV1ContentHint = 0x0   // No special behaviour
	TextInputV1ContentHintDefault            TextInputV1ContentHint = 0x7   // Auto completion, correction and capitalization
	TextInputV1ContentHintPassword           TextInputV1ContentHint = 0xc0  // Hidden and sensitive text
	TextInputV1ContentHintAutoCompletion     TextInputV1ContentHint = 0x1   // Suggest word completions
	TextInputV1ContentHintAutoCorrection     TextInputV1ContentHint = 0x2   // Suggest word corrections
	TextInputV1ContentHintAutoCapitalization TextInputV1ContentHint = 0x4   // Switch to uppercase letters at the start of a sentence
	TextInputV1ContentHintLowercase          TextInputV1ContentHint = 0x8   // Prefer lowercase letters
	TextInputV1ContentHintUppercase          TextInputV1ContentHint = 0x10  // Prefer uppercase letters
	TextInputV1ContentHintTitlecase          TextInputV1ContentHint = 0x20  // Prefer casing for titles and headings (can be language dependent)
	TextInputV1ContentHintHiddenText         TextInputV1ContentHint = 0x40  // Characters should be hidden
	TextInputV1ContentHintSensitiveData      TextInputV1ContentHint = 0x80  // Typed text should not be stored
	TextInputV1ContentHintLatin              TextInputV1ContentHint = 0x100 // Just latin characters should be entered
	TextInputV1ContentHintMultiline          TextInputV1ContentHint = 0x200 // The text input is multiline
)

func (v TextInputV1ContentHint) String() string {
	return fmt.Sprintf("TextInputV1ContentHint(%x)", uint32(v))
}

// # Content purpose
//
// The content purpose allows to specify the primary purpose of a text
// input.
//
// This allows an input method to show special purpose input panels with
// extra characters or to disallow some characters.
type TextInputV1ContentPurpose int32

const (
	TextInputV1ContentPurposeNormal   TextInputV1ContentPurpose = 0  // Default input, allowing all characters
	TextInputV1ContentPurposeAlpha    TextInputV1ContentPurpose = 1  // Allow only alphabetic characters
	TextInputV1ContentPurposeDigits   TextInputV1ContentPurpose = 2  // Allow only digits
	TextInputV1ContentPurposeNumber   TextInputV1ContentPurpose = 3  // Input a number (including decimal separator and sign)
	TextInputV1ContentPurposePhone    TextInputV1ContentPurpose = 4  // Input a phone number
	TextInputV1ContentPurposeUrl      TextInputV1ContentPurpose = 5  // Input an URL
	TextInputV1ContentPurposeEmail    TextInputV1ContentPurpose = 6  // Input an email address
	TextInputV1ContentPurposeName     TextInputV1ContentPurpose = 7  // Input a name of a person
	TextInputV1ContentPurposePassword TextInputV1ContentPurpose = 8  // Input a password (combine with password or sensitive_data hint)
	TextInputV1ContentPurposeDate     TextInputV1ContentPurpose = 9  // Input a date
	TextInputV1ContentPurposeTime     TextInputV1ContentPurpose = 10 // Input a time
	TextInputV1ContentPurposeDatetime TextInputV1ContentPurpose = 11 // Input a date and time
	TextInputV1ContentPurposeTerminal TextInputV1ContentPurpose = 12 // Input for a terminal
)

const strTextInputV1ContentPurpose = "normalalphadigitsnumberphoneurlemailnamepassworddatetimedatetimeterminal"

var idxTextInputV1ContentPurpose = [...]uint8{0, 6, 11, 17, 23, 28, 31, 36, 40, 48, 52, 56, 64, 72}

func (v TextInputV1ContentPurpose) String() string {
	if v < 0 || v >= TextInputV1ContentPurpose(len(idxTextInputV1ContentPurpose)-1) {
		return fmt.Sprintf("TextInputV1ContentPurpose(%d)", v)
	}
	return strTextInputV1ContentPurpose[idxTextInputV1ContentPurpose[v]:idxTextInputV1ContentPurpose[v+1]]
}

type TextInputV1PreeditStyle int32

const (
	TextInputV1PreeditStyleDefault   TextInputV1PreeditStyle = 0 // Default style for composing text
	TextInputV1PreeditStyleNone      TextInputV1PreeditStyle = 1 // Style should be the same as in non-composing text
	TextInputV1PreeditStyleActive    TextInputV1PreeditStyle = 2
	TextInputV1PreeditStyleInactive  TextInputV1PreeditStyle = 3
	TextInputV1PreeditStyleHighlight TextInputV1PreeditStyle = 4
	TextInputV1PreeditStyleUnderline TextInputV1PreeditStyle = 5
	TextInputV1PreeditStyleSelection TextInputV1PreeditStyle = 6
	TextInputV1PreeditStyleIncorrect TextInputV1PreeditStyle = 7
)

const strTextInputV1PreeditStyle = "defaultnoneactiveinactivehighlightunderlineselectionincorrect"

var idxTextInputV1PreeditStyle = [...]uint8{0, 7, 11, 17, 25, 34, 43, 52, 61}

func (v TextInputV1PreeditStyle) String() string {
	if v < 0 || v >= TextInputV1PreeditStyle(len(idxTextInputV1PreeditStyle)-1) {
		return fmt.Sprintf("TextInputV1PreeditStyle(%d)", v)
	}
	return strTextInputV1PreeditStyle[idxTextInputV1PreeditStyle[v]:idxTextInputV1PreeditStyle[v+1]]
}

type TextInputV1TextDirection int32

const (
	TextInputV1TextDirectionAuto TextInputV1TextDirection = 0 // Automatic text direction based on text and language
	TextInputV1TextDirectionLtr  TextInputV1TextDirection = 1 // Left-to-right
	TextInputV1TextDirectionRtl  TextInputV1TextDirection = 2 // Right-to-left
)

const strTextInputV1TextDirection = "autoltrrtl"

var idxTextInputV1TextDirection = [...]uint8{0, 4, 7, 10}

func (v TextInputV1TextDirection) String() string {
	if v < 0 || v >= TextInputV1TextDirection(len(idxTextInputV1TextDirection)-1) {
		return fmt.Sprintf("TextInputV1TextDirection(%d)", v)
	}
	return strTextInputV1TextDirection[idxTextInputV1TextDirection[v]:idxTextInputV1TextDirection[v+1]]
}

func dispatchTextInputV1Enter(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).Enter
	if F == nil {
		return fmt.Errorf("TextInputV1.Enter has nil callback")
	}

	surface, err := M.ReadObject(O.GetDisplay(), false)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "enter", wl.Object(surface))
	}
	F(O.GetData(), wl.Surface(surface))
	return nil
}

func dispatchTextInputV1Leave(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).Leave
	if F == nil {
		return fmt.Errorf("TextInputV1.Leave has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTextInputV1ModifiersMap(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).ModifiersMap
	if F == nil {
		return fmt.Errorf("TextInputV1.ModifiersMap has nil callback")
	}

	_map, err := M.ReadArray()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "modifiers_map", _map)
	}
	F(O.GetData(), _map)
	return nil
}

func dispatchTextInputV1InputPanelState(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).InputPanelState
	if F == nil {
		return fmt.Errorf("TextInputV1.InputPanelState has nil callback")
	}

	state, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "input_panel_state", state)
	}
	F(O.GetData(), state)
	return nil
}

func dispatchTextInputV1PreeditString(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).PreeditString
	if F == nil {
		return fmt.Errorf("TextInputV1.PreeditString has nil callback")
	}

	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	text, err := M.ReadString(false)
	if err != nil {
		return err
	}
	commit, err := M.ReadString(false)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "preedit_string", serial, text, commit)
	}
	F(O.GetData(), serial, text, commit)
	return nil
}

func dispatchTextInputV1PreeditStyling(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).PreeditStyling
	if F == nil {
		return fmt.Errorf("TextInputV1.PreeditStyling has nil callback")
	}

	index, err := M.ReadUint()
	if err != nil {
		return err
	}
	length, err := M.ReadUint()
	if err != nil {
		return err
	}
	style, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "preedit_styling", index, length, uint32(style))
	}
	F(O.GetData(), index, length, TextInputV1PreeditStyle(style))
	return nil
}

func dispatchTextInputV1PreeditCursor(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).PreeditCursor
	if F == nil {
		return fmt.Errorf("TextInputV1.PreeditCursor has nil callback")
	}

	index, err := M.ReadInt()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "preedit_cursor", index)
	}
	F(O.GetData(), index)
	return nil
}

func dispatchTextInputV1CommitString(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).CommitString
	if F == nil {
		return fmt.Errorf("TextInputV1.CommitString has nil callback")
	}

	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	text, err := M.ReadString(false)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "commit_string", serial, text)
	}
	F(O.GetData(), serial, text)
	return nil
}

func dispatchTextInputV1CursorPosition(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).CursorPosition
	if F == nil {
		return fmt.Errorf("TextInputV1.CursorPosition has nil callback")
	}

	index, err := M.ReadInt()
	if err != nil {
		return err
	}
	anchor, err := M.ReadInt()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "cursor_position", index, anchor)
	}
	F(O.GetData(), index, anchor)
	return nil
}

func dispatchTextInputV1DeleteSurroundingText(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).DeleteSurroundingText
	if F == nil {
		return fmt.Errorf("TextInputV1.DeleteSurroundingText has nil callback")
	}

	index, err := M.ReadInt()
	if err != nil {
		return err
	}
	length, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "delete_surrounding_text", index, length)
	}
	F(O.GetData(), index, length)
	return nil
}

func dispatchTextInputV1Keysym(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).Keysym
	if F == nil {
		return fmt.Errorf("TextInputV1.Keysym has nil callback")
	}

	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	time, err := M.ReadUint()
	if err != nil {
		return err
	}
	sym, err := M.ReadUint()
	if err != nil {
		return err
	}
	state, err := M.ReadUint()
	if err != nil {
		return err
	}
	modifiers, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "keysym", serial, time, sym, state, modifiers)
	}
	F(O.GetData(), serial, time, sym, state, modifiers)
	return nil
}

func dispatchTextInputV1Language(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).Language
	if F == nil {
		return fmt.Errorf("TextInputV1.Language has nil callback")
	}

	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	language, err := M.ReadString(false)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "language", serial, language)
	}
	F(O.GetData(), serial, language)
	return nil
}

func dispatchTextInputV1TextDirection(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TextInputV1Listener).TextDirection
	if F == nil {
		return fmt.Errorf("TextInputV1.TextDirection has nil callback")
	}

	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	direction, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "text_direction", serial, uint32(direction))
	}
	F(O.GetData(), serial, TextInputV1TextDirection(direction))
	return nil
}

// # Request activation
//
// Requests the text_input object to be activated (typically when the
// text entry gets focus).
//
// The seat argument is a wl_seat which maintains the focus for this
// activation. The surface argument is a wl_surface assigned to the
// text_input object and tracked for focus lost. The enter event
// is emitted on successful activation.
func (S *TextInputV1) Activate(seat wl.Seat, surface wl.Surface) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(seat), false)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "activate", wl.Object(seat), wl.Object(surface))
	}
}

// # Request deactivation
//
// Requests the text_input object to be deactivated (typically when the
// text entry lost focus). The seat argument is a wl_seat which was used
// for activation.
func (S *TextInputV1) Deactivate(seat wl.Seat) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(seat), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "deactivate", wl.Object(seat))
	}
}

// # Show input panels
//
// Requests input panels (virtual keyboard) to show.
func (S *TextInputV1) ShowInputPanel() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "show_input_panel")
	}
}

// # Hide input panels
//
// Requests input panels (virtual keyboard) to hide.
func (S *TextInputV1) HideInputPanel() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "hide_input_panel")
	}
}

// # Reset
//
// Should be called by an editor widget when the input state should be
// reset, for example after the text was changed outside of the normal
// input method flow.
func (S *TextInputV1) Reset() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 4)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "reset")
	}
}

// # Sets the surrounding text
//
// Sets the plain surrounding text around the input position. Text is
// UTF-8 encoded. Cursor is the byte offset within the
// surrounding text. Anchor is the byte offset of the
// selection anchor within the surrounding text. If there is no selected
// text anchor, then it is the same as cursor.
func (S *TextInputV1) SetSurroundingText(text string, cursor uint32, anchor uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(text, false)
	M.WriteUint(cursor)
	M.WriteUint(anchor)
	M.WriteHeader(O.GetId(), 5)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_surrounding_text", text, cursor, anchor)
	}
}

// # Set content purpose and hint
//
// Sets the content purpose and content hint. While the purpose is the
// basic purpose of an input field, the hint flags allow to modify some
// of the behavior.
//
// When no content type is explicitly set, a normal content purpose with
// default hints (auto completion, auto correction, auto capitalization)
// should be assumed.
func (S *TextInputV1) SetContentType(hint TextInputV1ContentHint, purpose TextInputV1ContentPurpose) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(uint32(hint))
	M.WriteUint(uint32(purpose))
	M.WriteHeader(O.GetId(), 6)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_content_type", uint32(hint), uint32(purpose))
	}
}

func (S *TextInputV1) SetCursorRectangle(x int32, y int32, width int32, height int32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteInt(x)
	M.WriteInt(y)
	M.WriteInt(width)
	M.WriteInt(height)
	M.WriteHeader(O.GetId(), 7)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_cursor_rectangle", x, y, width, height)
	}
}

// # Sets preferred language
//
// Sets a specific language. This allows for example a virtual keyboard to
// show a language specific layout. The "language" argument is an RFC-3066
// format language tag.
//
// It could be used for example in a word processor to indicate the
// language of the currently edited document or in an instant message
// application which tracks languages of contacts.
func (S *TextInputV1) SetPreferredLanguage(language string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(language, false)
	M.WriteHeader(O.GetId(), 8)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_preferred_language", language)
	}
}

func (S *TextInputV1) CommitState(serial uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(serial)
	M.WriteHeader(O.GetId(), 9)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "commit_state", serial)
	}
}

func (S *TextInputV1) InvokeAction(button uint32, index uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(button)
	M.WriteUint(index)
	M.WriteHeader(O.GetId(), 10)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "invoke_action", button, index)
	}
}

// # Text input manager
//
// A factory for text_input objects. This object is a global singleton.
type TextInputManagerV1 wl.Object

// Note: Do not modify this variable.
var TextInputManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_text_input_manager_v1",
}

// Destroy renders the TextInputManagerV1 inert and prepares to recycle its ID.
func (o *TextInputManagerV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

// # Create text input
//
// Creates a new text_input object.
func (S *TextInputManagerV1) CreateTextInput() TextInputV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &TextInputV1Interface)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_text_input", wl.NewId(R))
	}
	return TextInputV1(R)
}
