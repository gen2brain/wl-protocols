// Copyright © 2014      Jonas Ådahl
// Copyright © 2015      Red Hat Inc.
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

// # Get relative pointer objects
//
// A global interface used for getting the relative pointer object for a
// given pointer.
type RelativePointerManagerV1 wl.Object

// Note: Do not modify this variable.
var RelativePointerManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_relative_pointer_manager_v1",
}

// # Destroy the relative pointer manager object
//
// Used by the client to notify the server that it will no longer use this
// relative pointer manager object.
func (S *RelativePointerManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Get a relative pointer object
//
// Create a relative pointer interface given a wl_pointer object. See the
// wp_relative_pointer interface for more details.
func (S *RelativePointerManagerV1) GetRelativePointer(pointer wl.Pointer) RelativePointerV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &RelativePointerV1Interface)
	M.WriteObject(wl.Object(pointer), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_relative_pointer", wl.NewId(R), wl.Object(pointer))
	}
	return RelativePointerV1(R)
}

// # Relative pointer object
//
// A wp_relative_pointer object is an extension to the wl_pointer interface
// used for emitting relative pointer events. It shares the same focus as
// wl_pointer objects of the same seat and will only emit events when it has
// focus.
type RelativePointerV1 wl.Object

type RelativePointerV1Listener struct {
	// # Relative pointer motion
	//
	// Relative x/y pointer motion from the pointer of the seat associated with
	// this object.
	//
	// A relative motion is in the same dimension as regular wl_pointer motion
	// events, except they do not represent an absolute position. For example,
	// moving a pointer from (x, y) to (x', y') would have the equivalent
	// relative motion (x' - x, y' - y). If a pointer motion caused the
	// absolute pointer position to be clipped by for example the edge of the
	// monitor, the relative motion is unaffected by the clipping and will
	// represent the unclipped motion.
	//
	// This event also contains non-accelerated motion deltas. The
	// non-accelerated delta is, when applicable, the regular pointer motion
	// delta as it was before having applied motion acceleration and other
	// transformations such as normalization.
	//
	// Note that the non-accelerated delta does not represent 'raw' events as
	// they were read from some device. Pointer motion acceleration is device-
	// and configuration-specific and non-accelerated deltas and accelerated
	// deltas may have the same value on some devices.
	//
	// Relative motions are not coupled to wl_pointer.motion events, and can be
	// sent in combination with such events, but also independently. There may
	// also be scenarios where wl_pointer.motion is sent, but there is no
	// relative motion. The order of an absolute and relative motion event
	// originating from the same physical motion is not guaranteed.
	//
	// If the client needs button events or focus state, it can receive them
	// from a wl_pointer object of the same seat that the wp_relative_pointer
	// object is associated with.
	RelativeMotion func(data any, self RelativePointerV1, utimeHi uint32, utimeLo uint32, dx float64, dy float64, dxUnaccel float64, dyUnaccel float64) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var RelativePointerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchRelativePointerV1RelativeMotion},
	NumFd:    []int{0},
	Name:     "zwp_relative_pointer_v1",
}

// SetListener sets the event listener for the RelativePointerV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *RelativePointerV1) SetListener(listener RelativePointerV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchRelativePointerV1RelativeMotion(O wl.Object, M wl.Message) error {
	utimeHi, err := M.ReadUint()
	if err != nil {
		return err
	}
	utimeLo, err := M.ReadUint()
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
	dxUnaccel, err := M.ReadFixed()
	if err != nil {
		return err
	}
	dyUnaccel, err := M.ReadFixed()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(RelativePointerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "relative_motion", utimeHi, utimeLo, dx, dy, dxUnaccel, dyUnaccel)
		return nil
	}

	F := L.RelativeMotion
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "relative_motion", utimeHi, utimeLo, dx, dy, dxUnaccel, dyUnaccel)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), RelativePointerV1(O), utimeHi, utimeLo, dx, dy, dxUnaccel, dyUnaccel)
	}
	return R
}

// Release the relative pointer object
func (S *RelativePointerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
