// Copyright © 2013-2016 Collabora, Ltd.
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

// # Surface cropping and scaling
//
// The global interface exposing surface cropping and scaling
// capabilities is used to instantiate an interface extension for a
// wl_surface object. This extended interface will then allow
// cropping and scaling the surface contents, effectively
// disconnecting the direct relationship between the buffer and the
// surface size.
type Viewporter wl.Object

// Note: Do not modify this variable.
var ViewporterInterface = wl.Interface{
	ErrorStr: errorStrViewporter,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_viewporter",
}

func errorStrViewporter(code uint32) string {
	return ViewporterError(code).String()
}

type ViewporterError int32

const (
	ViewporterErrorViewportExists ViewporterError = 0 // The surface already has a viewport object associated
)

const strViewporterError = "viewport_exists"

var idxViewporterError = [...]uint8{0, 15}

func (v ViewporterError) String() string {
	if v < 0 || v >= ViewporterError(len(idxViewporterError)-1) {
		return fmt.Sprintf("ViewporterError(%d)", v)
	}
	return strViewporterError[idxViewporterError[v]:idxViewporterError[v+1]]
}

// # Unbind from the cropping and scaling interface
//
// Informs the server that the client will not be using this
// protocol object anymore. This does not affect any other objects,
// wp_viewport objects included.
func (S *Viewporter) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Extend surface interface for crop and scale
//
// Instantiate an interface extension for the given wl_surface to
// crop and scale its content. If the given wl_surface already has
// a wp_viewport object associated, the viewport_exists
// protocol error is raised.
func (S *Viewporter) GetViewport(surface wl.Surface) Viewport {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ViewportInterface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_viewport", wl.NewId(R), wl.Object(surface))
	}
	return Viewport(R)
}

// # Crop and scale interface to a wl_surface
//
// An additional interface to a wl_surface object, which allows the
// client to specify the cropping and scaling of the surface
// contents.
//
// This interface works with two concepts: the source rectangle (src_x,
// src_y, src_width, src_height), and the destination size (dst_width,
// dst_height). The contents of the source rectangle are scaled to the
// destination size, and content outside the source rectangle is ignored.
// This state is double-buffered, see wl_surface.commit.
//
// The two parts of crop and scale state are independent: the source
// rectangle, and the destination size. Initially both are unset, that
// is, no scaling is applied. The whole of the current wl_buffer is
// used as the source, and the surface size is as defined in
// wl_surface.attach.
//
// If the destination size is set, it causes the surface size to become
// dst_width, dst_height. The source (rectangle) is scaled to exactly
// this size. This overrides whatever the attached wl_buffer size is,
// unless the wl_buffer is NULL. If the wl_buffer is NULL, the surface
// has no content and therefore no size. Otherwise, the size is always
// at least 1x1 in surface local coordinates.
//
// If the source rectangle is set, it defines what area of the wl_buffer is
// taken as the source. If the source rectangle is set and the destination
// size is not set, then src_width and src_height must be integers, and the
// surface size becomes the source rectangle size. This results in cropping
// without scaling. If src_width or src_height are not integers and
// destination size is not set, the bad_size protocol error is raised when
// the surface state is applied.
//
// The coordinate transformations from buffer pixel coordinates up to
// the surface-local coordinates happen in the following order:
//  1. buffer_transform (wl_surface.set_buffer_transform)
//  2. buffer_scale (wl_surface.set_buffer_scale)
//  3. crop and scale (wp_viewport.set*)
//
// This means, that the source rectangle coordinates of crop and scale
// are given in the coordinates after the buffer transform and scale,
// i.e. in the coordinates that would be the surface-local coordinates
// if the crop and scale was not applied.
//
// If src_x or src_y are negative, the bad_value protocol error is raised.
// Otherwise, if the source rectangle is partially or completely outside of
// the non-NULL wl_buffer, then the out_of_buffer protocol error is raised
// when the surface state is applied. A NULL wl_buffer does not raise the
// out_of_buffer error.
//
// If the wl_surface associated with the wp_viewport is destroyed,
// all wp_viewport requests except 'destroy' raise the protocol error
// no_surface.
//
// If the wp_viewport object is destroyed, the crop and scale
// state is removed from the wl_surface. The change will be applied
// on the next wl_surface.commit.
type Viewport wl.Object

// Note: Do not modify this variable.
var ViewportInterface = wl.Interface{
	ErrorStr: errorStrViewport,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_viewport",
}

func errorStrViewport(code uint32) string {
	return ViewportError(code).String()
}

type ViewportError int32

const (
	ViewportErrorBadValue    ViewportError = 0 // Negative or zero values in width or height
	ViewportErrorBadSize     ViewportError = 1 // Destination size is not integer
	ViewportErrorOutOfBuffer ViewportError = 2 // Source rectangle extends outside of the content area
	ViewportErrorNoSurface   ViewportError = 3 // The wl_surface was destroyed
)

const strViewportError = "bad_valuebad_sizeout_of_bufferno_surface"

var idxViewportError = [...]uint8{0, 9, 17, 30, 40}

func (v ViewportError) String() string {
	if v < 0 || v >= ViewportError(len(idxViewportError)-1) {
		return fmt.Sprintf("ViewportError(%d)", v)
	}
	return strViewportError[idxViewportError[v]:idxViewportError[v+1]]
}

// # Remove scaling and cropping from the surface
//
// The associated wl_surface's crop and scale state is removed.
// The change is applied on the next wl_surface.commit.
func (S *Viewport) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set the source rectangle for cropping
//
// Set the source rectangle of the associated wl_surface. See
// wp_viewport for the description, and relation to the wl_buffer
// size.
//
// If all of x, y, width and height are -1.0, the source rectangle is
// unset instead. Any other set of values where width or height are zero
// or negative, or x or y are negative, raise the bad_value protocol
// error.
//
// The crop and scale state is double-buffered, see wl_surface.commit.
func (S *Viewport) SetSource(x float64, y float64, width float64, height float64) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteFixed(x)
	M.WriteFixed(y)
	M.WriteFixed(width)
	M.WriteFixed(height)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_source", x, y, width, height)
	}
}

// # Set the surface size for scaling
//
// Set the destination size of the associated wl_surface. See
// wp_viewport for the description, and relation to the wl_buffer
// size.
//
// If width is -1 and height is -1, the destination size is unset
// instead. Any other pair of values for width and height that
// contains zero or negative values raises the bad_value protocol
// error.
//
// The crop and scale state is double-buffered, see wl_surface.commit.
func (S *Viewport) SetDestination(width int32, height int32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteInt(width)
	M.WriteInt(height)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_destination", width, height)
	}
}
