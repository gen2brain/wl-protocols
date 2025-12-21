// Copyright © 2024 Xaver Hugl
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

// # Surface alpha modifier manager
//
// This interface allows a client to set a factor for the alpha values on a
// surface, which can be used to offload such operations to the compositor,
// which can in turn for example offload them to KMS.
//
// Warning! The protocol described in this file is currently in the testing
// phase. Backward compatible changes may be added together with the
// corresponding interface version bump. Backward incompatible changes can
// only be done by creating a new major version of the extension.
type AlphaModifierV1 wl.Object

// Note: Do not modify this variable.
var AlphaModifierV1Interface = wl.Interface{
	ErrorStr: errorStrAlphaModifierV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_alpha_modifier_v1",
}

func errorStrAlphaModifierV1(code uint32) string {
	return AlphaModifierV1Error(code).String()
}

type AlphaModifierV1Error int32

const (
	AlphaModifierV1ErrorAlreadyConstructed AlphaModifierV1Error = 0 // wl_surface already has a alpha modifier object
)

const strAlphaModifierV1Error = "already_constructed"

var idxAlphaModifierV1Error = [...]uint8{0, 19}

func (v AlphaModifierV1Error) String() string {
	if v < 0 || v >= AlphaModifierV1Error(len(idxAlphaModifierV1Error)-1) {
		return fmt.Sprintf("AlphaModifierV1Error(%d)", v)
	}
	return strAlphaModifierV1Error[idxAlphaModifierV1Error[v]:idxAlphaModifierV1Error[v+1]]
}

// # Destroy the alpha modifier manager object
//
// Destroy the alpha modifier manager. This doesn't destroy objects
// created with the manager.
func (S *AlphaModifierV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create a new alpha modifier surface object
//
// Create a new alpha modifier surface object associated with the
// given wl_surface. If there is already such an object associated with
// the wl_surface, the already_constructed error will be raised.
func (S *AlphaModifierV1) GetSurface(surface wl.Surface) AlphaModifierSurfaceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &AlphaModifierSurfaceV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_surface", wl.NewId(R), wl.Object(surface))
	}
	return AlphaModifierSurfaceV1(R)
}

// # Alpha modifier object for a surface
//
// This interface allows the client to set a factor for the alpha values on
// a surface, which can be used to offload such operations to the compositor.
// The default factor is UINT32_MAX.
//
// This object has to be destroyed before the associated wl_surface. Once the
// wl_surface is destroyed, all request on this object will raise the
// no_surface error.
type AlphaModifierSurfaceV1 wl.Object

// Note: Do not modify this variable.
var AlphaModifierSurfaceV1Interface = wl.Interface{
	ErrorStr: errorStrAlphaModifierSurfaceV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_alpha_modifier_surface_v1",
}

func errorStrAlphaModifierSurfaceV1(code uint32) string {
	return AlphaModifierSurfaceV1Error(code).String()
}

type AlphaModifierSurfaceV1Error int32

const (
	AlphaModifierSurfaceV1ErrorNoSurface AlphaModifierSurfaceV1Error = 0 // wl_surface was destroyed
)

const strAlphaModifierSurfaceV1Error = "no_surface"

var idxAlphaModifierSurfaceV1Error = [...]uint8{0, 10}

func (v AlphaModifierSurfaceV1Error) String() string {
	if v < 0 || v >= AlphaModifierSurfaceV1Error(len(idxAlphaModifierSurfaceV1Error)-1) {
		return fmt.Sprintf("AlphaModifierSurfaceV1Error(%d)", v)
	}
	return strAlphaModifierSurfaceV1Error[idxAlphaModifierSurfaceV1Error[v]:idxAlphaModifierSurfaceV1Error[v+1]]
}

// # Destroy the alpha modifier object
//
// This destroys the object, and is equivalent to set_multiplier with
// a value of UINT32_MAX, with the same double-buffered semantics as
// set_multiplier.
func (S *AlphaModifierSurfaceV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Specify the alpha multiplier
//
// Sets the alpha multiplier for the surface. The alpha multiplier is
// double-buffered state, see wl_surface.commit for details.
//
// This factor is applied in the compositor's blending space, as an
// additional step after the processing of per-pixel alpha values for the
// wl_surface. The exact meaning of the factor is thus undefined, unless
// the blending space is specified in a different extension.
//
// This multiplier is applied even if the buffer attached to the
// wl_surface doesn't have an alpha channel; in that case an alpha value
// of one is used instead.
//
// Zero means completely transparent, UINT32_MAX means completely opaque.
func (S *AlphaModifierSurfaceV1) SetMultiplier(factor uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(factor)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_multiplier", factor)
	}
}
