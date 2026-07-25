// Copyright © 2015, 2021 Red Hat Inc.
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

import "codeberg.org/tesselslate/wl"

// # Touchpad gestures
//
// A global interface to provide semantic touchpad gestures for a given
// pointer.
//
// Three gestures are currently supported: swipe, pinch, and hold.
// Pinch and swipe gestures follow a three-stage cycle: begin, update,
// end. Hold gestures follow a two-stage cycle: begin and end. All
// gestures are identified by a unique id.
//
// Warning! The protocol described in this file is experimental and
// backward incompatible changes may be made. Backward compatible changes
// may be added together with the corresponding interface version bump.
// Backward incompatible changes are done by bumping the version number in
// the protocol and interface names and resetting the interface version.
// Once the protocol is to be declared stable, the 'z' prefix and the
// version number in the protocol and interface names are removed and the
// interface version number is reset.
type PointerGesturesV1 wl.Object

// Note: Do not modify this variable.
var PointerGesturesV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_pointer_gestures_v1",
}

// Destroy renders the PointerGesturesV1 inert and prepares to recycle its ID.
func (o *PointerGesturesV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

// # Get swipe gesture
//
// Create a swipe gesture object. See the
// wl_pointer_gesture_swipe interface for details.
func (S *PointerGesturesV1) GetSwipeGesture(pointer wl.Pointer) PointerGestureSwipeV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &PointerGestureSwipeV1Interface)
	M.WriteObject(wl.Object(pointer), false)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_swipe_gesture", wl.NewId(R), wl.Object(pointer))
	}
	return PointerGestureSwipeV1(R)
}

// # Get pinch gesture
//
// Create a pinch gesture object. See the
// wl_pointer_gesture_pinch interface for details.
func (S *PointerGesturesV1) GetPinchGesture(pointer wl.Pointer) PointerGesturePinchV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &PointerGesturePinchV1Interface)
	M.WriteObject(wl.Object(pointer), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_pinch_gesture", wl.NewId(R), wl.Object(pointer))
	}
	return PointerGesturePinchV1(R)
}

// # Destroy the pointer gesture object
//
// Destroy the pointer gesture object. Swipe, pinch and hold objects
// created via this gesture object remain valid.
func (S *PointerGesturesV1) Release() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "release")
	}
	O.Destroy()
}

// # Get hold gesture
//
// Create a hold gesture object. See the
// wl_pointer_gesture_hold interface for details.
func (S *PointerGesturesV1) GetHoldGesture(pointer wl.Pointer) PointerGestureHoldV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &PointerGestureHoldV1Interface)
	M.WriteObject(wl.Object(pointer), false)
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_hold_gesture", wl.NewId(R), wl.Object(pointer))
	}
	return PointerGestureHoldV1(R)
}

// # A swipe gesture object
//
// A swipe gesture object notifies a client about a multi-finger swipe
// gesture detected on an indirect input device such as a touchpad.
// The gesture is usually initiated by multiple fingers moving in the
// same direction but once initiated the direction may change.
// The precise conditions of when such a gesture is detected are
// implementation-dependent.
//
// A gesture consists of three stages: begin, update (optional) and end.
// There cannot be multiple simultaneous hold, pinch or swipe gestures on a
// same pointer/seat, how compositors prevent these situations is
// implementation-dependent.
//
// A gesture may be cancelled by the compositor or the hardware.
// Clients should not consider performing permanent or irreversible
// actions until the end of a gesture has been received.
type PointerGestureSwipeV1 wl.Object

type PointerGestureSwipeV1Listener struct {
	// # Multi-finger swipe begin
	//
	// This event is sent when a multi-finger swipe gesture is detected
	// on the device.
	Begin func(data any, self PointerGestureSwipeV1, serial uint32, time uint32, surface wl.Surface, fingers uint32) error

	// # Multi-finger swipe motion
	//
	// This event is sent when a multi-finger swipe gesture changes the
	// position of the logical center.
	//
	// The dx and dy coordinates are relative coordinates of the logical
	// center of the gesture compared to the previous event.
	Update func(data any, self PointerGestureSwipeV1, time uint32, dx float64, dy float64) error

	// # Multi-finger swipe end
	//
	// This event is sent when a multi-finger swipe gesture ceases to
	// be valid. This may happen when one or more fingers are lifted or
	// the gesture is cancelled.
	//
	// When a gesture is cancelled, the client should undo state changes
	// caused by this gesture. What causes a gesture to be cancelled is
	// implementation-dependent.
	End func(data any, self PointerGestureSwipeV1, serial uint32, time uint32, cancelled int32) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var PointerGestureSwipeV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchPointerGestureSwipeV1Begin, dispatchPointerGestureSwipeV1Update, dispatchPointerGestureSwipeV1End},
	NumFd:    []int{0, 0, 0},
	Name:     "zwp_pointer_gesture_swipe_v1",
}

// SetListener sets the event listener for the PointerGestureSwipeV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *PointerGestureSwipeV1) SetListener(listener PointerGestureSwipeV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchPointerGestureSwipeV1Begin(O wl.Object, M wl.Message) error {
	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	time, err := M.ReadUint()
	if err != nil {
		return err
	}
	surface, err := M.ReadObject(O.GetDisplay(), false)
	if err != nil {
		return err
	}
	fingers, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(PointerGestureSwipeV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "begin", serial, time, wl.Object(surface), fingers)
		return nil
	}

	F := L.Begin
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "begin", serial, time, wl.Object(surface), fingers)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PointerGestureSwipeV1(O), serial, time, wl.Surface(surface), fingers)
	}
	return R
}

func dispatchPointerGestureSwipeV1Update(O wl.Object, M wl.Message) error {
	time, err := M.ReadUint()
	if err != nil {
		return err
	}
	dx, err := M.ReadFixed()
	if err != nil {
		return err
	}
	dy, err := M.ReadFixed()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(PointerGestureSwipeV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "update", time, dx, dy)
		return nil
	}

	F := L.Update
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "update", time, dx, dy)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PointerGestureSwipeV1(O), time, dx, dy)
	}
	return R
}

func dispatchPointerGestureSwipeV1End(O wl.Object, M wl.Message) error {
	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	time, err := M.ReadUint()
	if err != nil {
		return err
	}
	cancelled, err := M.ReadInt()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(PointerGestureSwipeV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "end", serial, time, cancelled)
		return nil
	}

	F := L.End
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "end", serial, time, cancelled)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PointerGestureSwipeV1(O), serial, time, cancelled)
	}
	return R
}

// Destroy the pointer swipe gesture object
func (S *PointerGestureSwipeV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # A pinch gesture object
//
// A pinch gesture object notifies a client about a multi-finger pinch
// gesture detected on an indirect input device such as a touchpad.
// The gesture is usually initiated by multiple fingers moving towards
// each other or away from each other, or by two or more fingers rotating
// around a logical center of gravity. The precise conditions of when
// such a gesture is detected are implementation-dependent.
//
// A gesture consists of three stages: begin, update (optional) and end.
// There cannot be multiple simultaneous hold, pinch or swipe gestures on a
// same pointer/seat, how compositors prevent these situations is
// implementation-dependent.
//
// A gesture may be cancelled by the compositor or the hardware.
// Clients should not consider performing permanent or irreversible
// actions until the end of a gesture has been received.
type PointerGesturePinchV1 wl.Object

type PointerGesturePinchV1Listener struct {
	// # Multi-finger pinch begin
	//
	// This event is sent when a multi-finger pinch gesture is detected
	// on the device.
	Begin func(data any, self PointerGesturePinchV1, serial uint32, time uint32, surface wl.Surface, fingers uint32) error

	// # Multi-finger pinch motion
	//
	// This event is sent when a multi-finger pinch gesture changes the
	// position of the logical center, the rotation or the relative scale.
	//
	// The dx and dy coordinates are relative coordinates in the
	// surface coordinate space of the logical center of the gesture.
	//
	// The scale factor is an absolute scale compared to the
	// pointer_gesture_pinch.begin event, e.g. a scale of 2 means the fingers
	// are now twice as far apart as on pointer_gesture_pinch.begin.
	//
	// The rotation is the relative angle in degrees clockwise compared to the previous
	// pointer_gesture_pinch.begin or pointer_gesture_pinch.update event.
	Update func(data any, self PointerGesturePinchV1, time uint32, dx float64, dy float64, scale float64, rotation float64) error

	// # Multi-finger pinch end
	//
	// This event is sent when a multi-finger pinch gesture ceases to
	// be valid. This may happen when one or more fingers are lifted or
	// the gesture is cancelled.
	//
	// When a gesture is cancelled, the client should undo state changes
	// caused by this gesture. What causes a gesture to be cancelled is
	// implementation-dependent.
	End func(data any, self PointerGesturePinchV1, serial uint32, time uint32, cancelled int32) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var PointerGesturePinchV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchPointerGesturePinchV1Begin, dispatchPointerGesturePinchV1Update, dispatchPointerGesturePinchV1End},
	NumFd:    []int{0, 0, 0},
	Name:     "zwp_pointer_gesture_pinch_v1",
}

// SetListener sets the event listener for the PointerGesturePinchV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *PointerGesturePinchV1) SetListener(listener PointerGesturePinchV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchPointerGesturePinchV1Begin(O wl.Object, M wl.Message) error {
	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	time, err := M.ReadUint()
	if err != nil {
		return err
	}
	surface, err := M.ReadObject(O.GetDisplay(), false)
	if err != nil {
		return err
	}
	fingers, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(PointerGesturePinchV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "begin", serial, time, wl.Object(surface), fingers)
		return nil
	}

	F := L.Begin
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "begin", serial, time, wl.Object(surface), fingers)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PointerGesturePinchV1(O), serial, time, wl.Surface(surface), fingers)
	}
	return R
}

func dispatchPointerGesturePinchV1Update(O wl.Object, M wl.Message) error {
	time, err := M.ReadUint()
	if err != nil {
		return err
	}
	dx, err := M.ReadFixed()
	if err != nil {
		return err
	}
	dy, err := M.ReadFixed()
	if err != nil {
		return err
	}
	scale, err := M.ReadFixed()
	if err != nil {
		return err
	}
	rotation, err := M.ReadFixed()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(PointerGesturePinchV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "update", time, dx, dy, scale, rotation)
		return nil
	}

	F := L.Update
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "update", time, dx, dy, scale, rotation)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PointerGesturePinchV1(O), time, dx, dy, scale, rotation)
	}
	return R
}

func dispatchPointerGesturePinchV1End(O wl.Object, M wl.Message) error {
	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	time, err := M.ReadUint()
	if err != nil {
		return err
	}
	cancelled, err := M.ReadInt()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(PointerGesturePinchV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "end", serial, time, cancelled)
		return nil
	}

	F := L.End
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "end", serial, time, cancelled)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PointerGesturePinchV1(O), serial, time, cancelled)
	}
	return R
}

// Destroy the pinch gesture object
func (S *PointerGesturePinchV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # A hold gesture object
//
// A hold gesture object notifies a client about a single- or
// multi-finger hold gesture detected on an indirect input device such as
// a touchpad. The gesture is usually initiated by one or more fingers
// being held down without significant movement. The precise conditions
// of when such a gesture is detected are implementation-dependent.
//
// In particular, this gesture may be used to cancel kinetic scrolling.
//
// A hold gesture consists of two stages: begin and end. Unlike pinch and
// swipe there is no update stage.
// There cannot be multiple simultaneous hold, pinch or swipe gestures on a
// same pointer/seat, how compositors prevent these situations is
// implementation-dependent.
//
// A gesture may be cancelled by the compositor or the hardware.
// Clients should not consider performing permanent or irreversible
// actions until the end of a gesture has been received.
type PointerGestureHoldV1 wl.Object

type PointerGestureHoldV1Listener struct {
	// # Multi-finger hold begin
	//
	// This event is sent when a hold gesture is detected on the device.
	Begin func(data any, self PointerGestureHoldV1, serial uint32, time uint32, surface wl.Surface, fingers uint32) error

	// # Multi-finger hold end
	//
	// This event is sent when a hold gesture ceases to
	// be valid. This may happen when the holding fingers are lifted or
	// the gesture is cancelled, for example if the fingers move past an
	// implementation-defined threshold, the finger count changes or the hold
	// gesture changes into a different type of gesture.
	//
	// When a gesture is cancelled, the client may need to undo state changes
	// caused by this gesture. What causes a gesture to be cancelled is
	// implementation-dependent.
	End func(data any, self PointerGestureHoldV1, serial uint32, time uint32, cancelled int32) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var PointerGestureHoldV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchPointerGestureHoldV1Begin, dispatchPointerGestureHoldV1End},
	NumFd:    []int{0, 0},
	Name:     "zwp_pointer_gesture_hold_v1",
}

// SetListener sets the event listener for the PointerGestureHoldV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *PointerGestureHoldV1) SetListener(listener PointerGestureHoldV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchPointerGestureHoldV1Begin(O wl.Object, M wl.Message) error {
	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	time, err := M.ReadUint()
	if err != nil {
		return err
	}
	surface, err := M.ReadObject(O.GetDisplay(), false)
	if err != nil {
		return err
	}
	fingers, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(PointerGestureHoldV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "begin", serial, time, wl.Object(surface), fingers)
		return nil
	}

	F := L.Begin
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "begin", serial, time, wl.Object(surface), fingers)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PointerGestureHoldV1(O), serial, time, wl.Surface(surface), fingers)
	}
	return R
}

func dispatchPointerGestureHoldV1End(O wl.Object, M wl.Message) error {
	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	time, err := M.ReadUint()
	if err != nil {
		return err
	}
	cancelled, err := M.ReadInt()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(PointerGestureHoldV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "end", serial, time, cancelled)
		return nil
	}

	F := L.End
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "end", serial, time, cancelled)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PointerGestureHoldV1(O), serial, time, cancelled)
	}
	return R
}

// Destroy the hold gesture object
func (S *PointerGestureHoldV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
