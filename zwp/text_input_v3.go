// Copyright © 2012, 2013 Intel Corporation
// Copyright © 2015, 2016 Jan Arne Petersen
// Copyright © 2017, 2018 Red Hat, Inc.
// Copyright © 2018       Purism SPC
//
// Permission to use, copy, modify, distribute, and sell this
// software and its documentation for any purpose is hereby granted
// without fee, provided that the above copyright notice appear in
// all copies and that both that copyright notice and this permission
// notice appear in supporting documentation, and that the name of
// the copyright holders not be used in advertising or publicity
// pertaining to distribution of the software without specific,
// written prior permission.  The copyright holders make no
// representations about the suitability of this software for any
// purpose.  It is provided "as is" without express or implied
// warranty.
//
// THE COPYRIGHT HOLDERS DISCLAIM ALL WARRANTIES WITH REGARD TO THIS
// SOFTWARE, INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY AND
// FITNESS, IN NO EVENT SHALL THE COPYRIGHT HOLDERS BE LIABLE FOR ANY
// SPECIAL, INDIRECT OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
// WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN
// AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION,
// ARISING OUT OF OR IN CONNECTION WITH THE USE OR PERFORMANCE OF
// THIS SOFTWARE.

package zwp

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Text input
//
// The zwp_text_input_v3 interface represents text input and input methods
// associated with a seat. It provides enter/leave events to follow the
// text input focus for a seat.
//
// Requests are used to enable/disable the text-input object and set
// state information like surrounding and selected text or the content type.
// The information about the entered text is sent to the text-input object
// via the preedit_string and commit_string events.
//
// Text is valid UTF-8 encoded, indices and lengths are in bytes. Indices
// must not point to middle bytes inside a code point: they must either
// point to the first byte of a code point or to the end of the buffer.
// Lengths must be measured between two valid indices.
//
// Focus moving throughout surfaces will result in the emission of
// zwp_text_input_v3.enter and zwp_text_input_v3.leave events. The focused
// surface must commit zwp_text_input_v3.enable and
// zwp_text_input_v3.disable requests as the keyboard focus moves across
// editable and non-editable elements of the UI. Those two requests are not
// expected to be paired with each other, the compositor must be able to
// handle consecutive series of the same request.
//
// State is sent by the state requests (set_surrounding_text,
// set_content_type and set_cursor_rectangle) and a commit request. After an
// enter event or disable request all state information is invalidated and
// needs to be resent by the client.
type TextInputV3 wl.Object

type TextInputV3Listener struct {
	// # Enter event
	//
	// Notification that this seat's text-input focus is on a certain surface.
	//
	// If client has created multiple text input objects, compositor must send
	// this event to all of them.
	//
	// When the seat has the keyboard capability the text-input focus follows
	// the keyboard focus. This event sets the current surface for the
	// text-input object.
	Enter func(data any, self TextInputV3, surface wl.Surface) error

	// # Leave event
	//
	// Notification that this seat's text-input focus is no longer on a
	// certain surface. The client should reset any preedit string previously
	// set.
	//
	// The leave notification clears the current surface. It is sent before
	// the enter notification for the new focus. After leave event, compositor
	// must ignore requests from any text input instances until next enter
	// event.
	//
	// When the seat has the keyboard capability the text-input focus follows
	// the keyboard focus.
	Leave func(data any, self TextInputV3, surface wl.Surface) error

	// # Pre-edit
	//
	// Notify when a new composing text (pre-edit) should be set at the
	// current cursor position. Any previously set composing text must be
	// removed. Any previously existing selected text must be removed.
	//
	// The argument text contains the pre-edit string buffer.
	//
	// The parameters cursor_begin and cursor_end are counted in bytes
	// relative to the beginning of the submitted text buffer. Cursor should
	// be hidden when both are equal to -1.
	//
	// They could be represented by the client as a line if both values are
	// the same, or as a text highlight otherwise.
	//
	// Values set with this event are double-buffered. They must be applied
	// and reset to initial on the next zwp_text_input_v3.done event.
	//
	// The initial value of text is an empty string, and cursor_begin,
	// cursor_end and cursor_hidden are all 0.
	PreeditString func(data any, self TextInputV3, text string, cursorBegin int32, cursorEnd int32) error

	// # Text commit
	//
	// Notify when text should be inserted into the editor widget. The text to
	// commit could be either just a single character after a key press or the
	// result of some composing (pre-edit).
	//
	// Values set with this event are double-buffered. They must be applied
	// and reset to initial on the next zwp_text_input_v3.done event.
	//
	// The initial value of text is an empty string.
	CommitString func(data any, self TextInputV3, text string) error

	// # Delete surrounding text
	//
	// Notify when the text around the current cursor position should be
	// deleted.
	//
	// Before_length and after_length are the number of bytes before and after
	// the current cursor index (excluding the selection) to delete.
	//
	// If a preedit text is present, in effect before_length is counted from
	// the beginning of it, and after_length from its end (see done event
	// sequence).
	//
	// Values set with this event are double-buffered. They must be applied
	// and reset to initial on the next zwp_text_input_v3.done event.
	//
	// The initial values of both before_length and after_length are 0.
	DeleteSurroundingText func(data any, self TextInputV3, beforeLength uint32, afterLength uint32) error

	// # Apply changes
	//
	// Instruct the application to apply changes to state requested by the
	// preedit_string, commit_string delete_surrounding_text, and action
	// events.
	//
	// The state relating to these events is double-buffered, and each one
	// modifies the pending state. This event replaces the current state with
	// the pending state.
	//
	// The application must proceed by evaluating the changes in the following
	// order:
	//
	// 1. Replace existing preedit string with the cursor.
	// 2. Delete requested surrounding text.
	// 3. Insert commit string with the cursor at its end.
	// 4. Calculate surrounding text to send.
	// 5. Insert new preedit text in cursor position.
	// 6. Place cursor inside preedit text.
	// 7. Perform the requested action.
	//
	// The serial number reflects the last state of the zwp_text_input_v3
	// object known to the compositor. The value of the serial argument must
	// be equal to the number of commit requests already issued on that object.
	//
	// When the client receives a done event with a serial different than the
	// number of past commit requests, it must proceed with evaluating and
	// applying the changes as normal, except it should not change the current
	// state of the zwp_text_input_v3 object. All pending state requests
	// (set_surrounding_text, set_content_type and set_cursor_rectangle) on
	// the zwp_text_input_v3 object should be sent and committed after
	// receiving a zwp_text_input_v3.done event with a matching serial.
	Done func(data any, self TextInputV3, serial uint32) error

	// # Action performed
	//
	// An action was performed on this text input.
	//
	// Values set with this event are double-buffered. They must be applied
	// and reset to initial on the next zwp_text_input_v3.done event.
	//
	// The initial value of action is none.
	Action func(data any, self TextInputV3, action TextInputV3Action, serial uint32) error

	// # Notify of language selection
	//
	// Notify the application of language used by the input method.
	//
	// This event will be sent on creation if known and for all subsequent changes.
	//
	// The language should be specified as an IETF BCP 47 tag.
	// Setting an empty string will reset any known language back to the default unknown state.
	Language func(data any, self TextInputV3, language string) error

	// # Pre-edit
	//
	// Notify of contextual hints for the pre-edit string. This
	// event is always sent together with a zwp_text_input_v3.preedit_string
	// event.
	//
	// The parameters start and end are counted in bytes relative to the
	// beginning of the text buffer submitted through
	// zwp_text_input_v3.preedit_string, and represent the substring in the
	// pre-edit text affected by the hint.
	//
	// Multiple events may be submitted if the preedit string has different
	// sections. The extent of hints may overlap. The parts of the preedit
	// string that are not covered by any zwp_text_input_v3.preedit_hint event,
	// the text will be considered unhinted. This is also the case if no
	// preedit_hint event is sent.
	//
	// Clients should provide recognizable visuals to these hints. if they are
	// unable to comply with this requisition, it may be preferable for them
	// keep the preedit_shown content hint disabled.
	//
	// Values set with this event are double-buffered. They must be applied
	// and reset on the next zwp_text_input_v3.done event.
	PreeditHint func(data any, self TextInputV3, start uint32, end uint32, hint TextInputV3PreeditHint) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var TextInputV3Interface = wl.Interface{
	ErrorStr: errorStrTextInputV3,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTextInputV3Enter, dispatchTextInputV3Leave, dispatchTextInputV3PreeditString, dispatchTextInputV3CommitString, dispatchTextInputV3DeleteSurroundingText, dispatchTextInputV3Done, dispatchTextInputV3Action, dispatchTextInputV3Language, dispatchTextInputV3PreeditHint},
	NumFd:    []int{0, 0, 0, 0, 0, 0, 0, 0, 0},
	Name:     "zwp_text_input_v3",
}

func errorStrTextInputV3(code uint32) string {
	return TextInputV3Error(code).String()
}

// SetListener sets the event listener for the TextInputV3. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TextInputV3) SetListener(listener TextInputV3Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

// # Text change reason
//
// Reason for the change of surrounding text or cursor posision.
type TextInputV3ChangeCause int32

const (
	TextInputV3ChangeCauseInputMethod TextInputV3ChangeCause = 0 // Input method caused the change
	TextInputV3ChangeCauseOther       TextInputV3ChangeCause = 1 // Something else than the input method caused the change
)

const strTextInputV3ChangeCause = "input_methodother"

var idxTextInputV3ChangeCause = [...]uint8{0, 12, 17}

func (v TextInputV3ChangeCause) String() string {
	if v < 0 || v >= TextInputV3ChangeCause(len(idxTextInputV3ChangeCause)-1) {
		return fmt.Sprintf("TextInputV3ChangeCause(%d)", v)
	}
	return strTextInputV3ChangeCause[idxTextInputV3ChangeCause[v]:idxTextInputV3ChangeCause[v+1]]
}

// # Content hint
//
// Content hint is a bitmask to allow to modify the behavior of the text
// input.
type TextInputV3ContentHint uint32

const (
	TextInputV3ContentHintNone                  TextInputV3ContentHint = 0x0    // No special behavior
	TextInputV3ContentHintCompletion            TextInputV3ContentHint = 0x1    // Suggest word completions
	TextInputV3ContentHintSpellcheck            TextInputV3ContentHint = 0x2    // Suggest word corrections
	TextInputV3ContentHintAutoCapitalization    TextInputV3ContentHint = 0x4    // Switch to uppercase letters at the start of a sentence
	TextInputV3ContentHintLowercase             TextInputV3ContentHint = 0x8    // Prefer lowercase letters
	TextInputV3ContentHintUppercase             TextInputV3ContentHint = 0x10   // Prefer uppercase letters
	TextInputV3ContentHintTitlecase             TextInputV3ContentHint = 0x20   // Prefer casing for titles and headings (can be language dependent)
	TextInputV3ContentHintHiddenText            TextInputV3ContentHint = 0x40   // Characters should be hidden
	TextInputV3ContentHintSensitiveData         TextInputV3ContentHint = 0x80   // Typed text should not be stored
	TextInputV3ContentHintLatin                 TextInputV3ContentHint = 0x100  // Just Latin characters should be entered
	TextInputV3ContentHintMultiline             TextInputV3ContentHint = 0x200  // The text input is multiline
	TextInputV3ContentHintOnScreenInputProvided TextInputV3ContentHint = 0x400  // An on-screen way to fill in the input is already provided by the client
	TextInputV3ContentHintNoEmoji               TextInputV3ContentHint = 0x800  // Prefer not offering emoji support
	TextInputV3ContentHintPreeditShown          TextInputV3ContentHint = 0x1000 // The text input will display preedit text in place
)

func (v TextInputV3ContentHint) String() string {
	return fmt.Sprintf("TextInputV3ContentHint(%x)", uint32(v))
}

// # Content purpose
//
// The content purpose allows to specify the primary purpose of a text
// input.
//
// This allows an input method to show special purpose input panels with
// extra characters or to disallow some characters.
type TextInputV3ContentPurpose int32

const (
	TextInputV3ContentPurposeNormal   TextInputV3ContentPurpose = 0  // Default input, allowing all characters
	TextInputV3ContentPurposeAlpha    TextInputV3ContentPurpose = 1  // Allow only alphabetic characters
	TextInputV3ContentPurposeDigits   TextInputV3ContentPurpose = 2  // Allow only digits
	TextInputV3ContentPurposeNumber   TextInputV3ContentPurpose = 3  // Input a number (including decimal separator and sign)
	TextInputV3ContentPurposePhone    TextInputV3ContentPurpose = 4  // Input a phone number
	TextInputV3ContentPurposeUrl      TextInputV3ContentPurpose = 5  // Input an URL
	TextInputV3ContentPurposeEmail    TextInputV3ContentPurpose = 6  // Input an email address
	TextInputV3ContentPurposeName     TextInputV3ContentPurpose = 7  // Input a name of a person
	TextInputV3ContentPurposePassword TextInputV3ContentPurpose = 8  // Input a password (combine with sensitive_data hint)
	TextInputV3ContentPurposePin      TextInputV3ContentPurpose = 9  // Input is a numeric password (combine with sensitive_data hint)
	TextInputV3ContentPurposeDate     TextInputV3ContentPurpose = 10 // Input a date
	TextInputV3ContentPurposeTime     TextInputV3ContentPurpose = 11 // Input a time
	TextInputV3ContentPurposeDatetime TextInputV3ContentPurpose = 12 // Input a date and time
	TextInputV3ContentPurposeTerminal TextInputV3ContentPurpose = 13 // Input for a terminal
)

const strTextInputV3ContentPurpose = "normalalphadigitsnumberphoneurlemailnamepasswordpindatetimedatetimeterminal"

var idxTextInputV3ContentPurpose = [...]uint8{0, 6, 11, 17, 23, 28, 31, 36, 40, 48, 51, 55, 59, 67, 75}

func (v TextInputV3ContentPurpose) String() string {
	if v < 0 || v >= TextInputV3ContentPurpose(len(idxTextInputV3ContentPurpose)-1) {
		return fmt.Sprintf("TextInputV3ContentPurpose(%d)", v)
	}
	return strTextInputV3ContentPurpose[idxTextInputV3ContentPurpose[v]:idxTextInputV3ContentPurpose[v+1]]
}

type TextInputV3Error int32

const (
	TextInputV3ErrorInvalidAction TextInputV3Error = 0 // An invalid or duplicate action was specified
)

const strTextInputV3Error = "invalid_action"

var idxTextInputV3Error = [...]uint8{0, 14}

func (v TextInputV3Error) String() string {
	if v < 0 || v >= TextInputV3Error(len(idxTextInputV3Error)-1) {
		return fmt.Sprintf("TextInputV3Error(%d)", v)
	}
	return strTextInputV3Error[idxTextInputV3Error[v]:idxTextInputV3Error[v+1]]
}

// # Action
//
// A possible action to perform on a text input.
//
// The submit action is intended for input entries that expect some sort of
// activation after user interaction, e.g. the URL entry in a browser.
type TextInputV3Action int32

const (
	TextInputV3ActionNone   TextInputV3Action = 0 // No action
	TextInputV3ActionSubmit TextInputV3Action = 1 // The action is submitted
)

const strTextInputV3Action = "nonesubmit"

var idxTextInputV3Action = [...]uint8{0, 4, 10}

func (v TextInputV3Action) String() string {
	if v < 0 || v >= TextInputV3Action(len(idxTextInputV3Action)-1) {
		return fmt.Sprintf("TextInputV3Action(%d)", v)
	}
	return strTextInputV3Action[idxTextInputV3Action[v]:idxTextInputV3Action[v+1]]
}

// # Preedit style hint
//
// Style hints for the preedit string.
type TextInputV3PreeditHint int32

const (
	TextInputV3PreeditHintWhole         TextInputV3PreeditHint = 1 // Simple pre-edit text style, typically underlined
	TextInputV3PreeditHintSelection     TextInputV3PreeditHint = 2 // Hint for a selected piece of text, e.g. per-character navigation and composition
	TextInputV3PreeditHintPrediction    TextInputV3PreeditHint = 3 // Predicted text, not typed by the user
	TextInputV3PreeditHintPrefix        TextInputV3PreeditHint = 4 // Prefixed text not being currently edited, e.g. prior to a 'selection' section
	TextInputV3PreeditHintSuffix        TextInputV3PreeditHint = 5 // Suffixed text not being currently edited, e.g. after a 'selection' section
	TextInputV3PreeditHintSpellingError TextInputV3PreeditHint = 6 // Spelling error
	TextInputV3PreeditHintComposeError  TextInputV3PreeditHint = 7 // Wrong composition, e.g. user input that can not be transliterated
)

const strTextInputV3PreeditHint = "wholeselectionpredictionprefixsuffixspelling_errorcompose_error"

var mapTextInputV3PreeditHint = map[TextInputV3PreeditHint]string{1: strTextInputV3PreeditHint[0:5], 2: strTextInputV3PreeditHint[5:14], 3: strTextInputV3PreeditHint[14:24], 4: strTextInputV3PreeditHint[24:30], 5: strTextInputV3PreeditHint[30:36], 6: strTextInputV3PreeditHint[36:50], 7: strTextInputV3PreeditHint[50:63]}

func (v TextInputV3PreeditHint) String() string {
	if str, ok := mapTextInputV3PreeditHint[v]; ok {
		return str
	}
	return fmt.Sprintf("TextInputV3PreeditHint(%d)", v)
}

func dispatchTextInputV3Enter(O wl.Object, M wl.Message) error {
	surface, err := M.ReadObject(O.GetDisplay(), false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(TextInputV3Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "enter", wl.Object(surface))
		return nil
	}

	F := L.Enter
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "enter", wl.Object(surface))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), TextInputV3(O), wl.Surface(surface))
	}
	return R
}

func dispatchTextInputV3Leave(O wl.Object, M wl.Message) error {
	surface, err := M.ReadObject(O.GetDisplay(), false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(TextInputV3Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "leave", wl.Object(surface))
		return nil
	}

	F := L.Leave
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "leave", wl.Object(surface))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), TextInputV3(O), wl.Surface(surface))
	}
	return R
}

func dispatchTextInputV3PreeditString(O wl.Object, M wl.Message) error {
	text, err := M.ReadString(true)
	if err != nil {
		return err
	}
	cursorBegin, err := M.ReadInt()
	if err != nil {
		return err
	}
	cursorEnd, err := M.ReadInt()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(TextInputV3Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "preedit_string", text, cursorBegin, cursorEnd)
		return nil
	}

	F := L.PreeditString
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "preedit_string", text, cursorBegin, cursorEnd)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), TextInputV3(O), text, cursorBegin, cursorEnd)
	}
	return R
}

func dispatchTextInputV3CommitString(O wl.Object, M wl.Message) error {
	text, err := M.ReadString(true)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(TextInputV3Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "commit_string", text)
		return nil
	}

	F := L.CommitString
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "commit_string", text)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), TextInputV3(O), text)
	}
	return R
}

func dispatchTextInputV3DeleteSurroundingText(O wl.Object, M wl.Message) error {
	beforeLength, err := M.ReadUint()
	if err != nil {
		return err
	}
	afterLength, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(TextInputV3Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "delete_surrounding_text", beforeLength, afterLength)
		return nil
	}

	F := L.DeleteSurroundingText
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "delete_surrounding_text", beforeLength, afterLength)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), TextInputV3(O), beforeLength, afterLength)
	}
	return R
}

func dispatchTextInputV3Done(O wl.Object, M wl.Message) error {
	serial, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(TextInputV3Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "done", serial)
		return nil
	}

	F := L.Done
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "done", serial)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), TextInputV3(O), serial)
	}
	return R
}

func dispatchTextInputV3Action(O wl.Object, M wl.Message) error {
	action, err := M.ReadUint()
	if err != nil {
		return err
	}
	serial, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(TextInputV3Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "action", uint32(action), serial)
		return nil
	}

	F := L.Action
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "action", uint32(action), serial)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), TextInputV3(O), TextInputV3Action(action), serial)
	}
	return R
}

func dispatchTextInputV3Language(O wl.Object, M wl.Message) error {
	language, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(TextInputV3Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "language", language)
		return nil
	}

	F := L.Language
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "language", language)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), TextInputV3(O), language)
	}
	return R
}

func dispatchTextInputV3PreeditHint(O wl.Object, M wl.Message) error {
	start, err := M.ReadUint()
	if err != nil {
		return err
	}
	end, err := M.ReadUint()
	if err != nil {
		return err
	}
	hint, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(TextInputV3Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "preedit_hint", start, end, uint32(hint))
		return nil
	}

	F := L.PreeditHint
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "preedit_hint", start, end, uint32(hint))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), TextInputV3(O), start, end, TextInputV3PreeditHint(hint))
	}
	return R
}

// # Destroy the wp_text_input
//
// Destroy the wp_text_input object. Also disables all surfaces enabled
// through this wp_text_input object.
func (S *TextInputV3) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Request text input to be enabled
//
// Requests text input on the surface previously obtained from the enter
// event.
//
// This request must be issued every time the focused text input changes
// to a new one, including within the current surface. Use
// zwp_text_input_v3.disable when there is no longer any input focus on
// the current surface.
//
// Clients must not enable more than one text input on the single seat
// and should disable the current text input before enabling the new one.
// Requests to enable a text input when another text input is enabled
// on the same seat must be ignored by compositor.
//
// This request resets all state associated with previous enable, disable,
// set_surrounding_text, set_text_change_cause, set_content_type, and
// set_cursor_rectangle requests, as well as the state associated with
// preedit_string, commit_string, and delete_surrounding_text events.
//
// The set_surrounding_text, set_content_type and set_cursor_rectangle
// requests must follow if the text input supports the necessary
// functionality.
//
// State set with this request is double-buffered. It will get applied on
// the next zwp_text_input_v3.commit request, and stay valid until the
// next committed enable or disable request.
//
// The changes must be applied by the compositor after issuing a
// zwp_text_input_v3.commit request.
func (S *TextInputV3) Enable() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "enable")
	}
}

// # Disable text input on a surface
//
// Explicitly disable text input on the current surface (typically when
// there is no focus on any text entry inside the surface).
//
// State set with this request is double-buffered. It will get applied on
// the next zwp_text_input_v3.commit request.
func (S *TextInputV3) Disable() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "disable")
	}
}

// # Sets the surrounding text
//
// Sets the surrounding plain text around the input, excluding the preedit
// text.
//
// The client should notify the compositor of any changes in any of the
// values carried with this request, including changes caused by handling
// incoming text-input events as well as changes caused by other
// mechanisms like keyboard typing.
//
// If the client is unaware of the text around the cursor, it should not
// issue this request, to signify lack of support to the compositor.
//
// Text is UTF-8 encoded, and should include the cursor position, the
// complete selection and additional characters before and after them.
// There is a maximum length of wayland messages, so text can not be
// longer than 4000 bytes.
//
// Cursor is the byte offset of the cursor within text buffer.
//
// Anchor is the byte offset of the selection anchor within text buffer.
// If there is no selected text, anchor is the same as cursor.
//
// If any preedit text is present, it is replaced with a cursor for the
// purpose of this event.
//
// Values set with this request are double-buffered. They will get applied
// on the next zwp_text_input_v3.commit request, and stay valid until the
// next committed enable or disable request.
//
// The initial state for affected fields is empty, meaning that the text
// input does not support sending surrounding text. If the empty values
// get applied, subsequent attempts to change them may have no effect.
func (S *TextInputV3) SetSurroundingText(text string, cursor int32, anchor int32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(text, false)
	M.WriteInt(cursor)
	M.WriteInt(anchor)
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_surrounding_text", text, cursor, anchor)
	}
}

// # Indicates the cause of surrounding text change
//
// Tells the compositor why the text surrounding the cursor changed.
//
// Whenever the client detects an external change in text, cursor, or
// anchor posision, it must issue this request to the compositor. This
// request is intended to give the input method a chance to update the
// preedit text in an appropriate way, e.g. by removing it when the user
// starts typing with a keyboard.
//
// cause describes the source of the change.
//
// The value set with this request is double-buffered. It must be applied
// and reset to initial at the next zwp_text_input_v3.commit request.
//
// The initial value of cause is input_method.
func (S *TextInputV3) SetTextChangeCause(cause TextInputV3ChangeCause) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(uint32(cause))
	M.WriteHeader(O.GetId(), 4)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_text_change_cause", uint32(cause))
	}
}

// # Set content purpose and hint
//
// Sets the content purpose and content hint. While the purpose is the
// basic purpose of an input field, the hint flags allow to modify some of
// the behavior.
//
// Values set with this request are double-buffered. They will get applied
// on the next zwp_text_input_v3.commit request.
// Subsequent attempts to update them may have no effect. The values
// remain valid until the next committed enable or disable request.
//
// The initial value for hint is none, and the initial value for purpose
// is normal.
func (S *TextInputV3) SetContentType(hint TextInputV3ContentHint, purpose TextInputV3ContentPurpose) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(uint32(hint))
	M.WriteUint(uint32(purpose))
	M.WriteHeader(O.GetId(), 5)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_content_type", uint32(hint), uint32(purpose))
	}
}

// # Set cursor position
//
// Marks an area around the cursor as a x, y, width, height rectangle in
// surface local coordinates.
//
// Allows the compositor to put a window with word suggestions near the
// cursor, without obstructing the text being input.
//
// If the client is unaware of the position of edited text, it should not
// issue this request, to signify lack of support to the compositor.
//
// Values set with this request are double-buffered. They will get applied
// on the next zwp_text_input_v3.commit request, and stay valid until the
// next committed enable or disable request.
//
// The initial values describing a cursor rectangle are empty. That means
// the text input does not support describing the cursor area. If the
// empty values get applied, subsequent attempts to change them may have
// no effect.
//
// As of version 2, the zwp_text_input_v3.commit request does not apply
// values sent with this request. Instead, it stores them in a separate
// "committed" area. The committed values, if still valid, get applied on
// the next wl_surface.commit request on the surface with text-input focus.
// Both committed and applied values get invalidated on:
//
// - the next committed enable or disable request, or
// - a change of the focused surface of the text-input (leave or enter events).
//
// This double stage application allows the compositor to position
// the input method popup in the same frame as the contents
// of the text on the surface are updated.
func (S *TextInputV3) SetCursorRectangle(x int32, y int32, width int32, height int32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteInt(x)
	M.WriteInt(y)
	M.WriteInt(width)
	M.WriteInt(height)
	M.WriteHeader(O.GetId(), 6)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_cursor_rectangle", x, y, width, height)
	}
}

// # Commit state
//
// Atomically applies state changes recently sent to the compositor.
//
// The commit request establishes and updates the state of the client, and
// must be issued after any changes to apply them.
//
// Text input state (enabled status, content purpose, content hint,
// surrounding text and change cause, cursor rectangle) is conceptually
// double-buffered within the context of a text input, i.e. between a
// committed enable request and the following committed enable or disable
// request.
//
// Protocol requests modify the pending state, as opposed to the current
// state in use by the input method. A commit request atomically applies
// all pending state, replacing the current state. After commit, the new
// pending state is as documented for each related request.
//
// Requests are applied in the order of arrival.
//
// Neither current nor pending state are modified unless noted otherwise.
//
// The compositor must count the number of commit requests coming from
// each zwp_text_input_v3 object and use the count as the serial in done
// events.
func (S *TextInputV3) Commit() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 7)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "commit")
	}
}

// # Set the available actions
//
// Set the actions available for this text input.
//
// Values set with this request are double-buffered. They will get applied
// on the next zwp_text_input_v3.commit request.
//
// If the available_actions array contains the none action, or contains the
// same action multiple times, the compositor must raise the invalid_action
// protocol error.
//
// Initially, no actions are available.
func (S *TextInputV3) SetAvailableActions(availableActions []byte) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteArray(availableActions)
	M.WriteHeader(O.GetId(), 8)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_available_actions", availableActions)
	}
}

// # Show input panel
//
// Requests an input panel to be shown (e.g. a on-screen keyboard).
//
// This request only hints the desired interaction pattern from the
// client side, and its effect may be ignored by compositors given
// other environmental factors. Repeated calls will be ignored.
func (S *TextInputV3) ShowInputPanel() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 9)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "show_input_panel")
	}
}

// # Hide input panel
//
// Requests an input panel to be hidden.
//
// This request only hints the desired interaction pattern from the
// client side, and its effect may be ignored by compositors given
// other environmental factors. Repeated calls will be ignored.
func (S *TextInputV3) HideInputPanel() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 10)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "hide_input_panel")
	}
}

// # Text input manager
//
// A factory for text-input objects. This object is a global singleton.
type TextInputManagerV3 wl.Object

// Note: Do not modify this variable.
var TextInputManagerV3Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_text_input_manager_v3",
}

// # Destroy the wp_text_input_manager
//
// Destroy the wp_text_input_manager object.
func (S *TextInputManagerV3) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create a new text input object
//
// Creates a new text-input object for a given seat.
func (S *TextInputManagerV3) GetTextInput(seat wl.Seat) TextInputV3 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &TextInputV3Interface)
	M.WriteObject(wl.Object(seat), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_text_input", wl.NewId(R), wl.Object(seat))
	}
	return TextInputV3(R)
}
