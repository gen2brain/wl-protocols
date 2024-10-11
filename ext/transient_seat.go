// Copyright © 2020 - 2023 Andri Yngvason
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

package ext

import "codeberg.org/tesselslate/wl"

// # Transient seat manager
//
// The transient seat manager creates short-lived seats.
type TransientSeatManagerV1 wl.Object

// Note: Do not modify this variable.
var TransientSeatManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "ext_transient_seat_manager_v1",
}

// # Create a transient seat
//
// Create a new seat that is removed when the client side transient seat
// object is destroyed.
//
// The actual seat may be removed sooner, in which case the transient seat
// object shall become inert.
func (S *TransientSeatManagerV1) Create() TransientSeatV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &TransientSeatV1Interface)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create", wl.NewId(R))
	}
	return TransientSeatV1(R)
}

// # Destroy the manager
//
// Destroy the manager.
//
// All objects created by the manager will remain valid until they are
// destroyed themselves.
func (S *TransientSeatManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Transient seat handle
//
// When the transient seat handle is destroyed, the seat itself will also be
// destroyed.
type TransientSeatV1 wl.Object

type TransientSeatV1Listener struct {
	// # Transient seat is ready
	//
	// This event advertises the global name for the wl_seat to be used with
	// wl_registry_bind.
	//
	// It is sent exactly once, immediately after the transient seat is created
	// and the new "wl_seat" global is advertised, if and only if the creation
	// of the transient seat was allowed.
	Ready func(data any, self TransientSeatV1, globalName uint32) error

	// # Transient seat creation denied
	//
	// The event informs the client that the compositor denied its request to
	// create a transient seat.
	//
	// It is sent exactly once, immediately after the transient seat object is
	// created, if and only if the creation of the transient seat was denied.
	//
	// After receiving this event, the client should destroy the object.
	Denied func(data any, self TransientSeatV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var TransientSeatV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTransientSeatV1Ready, dispatchTransientSeatV1Denied},
	NumFd:    []int{0, 0},
	Name:     "ext_transient_seat_v1",
}

// SetListener sets the event listener for the TransientSeatV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TransientSeatV1) SetListener(listener TransientSeatV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchTransientSeatV1Ready(O wl.Object, M wl.Message) error {
	globalName, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(TransientSeatV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "ready", globalName)
		return nil
	}

	F := L.Ready
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "ready", globalName)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), TransientSeatV1(O), globalName)
	}
	return R
}

func dispatchTransientSeatV1Denied(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(TransientSeatV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "denied")
		return nil
	}

	F := L.Denied
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "denied")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), TransientSeatV1(O))
	}
	return R
}

// # Destroy transient seat
//
// When the transient seat object is destroyed by the client, the
// associated seat created by the compositor is also destroyed.
func (S *TransientSeatV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
