// Copyright © 2016 Yong Bakos
// Copyright © 2015 Jason Ekstrand
// Copyright © 2015 Jonas Ådahl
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

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Displays a single surface per output
//
// Displays a single surface per output.
//
// This interface provides a mechanism for a single client to display
// simple full-screen surfaces.  While there technically may be multiple
// clients bound to this interface, only one of those clients should be
// shown at a time.
//
// To present a surface, the client uses either the present_surface or
// present_surface_for_mode requests.  Presenting a surface takes effect
// on the next wl_surface.commit.  See the individual requests for
// details about scaling and mode switches.
//
// The client can have at most one surface per output at any time.
// Requesting a surface to be presented on an output that already has a
// surface replaces the previously presented surface.  Presenting a null
// surface removes its content and effectively disables the output.
// Exactly what happens when an output is "disabled" is
// compositor-specific.  The same surface may be presented on multiple
// outputs simultaneously.
//
// Once a surface is presented on an output, it stays on that output
// until either the client removes it or the compositor destroys the
// output.  This way, the client can update the output's contents by
// simply attaching a new buffer.
//
// Warning! The protocol described in this file is experimental and
// backward incompatible changes may be made. Backward compatible changes
// may be added together with the corresponding interface version bump.
// Backward incompatible changes are done by bumping the version number in
// the protocol and interface names and resetting the interface version.
// Once the protocol is to be declared stable, the 'z' prefix and the
// version number in the protocol and interface names are removed and the
// interface version number is reset.
type FullscreenShellV1 wl.Object

type FullscreenShellV1Listener struct {
	// # Advertises a capability of the compositor
	//
	// Advertises a single capability of the compositor.
	//
	// When the wl_fullscreen_shell interface is bound, this event is emitted
	// once for each capability advertised.  Valid capabilities are given by
	// the wl_fullscreen_shell.capability enum.  If clients want to take
	// advantage of any of these capabilities, they should use a
	// wl_display.sync request immediately after binding to ensure that they
	// receive all the capability events.
	Capability func(data any, self FullscreenShellV1, capability FullscreenShellV1Capability) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var FullscreenShellV1Interface = wl.Interface{
	ErrorStr: errorStrFullscreenShellV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchFullscreenShellV1Capability},
	NumFd:    []int{0},
	Name:     "zwp_fullscreen_shell_v1",
}

// Destroy renders the FullscreenShellV1 inert and prepares to recycle its ID.
func (o *FullscreenShellV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

func errorStrFullscreenShellV1(code uint32) string {
	return FullscreenShellV1Error(code).String()
}

// SetListener sets the event listener for the FullscreenShellV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *FullscreenShellV1) SetListener(listener FullscreenShellV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

// # Capabilities advertised by the compositor
//
// Various capabilities that can be advertised by the compositor.  They
// are advertised one-at-a-time when the wl_fullscreen_shell interface is
// bound.  See the wl_fullscreen_shell.capability event for more details.
//
// ARBITRARY_MODES:
// This is a hint to the client that indicates that the compositor is
// capable of setting practically any mode on its outputs.  If this
// capability is provided, wl_fullscreen_shell.present_surface_for_mode
// will almost never fail and clients should feel free to set whatever
// mode they like.  If the compositor does not advertise this, it may
// still support some modes that are not advertised through wl_global.mode
// but it is less likely.
//
// CURSOR_PLANE:
// This is a hint to the client that indicates that the compositor can
// handle a cursor surface from the client without actually compositing.
// This may be because of a hardware cursor plane or some other mechanism.
// If the compositor does not advertise this capability then setting
// wl_pointer.cursor may degrade performance or be ignored entirely.  If
// CURSOR_PLANE is not advertised, it is recommended that the client draw
// its own cursor and set wl_pointer.cursor(NULL).
type FullscreenShellV1Capability int32

const (
	FullscreenShellV1CapabilityArbitraryModes FullscreenShellV1Capability = 1 // Compositor is capable of almost any output mode
	FullscreenShellV1CapabilityCursorPlane    FullscreenShellV1Capability = 2 // Compositor has a separate cursor plane
)

const strFullscreenShellV1Capability = "arbitrary_modescursor_plane"

var mapFullscreenShellV1Capability = map[FullscreenShellV1Capability]string{1: strFullscreenShellV1Capability[0:15], 2: strFullscreenShellV1Capability[15:27]}

func (v FullscreenShellV1Capability) String() string {
	if str, ok := mapFullscreenShellV1Capability[v]; ok {
		return str
	}
	return fmt.Sprintf("FullscreenShellV1Capability(%d)", v)
}

// # Different method to set the surface fullscreen
//
// Hints to indicate to the compositor how to deal with a conflict
// between the dimensions of the surface and the dimensions of the
// output. The compositor is free to ignore this parameter.
type FullscreenShellV1PresentMethod int32

const (
	FullscreenShellV1PresentMethodDefault  FullscreenShellV1PresentMethod = 0 // No preference, apply default policy
	FullscreenShellV1PresentMethodCenter   FullscreenShellV1PresentMethod = 1 // Center the surface on the output
	FullscreenShellV1PresentMethodZoom     FullscreenShellV1PresentMethod = 2 // Scale the surface, preserving aspect ratio, to the largest size that will fit on the output
	FullscreenShellV1PresentMethodZoomCrop FullscreenShellV1PresentMethod = 3 // Scale the surface, preserving aspect ratio, to fully fill the output cropping if needed
	FullscreenShellV1PresentMethodStretch  FullscreenShellV1PresentMethod = 4 // Scale the surface to the size of the output ignoring aspect ratio
)

const strFullscreenShellV1PresentMethod = "defaultcenterzoomzoom_cropstretch"

var idxFullscreenShellV1PresentMethod = [...]uint8{0, 7, 13, 17, 26, 33}

func (v FullscreenShellV1PresentMethod) String() string {
	if v < 0 || v >= FullscreenShellV1PresentMethod(len(idxFullscreenShellV1PresentMethod)-1) {
		return fmt.Sprintf("FullscreenShellV1PresentMethod(%d)", v)
	}
	return strFullscreenShellV1PresentMethod[idxFullscreenShellV1PresentMethod[v]:idxFullscreenShellV1PresentMethod[v+1]]
}

// # wl_fullscreen_shell error values
//
// These errors can be emitted in response to wl_fullscreen_shell requests.
type FullscreenShellV1Error int32

const (
	FullscreenShellV1ErrorInvalidMethod FullscreenShellV1Error = 0 // present_method is not known
	FullscreenShellV1ErrorRole          FullscreenShellV1Error = 1 // Given wl_surface has another role
)

const strFullscreenShellV1Error = "invalid_methodrole"

var idxFullscreenShellV1Error = [...]uint8{0, 14, 18}

func (v FullscreenShellV1Error) String() string {
	if v < 0 || v >= FullscreenShellV1Error(len(idxFullscreenShellV1Error)-1) {
		return fmt.Sprintf("FullscreenShellV1Error(%d)", v)
	}
	return strFullscreenShellV1Error[idxFullscreenShellV1Error[v]:idxFullscreenShellV1Error[v+1]]
}

func dispatchFullscreenShellV1Capability(O wl.Object, M wl.Message) error {
	capability, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(FullscreenShellV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "capability", uint32(capability))
		return nil
	}

	F := L.Capability
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "capability", uint32(capability))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), FullscreenShellV1(O), FullscreenShellV1Capability(capability))
	}
	return R
}

// # Release the wl_fullscreen_shell interface
//
// Release the binding from the wl_fullscreen_shell interface.
//
// This destroys the server-side object and frees this binding.  If
// the client binds to wl_fullscreen_shell multiple times, it may wish
// to free some of those bindings.
func (S *FullscreenShellV1) Release() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "release")
	}
	O.Destroy()
}

// # Present surface for display
//
// Present a surface on the given output.
//
// If the output is null, the compositor will present the surface on
// whatever display (or displays) it thinks best.  In particular, this
// may replace any or all surfaces currently presented so it should
// not be used in combination with placing surfaces on specific
// outputs.
//
// The method parameter is a hint to the compositor for how the surface
// is to be presented.  In particular, it tells the compositor how to
// handle a size mismatch between the presented surface and the
// output.  The compositor is free to ignore this parameter.
//
// The "zoom", "zoom_crop", and "stretch" methods imply a scaling
// operation on the surface.  This will override any kind of output
// scaling, so the buffer_scale property of the surface is effectively
// ignored.
//
// This request gives the surface the role of a fullscreen shell surface.
// If the surface already has another role, it raises a role protocol
// error.
func (S *FullscreenShellV1) PresentSurface(surface wl.Surface, method FullscreenShellV1PresentMethod, output wl.Output) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(surface), true)
	M.WriteUint(uint32(method))
	M.WriteObject(wl.Object(output), true)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "present_surface", wl.Object(surface), uint32(method), wl.Object(output))
	}
}

// # Present surface for display at a particular mode
//
// Presents a surface on the given output for a particular mode.
//
// If the current size of the output differs from that of the surface,
// the compositor will attempt to change the size of the output to
// match the surface.  The result of the mode-switch operation will be
// returned via the provided wl_fullscreen_shell_mode_feedback object.
//
// If the current output mode matches the one requested or if the
// compositor successfully switches the mode to match the surface,
// then the mode_successful event will be sent and the output will
// contain the contents of the given surface.  If the compositor
// cannot match the output size to the surface size, the mode_failed
// will be sent and the output will contain the contents of the
// previously presented surface (if any).  If another surface is
// presented on the given output before either of these has a chance
// to happen, the present_cancelled event will be sent.
//
// Due to race conditions and other issues unknown to the client, no
// mode-switch operation is guaranteed to succeed.  However, if the
// mode is one advertised by wl_output.mode or if the compositor
// advertises the ARBITRARY_MODES capability, then the client should
// expect that the mode-switch operation will usually succeed.
//
// If the size of the presented surface changes, the resulting output
// is undefined.  The compositor may attempt to change the output mode
// to compensate.  However, there is no guarantee that a suitable mode
// will be found and the client has no way to be notified of success
// or failure.
//
// The framerate parameter specifies the desired framerate for the
// output in mHz.  The compositor is free to ignore this parameter.  A
// value of 0 indicates that the client has no preference.
//
// If the value of wl_output.scale differs from wl_surface.buffer_scale,
// then the compositor may choose a mode that matches either the buffer
// size or the surface size.  In either case, the surface will fill the
// output.
//
// This request gives the surface the role of a fullscreen shell surface.
// If the surface already has another role, it raises a role protocol
// error.
func (S *FullscreenShellV1) PresentSurfaceForMode(surface wl.Surface, output wl.Output, framerate int32) FullscreenShellModeFeedbackV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(surface), false)
	M.WriteObject(wl.Object(output), false)
	M.WriteInt(framerate)
	R := M.WriteNewIdStatic(*O, &FullscreenShellModeFeedbackV1Interface)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "present_surface_for_mode", wl.Object(surface), wl.Object(output), framerate, wl.NewId(R))
	}
	return FullscreenShellModeFeedbackV1(R)
}

type FullscreenShellModeFeedbackV1 wl.Object

type FullscreenShellModeFeedbackV1Listener struct {
	// # Mode switch succeeded
	//
	// This event indicates that the attempted mode switch operation was
	// successful.  A surface of the size requested in the mode switch
	// will fill the output without scaling.
	//
	// Upon receiving this event, the client should destroy the
	// wl_fullscreen_shell_mode_feedback object.
	ModeSuccessful func(data any, self FullscreenShellModeFeedbackV1) error

	// # Mode switch failed
	//
	// This event indicates that the attempted mode switch operation
	// failed.  This may be because the requested output mode is not
	// possible or it may mean that the compositor does not want to allow it.
	//
	// Upon receiving this event, the client should destroy the
	// wl_fullscreen_shell_mode_feedback object.
	ModeFailed func(data any, self FullscreenShellModeFeedbackV1) error

	// # Mode switch cancelled
	//
	// This event indicates that the attempted mode switch operation was
	// cancelled.  Most likely this is because the client requested a
	// second mode switch before the first one completed.
	//
	// Upon receiving this event, the client should destroy the
	// wl_fullscreen_shell_mode_feedback object.
	PresentCancelled func(data any, self FullscreenShellModeFeedbackV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var FullscreenShellModeFeedbackV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchFullscreenShellModeFeedbackV1ModeSuccessful, dispatchFullscreenShellModeFeedbackV1ModeFailed, dispatchFullscreenShellModeFeedbackV1PresentCancelled},
	NumFd:    []int{0, 0, 0},
	Name:     "zwp_fullscreen_shell_mode_feedback_v1",
}

// Destroy renders the FullscreenShellModeFeedbackV1 inert and prepares to recycle its ID.
func (o *FullscreenShellModeFeedbackV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

// SetListener sets the event listener for the FullscreenShellModeFeedbackV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *FullscreenShellModeFeedbackV1) SetListener(listener FullscreenShellModeFeedbackV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchFullscreenShellModeFeedbackV1ModeSuccessful(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(FullscreenShellModeFeedbackV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "mode_successful")
		return nil
	}

	F := L.ModeSuccessful
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "mode_successful")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), FullscreenShellModeFeedbackV1(O))
	}
	O.Destroy()

	return R
}

func dispatchFullscreenShellModeFeedbackV1ModeFailed(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(FullscreenShellModeFeedbackV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "mode_failed")
		return nil
	}

	F := L.ModeFailed
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "mode_failed")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), FullscreenShellModeFeedbackV1(O))
	}
	O.Destroy()

	return R
}

func dispatchFullscreenShellModeFeedbackV1PresentCancelled(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(FullscreenShellModeFeedbackV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "present_cancelled")
		return nil
	}

	F := L.PresentCancelled
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "present_cancelled")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), FullscreenShellModeFeedbackV1(O))
	}
	O.Destroy()

	return R
}
