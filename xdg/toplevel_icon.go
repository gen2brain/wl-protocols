// Copyright © 2023-2024 Matthias Klumpp
// Copyright ©      2024 David Edmundson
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

package xdg

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Interface to manage toplevel icons
//
// This interface allows clients to create toplevel window icons and set
// them on toplevel windows to be displayed to the user.
type ToplevelIconManagerV1 wl.Object

type ToplevelIconManagerV1Listener struct {
	// # Describes a supported & preferred icon size
	//
	// This event indicates an icon size the compositor prefers to be
	// available if the client has scalable icons and can render to any size.
	//
	// When the 'xdg_toplevel_icon_manager_v1' object is created, the
	// compositor may send one or more 'icon_size' events to describe the list
	// of preferred icon sizes. If the compositor has no size preference, it
	// may not send any 'icon_size' event, and it is up to the client to
	// decide a suitable icon size.
	//
	// A sequence of 'icon_size' events must be finished with a 'done' event.
	// If the compositor has no size preferences, it must still send the
	// 'done' event, without any preceding 'icon_size' events.
	IconSize func(data any, self ToplevelIconManagerV1, size int32) error

	// # All information has been sent
	//
	// This event is sent after all 'icon_size' events have been sent.
	Done func(data any, self ToplevelIconManagerV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ToplevelIconManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchToplevelIconManagerV1IconSize, dispatchToplevelIconManagerV1Done},
	NumFd:    []int{0, 0},
	Name:     "xdg_toplevel_icon_manager_v1",
}

// SetListener sets the event listener for the ToplevelIconManagerV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ToplevelIconManagerV1) SetListener(listener ToplevelIconManagerV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchToplevelIconManagerV1IconSize(O wl.Object, M wl.Message) error {
	size, err := M.ReadInt()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ToplevelIconManagerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "icon_size", size)
		return nil
	}

	F := L.IconSize
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "icon_size", size)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ToplevelIconManagerV1(O), size)
	}
	return R
}

func dispatchToplevelIconManagerV1Done(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(ToplevelIconManagerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "done")
		return nil
	}

	F := L.Done
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "done")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ToplevelIconManagerV1(O))
	}
	return R
}

// # Destroy the toplevel icon manager
//
// Destroy the toplevel icon manager.
// This does not destroy objects created with the manager.
func (S *ToplevelIconManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create a new icon instance
//
// Creates a new icon object. This icon can then be attached to a
// xdg_toplevel via the 'set_icon' request.
func (S *ToplevelIconManagerV1) CreateIcon() ToplevelIconV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ToplevelIconV1Interface)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_icon", wl.NewId(R))
	}
	return ToplevelIconV1(R)
}

// # Set an icon on a toplevel window
//
// This request assigns the icon 'icon' to 'toplevel', or clears the
// toplevel icon if 'icon' was null.
// This state is double-buffered and is applied on the next
// wl_surface.commit of the toplevel.
//
// After making this call, the xdg_toplevel_icon_v1 provided as 'icon'
// can be destroyed by the client without 'toplevel' losing its icon.
// The xdg_toplevel_icon_v1 is immutable from this point, and any
// future attempts to change it must raise the
// 'xdg_toplevel_icon_v1.immutable' protocol error.
//
// The compositor must set the toplevel icon from either the pixel data
// the icon provides, or by loading a stock icon using the icon name.
// See the description of 'xdg_toplevel_icon_v1' for details.
//
// If 'icon' is set to null, the icon of the respective toplevel is reset
// to its default icon (usually the icon of the application, derived from
// its desktop-entry file, or a placeholder icon).
// If this request is passed an icon with no pixel buffers or icon name
// assigned, the icon must be reset just like if 'icon' was null.
func (S *ToplevelIconManagerV1) SetIcon(toplevel Toplevel, icon ToplevelIconV1) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(toplevel), false)
	M.WriteObject(wl.Object(icon), true)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_icon", wl.Object(toplevel), wl.Object(icon))
	}
}

// # A toplevel window icon
//
// This interface defines a toplevel icon.
// An icon can have a name, and multiple buffers.
// In order to be applied, the icon must have either a name, or at least
// one buffer assigned. Applying an empty icon (with no buffer or name) to
// a toplevel should reset its icon to the default icon.
//
// It is up to compositor policy whether to prefer using a buffer or loading
// an icon via its name. See 'set_name' and 'add_buffer' for details.
type ToplevelIconV1 wl.Object

// Note: Do not modify this variable.
var ToplevelIconV1Interface = wl.Interface{
	ErrorStr: errorStrToplevelIconV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "xdg_toplevel_icon_v1",
}

func errorStrToplevelIconV1(code uint32) string {
	return ToplevelIconV1Error(code).String()
}

type ToplevelIconV1Error int32

const (
	ToplevelIconV1ErrorInvalidBuffer ToplevelIconV1Error = 1 // The provided buffer does not satisfy requirements
	ToplevelIconV1ErrorImmutable     ToplevelIconV1Error = 2 // The icon has already been assigned to a toplevel and must not be changed
	ToplevelIconV1ErrorNoBuffer      ToplevelIconV1Error = 3 // The provided buffer has been destroyed before the toplevel icon
)

const strToplevelIconV1Error = "invalid_bufferimmutableno_buffer"

var mapToplevelIconV1Error = map[ToplevelIconV1Error]string{1: strToplevelIconV1Error[0:14], 2: strToplevelIconV1Error[14:23], 3: strToplevelIconV1Error[23:32]}

func (v ToplevelIconV1Error) String() string {
	if str, ok := mapToplevelIconV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("ToplevelIconV1Error(%d)", v)
}

// # Destroy the icon object
//
// Destroys the 'xdg_toplevel_icon_v1' object.
// The icon must still remain set on every toplevel it was assigned to,
// until the toplevel icon is reset explicitly.
func (S *ToplevelIconV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set an icon name
//
// This request assigns an icon name to this icon.
// Any previously set name is overridden.
//
// The compositor must resolve 'icon_name' according to the lookup rules
// described in the XDG icon theme specification[1] using the
// environment's current icon theme.
//
// If the compositor does not support icon names or cannot resolve
// 'icon_name' according to the XDG icon theme specification it must
// fall back to using pixel buffer data instead.
//
// If this request is made after the icon has been assigned to a toplevel
// via 'set_icon', an 'immutable' error must be raised.
//
// [1]: https://specifications.freedesktop.org/icon-theme-spec/icon-theme-spec-latest.html
func (S *ToplevelIconV1) SetName(iconName string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(iconName, false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_name", iconName)
	}
}

// # Add icon data from a pixel buffer
//
// This request adds pixel data supplied as wl_buffer to the icon.
//
// The client should add pixel data for all icon sizes and scales that
// it can provide, or which are explicitly requested by the compositor
// via 'icon_size' events on xdg_toplevel_icon_manager_v1.
//
// The wl_buffer supplying pixel data as 'buffer' must be backed by wl_shm
// and must be a square (width and height being equal).
// If any of these buffer requirements are not fulfilled, a 'invalid_buffer'
// error must be raised.
//
// If this icon instance already has a buffer of the same size and scale
// from a previous 'add_buffer' request, data from the last request
// overrides the preexisting pixel data.
//
// The wl_buffer must be kept alive for as long as the xdg_toplevel_icon
// it is associated with is not destroyed, otherwise a 'no_buffer' error
// is raised. The buffer contents must not be modified after it was
// assigned to the icon. As a result, the region of the wl_shm_pool's
// backing storage used for the wl_buffer must not be modified after this
// request is sent. The wl_buffer.release event is unused.
//
// If this request is made after the icon has been assigned to a toplevel
// via 'set_icon', an 'immutable' error must be raised.
func (S *ToplevelIconV1) AddBuffer(buffer wl.Buffer, scale int32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(buffer), false)
	M.WriteInt(scale)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "add_buffer", wl.Object(buffer), scale)
	}
}
