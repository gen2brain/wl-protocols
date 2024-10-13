// Copyright © 2017 Red Hat Inc.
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

import "codeberg.org/tesselslate/wl"

// # Manage xdg_output objects
//
// A global factory interface for xdg_output objects.
type OutputManagerV1 wl.Object

// Note: Do not modify this variable.
var OutputManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zxdg_output_manager_v1",
}

// # Destroy the xdg_output_manager object
//
// Using this request a client can tell the server that it is not
// going to use the xdg_output_manager object anymore.
//
// Any objects already created through this instance are not affected.
func (S *OutputManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create an xdg output from a wl_output
//
// This creates a new xdg_output object for the given wl_output.
func (S *OutputManagerV1) GetXdgOutput(output wl.Output) OutputV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &OutputV1Interface)
	M.WriteObject(wl.Object(output), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_xdg_output", wl.NewId(R), wl.Object(output))
	}
	return OutputV1(R)
}

// # Compositor logical output region
//
// An xdg_output describes part of the compositor geometry.
//
// This typically corresponds to a monitor that displays part of the
// compositor space.
//
// For objects version 3 onwards, after all xdg_output properties have been
// sent (when the object is created and when properties are updated), a
// wl_output.done event is sent. This allows changes to the output
// properties to be seen as atomic, even if they happen via multiple events.
type OutputV1 wl.Object

type OutputV1Listener struct {
	// # Position of the output within the global compositor space
	//
	// The position event describes the location of the wl_output within
	// the global compositor space.
	//
	// The logical_position event is sent after creating an xdg_output
	// (see xdg_output_manager.get_xdg_output) and whenever the location
	// of the output changes within the global compositor space.
	LogicalPosition func(data any, self OutputV1, x int32, y int32) error

	// # Size of the output in the global compositor space
	//
	// The logical_size event describes the size of the output in the
	// global compositor space.
	//
	// Most regular Wayland clients should not pay attention to the
	// logical size and would rather rely on xdg_shell interfaces.
	//
	// Some clients such as Xwayland, however, need this to configure
	// their surfaces in the global compositor space as the compositor
	// may apply a different scale from what is advertised by the output
	// scaling property (to achieve fractional scaling, for example).
	//
	// For example, for a wl_output mode 3840×2160 and a scale factor 2:
	//
	//   - A compositor not scaling the monitor viewport in its compositing space
	//     will advertise a logical size of 3840×2160,
	//
	//   - A compositor scaling the monitor viewport with scale factor 2 will
	//     advertise a logical size of 1920×1080,
	//
	//   - A compositor scaling the monitor viewport using a fractional scale of
	//     1.5 will advertise a logical size of 2560×1440.
	//
	// For example, for a wl_output mode 1920×1080 and a 90 degree rotation,
	// the compositor will advertise a logical size of 1080x1920.
	//
	// The logical_size event is sent after creating an xdg_output
	// (see xdg_output_manager.get_xdg_output) and whenever the logical
	// size of the output changes, either as a result of a change in the
	// applied scale or because of a change in the corresponding output
	// mode(see wl_output.mode) or transform (see wl_output.transform).
	LogicalSize func(data any, self OutputV1, width int32, height int32) error

	// # All information about the output have been sent
	//
	// This event is sent after all other properties of an xdg_output
	// have been sent.
	//
	// This allows changes to the xdg_output properties to be seen as
	// atomic, even if they happen via multiple events.
	//
	// For objects version 3 onwards, this event is deprecated. Compositors
	// are not required to send it anymore and must send wl_output.done
	// instead.
	//
	// Deprecated: This item was deprecated in version 3.
	Done func(data any, self OutputV1) error

	// # Name of this output
	//
	// Many compositors will assign names to their outputs, show them to the
	// user, allow them to be configured by name, etc. The client may wish to
	// know this name as well to offer the user similar behaviors.
	//
	// The naming convention is compositor defined, but limited to
	// alphanumeric characters and dashes (-). Each name is unique among all
	// wl_output globals, but if a wl_output global is destroyed the same name
	// may be reused later. The names will also remain consistent across
	// sessions with the same hardware and software configuration.
	//
	// Examples of names include 'HDMI-A-1', 'WL-1', 'X11-1', etc. However, do
	// not assume that the name is a reflection of an underlying DRM
	// connector, X11 connection, etc.
	//
	// The name event is sent after creating an xdg_output (see
	// xdg_output_manager.get_xdg_output). This event is only sent once per
	// xdg_output, and the name does not change over the lifetime of the
	// wl_output global.
	//
	//	This event is deprecated, instead clients should use wl_output.name.
	//	Compositors must still support this event.
	Name func(data any, self OutputV1, name string) error

	// # Human-readable description of this output
	//
	// Many compositors can produce human-readable descriptions of their
	// outputs.  The client may wish to know this description as well, to
	// communicate the user for various purposes.
	//
	// The description is a UTF-8 string with no convention defined for its
	// contents. Examples might include 'Foocorp 11" Display' or 'Virtual X11
	// output via :1'.
	//
	// The description event is sent after creating an xdg_output (see
	// xdg_output_manager.get_xdg_output) and whenever the description
	// changes. The description is optional, and may not be sent at all.
	//
	// For objects of version 2 and lower, this event is only sent once per
	// xdg_output, and the description does not change over the lifetime of
	// the wl_output global.
	//
	// This event is deprecated, instead clients should use
	// wl_output.description. Compositors must still support this event.
	Description func(data any, self OutputV1, description string) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var OutputV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchOutputV1LogicalPosition, dispatchOutputV1LogicalSize, dispatchOutputV1Done, dispatchOutputV1Name, dispatchOutputV1Description},
	NumFd:    []int{0, 0, 0, 0, 0},
	Name:     "zxdg_output_v1",
}

// SetListener sets the event listener for the OutputV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *OutputV1) SetListener(listener OutputV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchOutputV1LogicalPosition(O wl.Object, M wl.Message) error {
	x, err := M.ReadInt()
	if err != nil {
		return err
	}
	y, err := M.ReadInt()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(OutputV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "logical_position", x, y)
		return nil
	}

	F := L.LogicalPosition
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "logical_position", x, y)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), OutputV1(O), x, y)
	}
	return R
}

func dispatchOutputV1LogicalSize(O wl.Object, M wl.Message) error {
	width, err := M.ReadInt()
	if err != nil {
		return err
	}
	height, err := M.ReadInt()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(OutputV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "logical_size", width, height)
		return nil
	}

	F := L.LogicalSize
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "logical_size", width, height)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), OutputV1(O), width, height)
	}
	return R
}

func dispatchOutputV1Done(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(OutputV1Listener)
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
		R = F(O.GetData(), OutputV1(O))
	}
	return R
}

func dispatchOutputV1Name(O wl.Object, M wl.Message) error {
	name, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(OutputV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "name", name)
		return nil
	}

	F := L.Name
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "name", name)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), OutputV1(O), name)
	}
	return R
}

func dispatchOutputV1Description(O wl.Object, M wl.Message) error {
	description, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(OutputV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "description", description)
		return nil
	}

	F := L.Description
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "description", description)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), OutputV1(O), description)
	}
	return R
}

// # Destroy the xdg_output object
//
// Using this request a client can tell the server that it is not
// going to use the xdg_output object anymore.
func (S *OutputV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
