// Copyright © 2021 Xaver Hugl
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
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL
// THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
// FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER
// DEALINGS IN THE SOFTWARE.

package wp

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Protocol for tearing control
//
// For some use cases like games or drawing tablets it can make sense to
// reduce latency by accepting tearing with the use of asynchronous page
// flips. This global is a factory interface, allowing clients to inform
// which type of presentation the content of their surfaces is suitable for.
//
// Graphics APIs like EGL or Vulkan, that manage the buffer queue and commits
// of a wl_surface themselves, are likely to be using this extension
// internally. If a client is using such an API for a wl_surface, it should
// not directly use this extension on that surface, to avoid raising a
// tearing_control_exists protocol error.
//
// Warning! The protocol described in this file is currently in the testing
// phase. Backward compatible changes may be added together with the
// corresponding interface version bump. Backward incompatible changes can
// only be done by creating a new major version of the extension.
type TearingControlManagerV1 wl.Object

// Note: Do not modify this variable.
var TearingControlManagerV1Interface = wl.Interface{
	ErrorStr: errorStrTearingControlManagerV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_tearing_control_manager_v1",
}

func errorStrTearingControlManagerV1(code uint32) string {
	return TearingControlManagerV1Error(code).String()
}

type TearingControlManagerV1Error int32

const (
	TearingControlManagerV1ErrorTearingControlExists TearingControlManagerV1Error = 0 // The surface already has a tearing object associated
)

const strTearingControlManagerV1Error = "tearing_control_exists"

var idxTearingControlManagerV1Error = [...]uint8{0, 22}

func (v TearingControlManagerV1Error) String() string {
	if v < 0 || v >= TearingControlManagerV1Error(len(idxTearingControlManagerV1Error)-1) {
		return fmt.Sprintf("TearingControlManagerV1Error(%d)", v)
	}
	return strTearingControlManagerV1Error[idxTearingControlManagerV1Error[v]:idxTearingControlManagerV1Error[v+1]]
}

// # Destroy tearing control factory object
//
// Destroy this tearing control factory object. Other objects, including
// wp_tearing_control_v1 objects created by this factory, are not affected
// by this request.
func (S *TearingControlManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Extend surface interface for tearing control
//
// Instantiate an interface extension for the given wl_surface to request
// asynchronous page flips for presentation.
//
// If the given wl_surface already has a wp_tearing_control_v1 object
// associated, the tearing_control_exists protocol error is raised.
func (S *TearingControlManagerV1) GetTearingControl(surface wl.Surface) TearingControlV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &TearingControlV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_tearing_control", wl.NewId(R), wl.Object(surface))
	}
	return TearingControlV1(R)
}

// # Per-surface tearing control interface
//
// An additional interface to a wl_surface object, which allows the client
// to hint to the compositor if the content on the surface is suitable for
// presentation with tearing.
// The default presentation hint is vsync. See presentation_hint for more
// details.
//
// If the associated wl_surface is destroyed, this object becomes inert and
// should be destroyed.
type TearingControlV1 wl.Object

// Note: Do not modify this variable.
var TearingControlV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_tearing_control_v1",
}

// # Presentation hint values
//
// This enum provides information for if submitted frames from the client
// may be presented with tearing.
type TearingControlV1PresentationHint int32

const (
	// # Tearing-free presentation
	//
	// The content of this surface is meant to be synchronized to the
	// vertical blanking period. This should not result in visible tearing
	// and may result in a delay before a surface commit is presented.
	TearingControlV1PresentationHintVsync TearingControlV1PresentationHint = 0
	// # Asynchronous presentation
	//
	// The content of this surface is meant to be presented with minimal
	// latency and tearing is acceptable.
	TearingControlV1PresentationHintAsync TearingControlV1PresentationHint = 1
)

const strTearingControlV1PresentationHint = "vsyncasync"

var idxTearingControlV1PresentationHint = [...]uint8{0, 5, 10}

func (v TearingControlV1PresentationHint) String() string {
	if v < 0 || v >= TearingControlV1PresentationHint(len(idxTearingControlV1PresentationHint)-1) {
		return fmt.Sprintf("TearingControlV1PresentationHint(%d)", v)
	}
	return strTearingControlV1PresentationHint[idxTearingControlV1PresentationHint[v]:idxTearingControlV1PresentationHint[v+1]]
}

// # Set presentation hint
//
// Set the presentation hint for the associated wl_surface. This state is
// double-buffered, see wl_surface.commit.
//
// The compositor is free to dynamically respect or ignore this hint based
// on various conditions like hardware capabilities, surface state and
// user preferences.
func (S *TearingControlV1) SetPresentationHint(hint TearingControlV1PresentationHint) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(uint32(hint))
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_presentation_hint", uint32(hint))
	}
}

// # Destroy tearing control object
//
// Destroy this surface tearing object and revert the presentation hint to
// vsync. The change will be applied on the next wl_surface.commit.
func (S *TearingControlV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
