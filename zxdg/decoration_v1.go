// Copyright © 2018 Simon Ser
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

package zxdg

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
	"codeberg.org/tesselslate/wl-protocols/xdg"
)

// # Window decoration manager
//
// This interface allows a compositor to announce support for server-side
// decorations.
//
// A window decoration is a set of window controls as deemed appropriate by
// the party managing them, such as user interface components used to move,
// resize and change a window's state.
//
// A client can use this protocol to request being decorated by a supporting
// compositor.
//
// If compositor and client do not negotiate the use of a server-side
// decoration using this protocol, clients continue to self-decorate as they
// see fit.
//
// Warning! The protocol described in this file is experimental and
// backward incompatible changes may be made. Backward compatible changes
// may be added together with the corresponding interface version bump.
// Backward incompatible changes are done by bumping the version number in
// the protocol and interface names and resetting the interface version.
// Once the protocol is to be declared stable, the 'z' prefix and the
// version number in the protocol and interface names are removed and the
// interface version number is reset.
type DecorationManagerV1 wl.Object

// Note: Do not modify this variable.
var DecorationManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zxdg_decoration_manager_v1",
}

// # Destroy the decoration manager object
//
// Destroy the decoration manager. This doesn't destroy objects created
// with the manager.
func (S *DecorationManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create a new toplevel decoration object
//
// Create a new decoration object associated with the given toplevel.
//
// For objects of version 1, creating an xdg_toplevel_decoration from an
// xdg_toplevel which has a buffer attached or committed is a client
// error, and any attempts by a client to attach or manipulate a buffer
// prior to the first xdg_toplevel_decoration.configure event must also be
// treated as errors.
//
// For objects of version 2 or newer, creating an xdg_toplevel_decoration
// from an xdg_toplevel which has a buffer attached or committed is
// allowed. The initial decoration mode of the surface if a buffer is
// already attached depends on whether a xdg_toplevel_decoration object
// has been associated with the surface or not prior to this request.
//
// If an xdg_toplevel_decoration was associated with the surface, then
// destroyed without a surface commit, the previous decoration mode is
// retained.
//
// If no xdg_toplevel_decoration was associated with the surface prior to
// this request, or if a surface commit has been performed after a previous
// xdg_toplevel_decoration object associated with the surface was
// destroyed, the decoration mode is assumed to be client-side.
func (S *DecorationManagerV1) GetToplevelDecoration(toplevel xdg.Toplevel) ToplevelDecorationV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ToplevelDecorationV1Interface)
	M.WriteObject(wl.Object(toplevel), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_toplevel_decoration", wl.NewId(R), wl.Object(toplevel))
	}
	return ToplevelDecorationV1(R)
}

// # Decoration object for a toplevel surface
//
// The decoration object allows the compositor to toggle server-side window
// decorations for a toplevel surface. The client can request to switch to
// another mode.
//
// The xdg_toplevel_decoration object must be destroyed before its
// xdg_toplevel.
type ToplevelDecorationV1 wl.Object

type ToplevelDecorationV1Listener struct {
	// # Notify a decoration mode change
	//
	// The configure event configures the effective decoration mode. The
	// configured state should not be applied immediately. Clients must send an
	// ack_configure in response to this event. See xdg_surface.configure and
	// xdg_surface.ack_configure for details.
	//
	// A configure event can be sent at any time. The specified mode must be
	// obeyed by the client.
	Configure func(data any, self ToplevelDecorationV1, mode ToplevelDecorationV1Mode) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ToplevelDecorationV1Interface = wl.Interface{
	ErrorStr: errorStrToplevelDecorationV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchToplevelDecorationV1Configure},
	NumFd:    []int{0},
	Name:     "zxdg_toplevel_decoration_v1",
}

func errorStrToplevelDecorationV1(code uint32) string {
	return ToplevelDecorationV1Error(code).String()
}

// SetListener sets the event listener for the ToplevelDecorationV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ToplevelDecorationV1) SetListener(listener ToplevelDecorationV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

type ToplevelDecorationV1Error int32

const (
	ToplevelDecorationV1ErrorUnconfiguredBuffer ToplevelDecorationV1Error = 0 // xdg_toplevel has a buffer attached before configure
	ToplevelDecorationV1ErrorAlreadyConstructed ToplevelDecorationV1Error = 1 // xdg_toplevel already has a decoration object
	ToplevelDecorationV1ErrorOrphaned           ToplevelDecorationV1Error = 2 // xdg_toplevel destroyed before the decoration object
	ToplevelDecorationV1ErrorInvalidMode        ToplevelDecorationV1Error = 3 // Invalid mode
)

const strToplevelDecorationV1Error = "unconfigured_bufferalready_constructedorphanedinvalid_mode"

var idxToplevelDecorationV1Error = [...]uint8{0, 19, 38, 46, 58}

func (v ToplevelDecorationV1Error) String() string {
	if v < 0 || v >= ToplevelDecorationV1Error(len(idxToplevelDecorationV1Error)-1) {
		return fmt.Sprintf("ToplevelDecorationV1Error(%d)", v)
	}
	return strToplevelDecorationV1Error[idxToplevelDecorationV1Error[v]:idxToplevelDecorationV1Error[v+1]]
}

// # Window decoration modes
//
// These values describe window decoration modes.
type ToplevelDecorationV1Mode int32

const (
	ToplevelDecorationV1ModeClientSide ToplevelDecorationV1Mode = 1 // No server-side window decoration
	ToplevelDecorationV1ModeServerSide ToplevelDecorationV1Mode = 2 // Server-side window decoration
)

const strToplevelDecorationV1Mode = "client_sideserver_side"

var mapToplevelDecorationV1Mode = map[ToplevelDecorationV1Mode]string{1: strToplevelDecorationV1Mode[0:11], 2: strToplevelDecorationV1Mode[11:22]}

func (v ToplevelDecorationV1Mode) String() string {
	if str, ok := mapToplevelDecorationV1Mode[v]; ok {
		return str
	}
	return fmt.Sprintf("ToplevelDecorationV1Mode(%d)", v)
}

func dispatchToplevelDecorationV1Configure(O wl.Object, M wl.Message) error {
	mode, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ToplevelDecorationV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "configure", uint32(mode))
		return nil
	}

	F := L.Configure
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "configure", uint32(mode))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ToplevelDecorationV1(O), ToplevelDecorationV1Mode(mode))
	}
	return R
}

// # Destroy the decoration object
//
// Switch back to a mode without any server-side decorations at the next
// commit, unless a new xdg_toplevel_decoration is created for the surface
// first.
func (S *ToplevelDecorationV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set the decoration mode
//
// Set the toplevel surface decoration mode. This informs the compositor
// that the client prefers the provided decoration mode.
//
// After requesting a decoration mode, the compositor will respond by
// emitting an xdg_surface.configure event. The client should then update
// its content, drawing it without decorations if the received mode is
// server-side decorations. The client must also acknowledge the configure
// when committing the new content (see xdg_surface.ack_configure).
//
// The compositor can decide not to use the client's mode and enforce a
// different mode instead.
//
// Clients whose decoration mode depend on the xdg_toplevel state may send
// a set_mode request in response to an xdg_surface.configure event and wait
// for the next xdg_surface.configure event to prevent unwanted state.
// Such clients are responsible for preventing configure loops and must
// make sure not to send multiple successive set_mode requests with the
// same decoration mode.
//
// If an invalid mode is supplied by the client, the invalid_mode protocol
// error is raised by the compositor.
func (S *ToplevelDecorationV1) SetMode(mode ToplevelDecorationV1Mode) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(uint32(mode))
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_mode", uint32(mode))
	}
}

// # Unset the decoration mode
//
// Unset the toplevel surface decoration mode. This informs the compositor
// that the client doesn't prefer a particular decoration mode.
//
// This request has the same semantics as set_mode.
func (S *ToplevelDecorationV1) UnsetMode() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "unset_mode")
	}
}
