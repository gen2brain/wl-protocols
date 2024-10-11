// Copyright © 2017 Collabora, Ltd.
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

import "codeberg.org/tesselslate/wl"

// # Context object for high-resolution input timestamps
//
// A global interface used for requesting high-resolution timestamps
// for input events.
type InputTimestampsManagerV1 wl.Object

// Note: Do not modify this variable.
var InputTimestampsManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_input_timestamps_manager_v1",
}

// # Destroy the input timestamps manager object
//
// Informs the server that the client will no longer be using this
// protocol object. Existing objects created by this object are not
// affected.
func (S *InputTimestampsManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Subscribe to high-resolution keyboard timestamp events
//
// Creates a new input timestamps object that represents a subscription
// to high-resolution timestamp events for all wl_keyboard events that
// carry a timestamp.
//
// If the associated wl_keyboard object is invalidated, either through
// client action (e.g. release) or server-side changes, the input
// timestamps object becomes inert and the client should destroy it
// by calling zwp_input_timestamps_v1.destroy.
func (S *InputTimestampsManagerV1) GetKeyboardTimestamps(keyboard wl.Keyboard) InputTimestampsV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &InputTimestampsV1Interface)
	M.WriteObject(wl.Object(keyboard), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_keyboard_timestamps", wl.NewId(R), wl.Object(keyboard))
	}
	return InputTimestampsV1(R)
}

// # Subscribe to high-resolution pointer timestamp events
//
// Creates a new input timestamps object that represents a subscription
// to high-resolution timestamp events for all wl_pointer events that
// carry a timestamp.
//
// If the associated wl_pointer object is invalidated, either through
// client action (e.g. release) or server-side changes, the input
// timestamps object becomes inert and the client should destroy it
// by calling zwp_input_timestamps_v1.destroy.
func (S *InputTimestampsManagerV1) GetPointerTimestamps(pointer wl.Pointer) InputTimestampsV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &InputTimestampsV1Interface)
	M.WriteObject(wl.Object(pointer), false)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_pointer_timestamps", wl.NewId(R), wl.Object(pointer))
	}
	return InputTimestampsV1(R)
}

// # Subscribe to high-resolution touch timestamp events
//
// Creates a new input timestamps object that represents a subscription
// to high-resolution timestamp events for all wl_touch events that
// carry a timestamp.
//
// If the associated wl_touch object becomes invalid, either through
// client action (e.g. release) or server-side changes, the input
// timestamps object becomes inert and the client should destroy it
// by calling zwp_input_timestamps_v1.destroy.
func (S *InputTimestampsManagerV1) GetTouchTimestamps(touch wl.Touch) InputTimestampsV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &InputTimestampsV1Interface)
	M.WriteObject(wl.Object(touch), false)
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_touch_timestamps", wl.NewId(R), wl.Object(touch))
	}
	return InputTimestampsV1(R)
}

// # Context object for input timestamps
//
// Provides high-resolution timestamp events for a set of subscribed input
// events. The set of subscribed input events is determined by the
// zwp_input_timestamps_manager_v1 request used to create this object.
type InputTimestampsV1 wl.Object

type InputTimestampsV1Listener struct {
	// # High-resolution timestamp event
	//
	// The timestamp event is associated with the first subsequent input event
	// carrying a timestamp which belongs to the set of input events this
	// object is subscribed to.
	//
	// The timestamp provided by this event is a high-resolution version of
	// the timestamp argument of the associated input event. The provided
	// timestamp is in the same clock domain and is at least as accurate as
	// the associated input event timestamp.
	//
	// The timestamp is expressed as tv_sec_hi, tv_sec_lo, tv_nsec triples,
	// each component being an unsigned 32-bit value. Whole seconds are in
	// tv_sec which is a 64-bit value combined from tv_sec_hi and tv_sec_lo,
	// and the additional fractional part in tv_nsec as nanoseconds. Hence,
	// for valid timestamps tv_nsec must be in [0, 999999999].
	Timestamp func(data any, self InputTimestampsV1, tvSecHi uint32, tvSecLo uint32, tvNsec uint32) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var InputTimestampsV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchInputTimestampsV1Timestamp},
	NumFd:    []int{0},
	Name:     "zwp_input_timestamps_v1",
}

// SetListener sets the event listener for the InputTimestampsV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *InputTimestampsV1) SetListener(listener InputTimestampsV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchInputTimestampsV1Timestamp(O wl.Object, M wl.Message) error {
	tvSecHi, err := M.ReadUint()
	if err != nil {
		return err
	}
	tvSecLo, err := M.ReadUint()
	if err != nil {
		return err
	}
	tvNsec, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(InputTimestampsV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "timestamp", tvSecHi, tvSecLo, tvNsec)
		return nil
	}

	F := L.Timestamp
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "timestamp", tvSecHi, tvSecLo, tvNsec)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), InputTimestampsV1(O), tvSecHi, tvSecLo, tvNsec)
	}
	return R
}

// # Destroy the input timestamps object
//
// Informs the server that the client will no longer be using this
// protocol object. After the server processes the request, no more
// timestamp events will be emitted.
func (S *InputTimestampsV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
