// Copyright (C) 2015 Martin Gräßlin
// Copyright (C) 2015 Marco Martin
// Copyright (C) 2020 Vlad Zahorodnii
// Copyright (C) 2024 Xaver Hugl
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

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Background effect factory
//
// This protocol provides a way to improve visuals of translucent surfaces
// by applying effects like blur to the background behind them.
//
// The capabilities are send when the global is bound, and every time they
// change. Note that when the capability goes away, the corresponding effect
// is no longer applied by the compositor, even if it was set before.
//
// Warning! The protocol described in this file is currently in the testing
// phase. Backward compatible changes may be added together with the
// corresponding interface version bump. Backward incompatible changes can
// only be done by creating a new major version of the extension.
type BackgroundEffectManagerV1 wl.Object

type BackgroundEffectManagerV1Listener struct {
	// Capabilities of the compositor
	Capabilities func(data any, self BackgroundEffectManagerV1, flags BackgroundEffectManagerV1Capability) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var BackgroundEffectManagerV1Interface = wl.Interface{
	ErrorStr: errorStrBackgroundEffectManagerV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchBackgroundEffectManagerV1Capabilities},
	NumFd:    []int{0},
	Name:     "ext_background_effect_manager_v1",
}

func errorStrBackgroundEffectManagerV1(code uint32) string {
	return BackgroundEffectManagerV1Error(code).String()
}

// SetListener sets the event listener for the BackgroundEffectManagerV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *BackgroundEffectManagerV1) SetListener(listener BackgroundEffectManagerV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

type BackgroundEffectManagerV1Error int32

const (
	BackgroundEffectManagerV1ErrorBackgroundEffectExists BackgroundEffectManagerV1Error = 0 // The surface already has a background effect object
)

const strBackgroundEffectManagerV1Error = "background_effect_exists"

var idxBackgroundEffectManagerV1Error = [...]uint8{0, 24}

func (v BackgroundEffectManagerV1Error) String() string {
	if v < 0 || v >= BackgroundEffectManagerV1Error(len(idxBackgroundEffectManagerV1Error)-1) {
		return fmt.Sprintf("BackgroundEffectManagerV1Error(%d)", v)
	}
	return strBackgroundEffectManagerV1Error[idxBackgroundEffectManagerV1Error[v]:idxBackgroundEffectManagerV1Error[v+1]]
}

type BackgroundEffectManagerV1Capability uint32

const (
	BackgroundEffectManagerV1CapabilityBlur BackgroundEffectManagerV1Capability = 1 // The compositor supports applying blur
)

func (v BackgroundEffectManagerV1Capability) String() string {
	return fmt.Sprintf("BackgroundEffectManagerV1Capability(%x)", uint32(v))
}

func dispatchBackgroundEffectManagerV1Capabilities(O wl.Object, M wl.Message) error {
	flags, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(BackgroundEffectManagerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "capabilities", uint32(flags))
		return nil
	}

	F := L.Capabilities
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "capabilities", uint32(flags))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), BackgroundEffectManagerV1(O), BackgroundEffectManagerV1Capability(flags))
	}
	return R
}

// # Destroy the background effect manager
//
// Informs the server that the client will no longer be using this
// protocol object. Existing objects created by this object are not
// affected.
func (S *BackgroundEffectManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Get a background effects object
//
// Instantiate an interface extension for the given wl_surface to add
// effects like blur for the background behind it.
//
// If the given wl_surface already has a ext_background_effect_surface_v1
// object associated, the background_effect_exists protocol error will be
// raised.
func (S *BackgroundEffectManagerV1) GetBackgroundEffect(surface wl.Surface) BackgroundEffectSurfaceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &BackgroundEffectSurfaceV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_background_effect", wl.NewId(R), wl.Object(surface))
	}
	return BackgroundEffectSurfaceV1(R)
}

// # Background effects for a surface
//
// The background effect object provides a way to specify a region behind
// a surface that should have background effects like blur applied.
//
// If the wl_surface associated with the ext_background_effect_surface_v1
// object has been destroyed, this object becomes inert.
type BackgroundEffectSurfaceV1 wl.Object

// Note: Do not modify this variable.
var BackgroundEffectSurfaceV1Interface = wl.Interface{
	ErrorStr: errorStrBackgroundEffectSurfaceV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "ext_background_effect_surface_v1",
}

func errorStrBackgroundEffectSurfaceV1(code uint32) string {
	return BackgroundEffectSurfaceV1Error(code).String()
}

type BackgroundEffectSurfaceV1Error int32

const (
	BackgroundEffectSurfaceV1ErrorSurfaceDestroyed BackgroundEffectSurfaceV1Error = 0 // The associated surface has been destroyed
)

const strBackgroundEffectSurfaceV1Error = "surface_destroyed"

var idxBackgroundEffectSurfaceV1Error = [...]uint8{0, 17}

func (v BackgroundEffectSurfaceV1Error) String() string {
	if v < 0 || v >= BackgroundEffectSurfaceV1Error(len(idxBackgroundEffectSurfaceV1Error)-1) {
		return fmt.Sprintf("BackgroundEffectSurfaceV1Error(%d)", v)
	}
	return strBackgroundEffectSurfaceV1Error[idxBackgroundEffectSurfaceV1Error[v]:idxBackgroundEffectSurfaceV1Error[v+1]]
}

// # Release the blur object
//
// Informs the server that the client will no longer be using this protocol
// object. The effect regions will be removed on the next commit.
func (S *BackgroundEffectSurfaceV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set blur region
//
// This request sets the region of the surface that will have its
// background blurred.
//
// The blur region is specified in the surface-local coordinates, and
// clipped by the compositor to the surface size.
//
// The initial value for the blur region is empty. Setting the pending
// blur region has copy semantics, and the wl_region object can be
// destroyed immediately. A NULL wl_region removes the effect.
//
// The blur region is double-buffered state, and will be applied on
// the next wl_surface.commit.
//
// The blur algorithm is subject to compositor policies.
//
// If the associated surface has been destroyed, the surface_destroyed
// error will be raised.
func (S *BackgroundEffectSurfaceV1) SetBlurRegion(region wl.Region) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(region), true)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_blur_region", wl.Object(region))
	}
}
