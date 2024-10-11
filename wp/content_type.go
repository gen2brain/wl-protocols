// Copyright © 2021 Emmanuel Gil Peyrot
// Copyright © 2022 Xaver Hugl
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

// # Surface content type manager
//
// This interface allows a client to describe the kind of content a surface
// will display, to allow the compositor to optimize its behavior for it.
//
// Warning! The protocol described in this file is currently in the testing
// phase. Backward compatible changes may be added together with the
// corresponding interface version bump. Backward incompatible changes can
// only be done by creating a new major version of the extension.
type ContentTypeManagerV1 wl.Object

// Note: Do not modify this variable.
var ContentTypeManagerV1Interface = wl.Interface{
	ErrorStr: errorStrContentTypeManagerV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_content_type_manager_v1",
}

func errorStrContentTypeManagerV1(code uint32) string {
	return ContentTypeManagerV1Error(code).String()
}

type ContentTypeManagerV1Error int32

const (
	ContentTypeManagerV1ErrorAlreadyConstructed ContentTypeManagerV1Error = 0 // wl_surface already has a content type object
)

const strContentTypeManagerV1Error = "already_constructed"

var idxContentTypeManagerV1Error = [...]uint8{0, 19}

func (v ContentTypeManagerV1Error) String() string {
	if v < 0 || v >= ContentTypeManagerV1Error(len(idxContentTypeManagerV1Error)-1) {
		return fmt.Sprintf("ContentTypeManagerV1Error(%d)", v)
	}
	return strContentTypeManagerV1Error[idxContentTypeManagerV1Error[v]:idxContentTypeManagerV1Error[v+1]]
}

// # Destroy the content type manager object
//
// Destroy the content type manager. This doesn't destroy objects created
// with the manager.
func (S *ContentTypeManagerV1) Destroy() {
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
// Create a new content type object associated with the given surface.
//
// Creating a wp_content_type_v1 from a wl_surface which already has one
// attached is a client error: already_constructed.
func (S *ContentTypeManagerV1) GetSurfaceContentType(surface wl.Surface) ContentTypeV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ContentTypeV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_surface_content_type", wl.NewId(R), wl.Object(surface))
	}
	return ContentTypeV1(R)
}

// # Content type object for a surface
//
// The content type object allows the compositor to optimize for the kind
// of content shown on the surface. A compositor may for example use it to
// set relevant drm properties like "content type".
//
// The client may request to switch to another content type at any time.
// When the associated surface gets destroyed, this object becomes inert and
// the client should destroy it.
type ContentTypeV1 wl.Object

// Note: Do not modify this variable.
var ContentTypeV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_content_type_v1",
}

// # Possible content types
//
// These values describe the available content types for a surface.
type ContentTypeV1Type int32

const (
	// # No content type applies
	//
	// The content type none means that either the application has no data
	// about the content type, or that the content doesn't fit into one of
	// the other categories.
	ContentTypeV1TypeNone ContentTypeV1Type = 0
	// # Photo content type
	//
	// The content type photo describes content derived from digital still
	// pictures and may be presented with minimal processing.
	ContentTypeV1TypePhoto ContentTypeV1Type = 1
	// # Video content type
	//
	// The content type video describes a video or animation and may be
	// presented with more accurate timing to avoid stutter. Where scaling
	// is needed, scaling methods more appropriate for video may be used.
	ContentTypeV1TypeVideo ContentTypeV1Type = 2
	// # Game content type
	//
	// The content type game describes a running game. Its content may be
	// presented with reduced latency.
	ContentTypeV1TypeGame ContentTypeV1Type = 3
)

const strContentTypeV1Type = "nonephotovideogame"

var idxContentTypeV1Type = [...]uint8{0, 4, 9, 14, 18}

func (v ContentTypeV1Type) String() string {
	if v < 0 || v >= ContentTypeV1Type(len(idxContentTypeV1Type)-1) {
		return fmt.Sprintf("ContentTypeV1Type(%d)", v)
	}
	return strContentTypeV1Type[idxContentTypeV1Type[v]:idxContentTypeV1Type[v+1]]
}

// # Destroy the content type object
//
// Switch back to not specifying the content type of this surface. This is
// equivalent to setting the content type to none, including double
// buffering semantics. See set_content_type for details.
func (S *ContentTypeV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Specify the content type
//
// Set the surface content type. This informs the compositor that the
// client believes it is displaying buffers matching this content type.
//
// This is purely a hint for the compositor, which can be used to adjust
// its behavior or hardware settings to fit the presented content best.
//
// The content type is double-buffered state, see wl_surface.commit for
// details.
func (S *ContentTypeV1) SetContentType(contentType ContentTypeV1Type) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(uint32(contentType))
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_content_type", uint32(contentType))
	}
}
