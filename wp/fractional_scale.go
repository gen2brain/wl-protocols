// Copyright © 2022 Kenny Levinsen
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

package wp

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Fractional surface scale information
//
// A global interface for requesting surfaces to use fractional scales.
type FractionalScaleManagerV1 wl.Object

// Note: Do not modify this variable.
var FractionalScaleManagerV1Interface = wl.Interface{
	ErrorStr: errorStrFractionalScaleManagerV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_fractional_scale_manager_v1",
}

func errorStrFractionalScaleManagerV1(code uint32) string {
	return FractionalScaleManagerV1Error(code).String()
}

type FractionalScaleManagerV1Error int32

const (
	FractionalScaleManagerV1ErrorFractionalScaleExists FractionalScaleManagerV1Error = 0 // The surface already has a fractional_scale object associated
)

const strFractionalScaleManagerV1Error = "fractional_scale_exists"

var idxFractionalScaleManagerV1Error = [...]uint8{0, 23}

func (v FractionalScaleManagerV1Error) String() string {
	if v < 0 || v >= FractionalScaleManagerV1Error(len(idxFractionalScaleManagerV1Error)-1) {
		return fmt.Sprintf("FractionalScaleManagerV1Error(%d)", v)
	}
	return strFractionalScaleManagerV1Error[idxFractionalScaleManagerV1Error[v]:idxFractionalScaleManagerV1Error[v+1]]
}

// # Unbind the fractional surface scale interface
//
// Informs the server that the client will not be using this protocol
// object anymore. This does not affect any other objects,
// wp_fractional_scale_v1 objects included.
func (S *FractionalScaleManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Extend surface interface for scale information
//
// Create an add-on object for the the wl_surface to let the compositor
// request fractional scales. If the given wl_surface already has a
// wp_fractional_scale_v1 object associated, the fractional_scale_exists
// protocol error is raised.
func (S *FractionalScaleManagerV1) GetFractionalScale(surface wl.Surface) FractionalScaleV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &FractionalScaleV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_fractional_scale", wl.NewId(R), wl.Object(surface))
	}
	return FractionalScaleV1(R)
}

// # Fractional scale interface to a wl_surface
//
// An additional interface to a wl_surface object which allows the compositor
// to inform the client of the preferred scale.
type FractionalScaleV1 wl.Object

type FractionalScaleV1Listener struct {
	// # Notify of new preferred scale
	//
	// Notification of a new preferred scale for this surface that the
	// compositor suggests that the client should use.
	//
	// The sent scale is the numerator of a fraction with a denominator of 120.
	PreferredScale func(data any, self FractionalScaleV1, scale uint32) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var FractionalScaleV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchFractionalScaleV1PreferredScale},
	NumFd:    []int{0},
	Name:     "wp_fractional_scale_v1",
}

// SetListener sets the event listener for the FractionalScaleV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *FractionalScaleV1) SetListener(listener FractionalScaleV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchFractionalScaleV1PreferredScale(O wl.Object, M wl.Message) error {
	scale, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(FractionalScaleV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "preferred_scale", scale)
		return nil
	}

	F := L.PreferredScale
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "preferred_scale", scale)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), FractionalScaleV1(O), scale)
	}
	return R
}

// # Remove surface scale information for surface
//
// Destroy the fractional scale object. When this object is destroyed,
// preferred_scale events will no longer be sent.
func (S *FractionalScaleV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
