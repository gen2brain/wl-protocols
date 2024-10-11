// Copyright © 2022 Andri Yngvason
// Copyright © 2024 Simon Ser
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

// # Opaque image capture source object
//
// The image capture source object is an opaque descriptor for a capturable
// resource.  This resource may be any sort of entity from which an image
// may be derived.
//
// Note, because ext_image_capture_source_v1 objects are created from multiple
// independent factory interfaces, the ext_image_capture_source_v1 interface is
// frozen at version 1.
type ImageCaptureSourceV1 wl.Object

// Note: Do not modify this variable.
var ImageCaptureSourceV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "ext_image_capture_source_v1",
}

// # Delete this object
//
// Destroys the image capture source. This request may be sent at any time
// by the client.
func (S *ImageCaptureSourceV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Image capture source manager for outputs
//
// A manager for creating image capture source objects for wl_output objects.
type OutputImageCaptureSourceManagerV1 wl.Object

// Note: Do not modify this variable.
var OutputImageCaptureSourceManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "ext_output_image_capture_source_manager_v1",
}

// # Create source object for output
//
// Creates a source object for an output. Images captured from this source
// will show the same content as the output. Some elements may be omitted,
// such as cursors and overlays that have been marked as transparent to
// capturing.
func (S *OutputImageCaptureSourceManagerV1) CreateSource(output wl.Output) ImageCaptureSourceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageCaptureSourceV1Interface)
	M.WriteObject(wl.Object(output), false)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_source", wl.NewId(R), wl.Object(output))
	}
	return ImageCaptureSourceV1(R)
}

// # Delete this object
//
// Destroys the manager. This request may be sent at any time by the client
// and objects created by the manager will remain valid after its
// destruction.
func (S *OutputImageCaptureSourceManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Image capture source manager for foreign toplevels
//
// A manager for creating image capture source objects for
// ext_foreign_toplevel_handle_v1 objects.
type ForeignToplevelImageCaptureSourceManagerV1 wl.Object

// Note: Do not modify this variable.
var ForeignToplevelImageCaptureSourceManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "ext_foreign_toplevel_image_capture_source_manager_v1",
}

// # Create source object for foreign toplevel
//
// Creates a source object for a foreign toplevel handle. Images captured
// from this source will show the same content as the toplevel.
func (S *ForeignToplevelImageCaptureSourceManagerV1) CreateSource(toplevelHandle ForeignToplevelHandleV1) ImageCaptureSourceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageCaptureSourceV1Interface)
	M.WriteObject(wl.Object(toplevelHandle), false)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_source", wl.NewId(R), wl.Object(toplevelHandle))
	}
	return ImageCaptureSourceV1(R)
}

// # Delete this object
//
// Destroys the manager. This request may be sent at any time by the client
// and objects created by the manager will remain valid after its
// destruction.
func (S *ForeignToplevelImageCaptureSourceManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
