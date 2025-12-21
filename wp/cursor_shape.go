// Copyright 2018 The Chromium Authors
// Copyright 2023 Simon Ser
//
// Permission is hereby granted, free of charge, to any person obtaining a
// copy of this software and associated documentation files (the "Software"),
// to deal in the Software without restriction, including without limitation
// the rights to use, copy, modify, merge, publish, distribute, sublicense,
// and/or sell copies of the Software, and to permit persons to whom the
// Software is furnished to do so, subject to the following conditions:
// The above copyright notice and this permission notice (including the next
// paragraph) shall be included in all copies or substantial portions of the
// Software.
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
	"codeberg.org/tesselslate/wl-protocols/zwp"
)

// # Cursor shape manager
//
// This global offers an alternative, optional way to set cursor images. This
// new way uses enumerated cursors instead of a wl_surface like
// wl_pointer.set_cursor does.
//
// Warning! The protocol described in this file is currently in the testing
// phase. Backward compatible changes may be added together with the
// corresponding interface version bump. Backward incompatible changes can
// only be done by creating a new major version of the extension.
type CursorShapeManagerV1 wl.Object

// Note: Do not modify this variable.
var CursorShapeManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_cursor_shape_manager_v1",
}

// # Destroy the manager
//
// Destroy the cursor shape manager.
func (S *CursorShapeManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Manage the cursor shape of a pointer device
//
// Obtain a wp_cursor_shape_device_v1 for a wl_pointer object.
//
// When the pointer capability is removed from the wl_seat, the
// wp_cursor_shape_device_v1 object becomes inert.
func (S *CursorShapeManagerV1) GetPointer(pointer wl.Pointer) CursorShapeDeviceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &CursorShapeDeviceV1Interface)
	M.WriteObject(wl.Object(pointer), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_pointer", wl.NewId(R), wl.Object(pointer))
	}
	return CursorShapeDeviceV1(R)
}

// # Manage the cursor shape of a tablet tool device
//
// Obtain a wp_cursor_shape_device_v1 for a zwp_tablet_tool_v2 object.
//
// When the zwp_tablet_tool_v2 is removed, the wp_cursor_shape_device_v1
// object becomes inert.
func (S *CursorShapeManagerV1) GetTabletToolV2(tabletTool zwp.TabletToolV2) CursorShapeDeviceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &CursorShapeDeviceV1Interface)
	M.WriteObject(wl.Object(tabletTool), false)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_tablet_tool_v2", wl.NewId(R), wl.Object(tabletTool))
	}
	return CursorShapeDeviceV1(R)
}

// # Cursor shape for a device
//
// This interface allows clients to set the cursor shape.
type CursorShapeDeviceV1 wl.Object

// Note: Do not modify this variable.
var CursorShapeDeviceV1Interface = wl.Interface{
	ErrorStr: errorStrCursorShapeDeviceV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_cursor_shape_device_v1",
}

func errorStrCursorShapeDeviceV1(code uint32) string {
	return CursorShapeDeviceV1Error(code).String()
}

// # Cursor shapes
//
// This enum describes cursor shapes.
//
// The names are taken from the CSS W3C specification:
// https://w3c.github.io/csswg-drafts/css-ui/#cursor
// with a few additions.
//
// Note that there are some groups of cursor shapes that are related:
// The first group is drag-and-drop cursors which are used to indicate
// the selected action during dnd operations. The second group is resize
// cursors which are used to indicate resizing and moving possibilities
// on window borders. It is recommended that the shapes in these groups
// should use visually compatible images and metaphors.
type CursorShapeDeviceV1Shape int32

const (
	CursorShapeDeviceV1ShapeDefault      CursorShapeDeviceV1Shape = 1  // Default cursor
	CursorShapeDeviceV1ShapeContextMenu  CursorShapeDeviceV1Shape = 2  // A context menu is available for the object under the cursor
	CursorShapeDeviceV1ShapeHelp         CursorShapeDeviceV1Shape = 3  // Help is available for the object under the cursor
	CursorShapeDeviceV1ShapePointer      CursorShapeDeviceV1Shape = 4  // Pointer that indicates a link or another interactive element
	CursorShapeDeviceV1ShapeProgress     CursorShapeDeviceV1Shape = 5  // Progress indicator
	CursorShapeDeviceV1ShapeWait         CursorShapeDeviceV1Shape = 6  // Program is busy, user should wait
	CursorShapeDeviceV1ShapeCell         CursorShapeDeviceV1Shape = 7  // A cell or set of cells may be selected
	CursorShapeDeviceV1ShapeCrosshair    CursorShapeDeviceV1Shape = 8  // Simple crosshair
	CursorShapeDeviceV1ShapeText         CursorShapeDeviceV1Shape = 9  // Text may be selected
	CursorShapeDeviceV1ShapeVerticalText CursorShapeDeviceV1Shape = 10 // Vertical text may be selected
	CursorShapeDeviceV1ShapeAlias        CursorShapeDeviceV1Shape = 11 // Drag-and-drop: alias of/shortcut to something is to be created
	CursorShapeDeviceV1ShapeCopy         CursorShapeDeviceV1Shape = 12 // Drag-and-drop: something is to be copied
	CursorShapeDeviceV1ShapeMove         CursorShapeDeviceV1Shape = 13 // Drag-and-drop: something is to be moved
	CursorShapeDeviceV1ShapeNoDrop       CursorShapeDeviceV1Shape = 14 // Drag-and-drop: the dragged item cannot be dropped at the current cursor location
	CursorShapeDeviceV1ShapeNotAllowed   CursorShapeDeviceV1Shape = 15 // Drag-and-drop: the requested action will not be carried out
	CursorShapeDeviceV1ShapeGrab         CursorShapeDeviceV1Shape = 16 // Drag-and-drop: something can be grabbed
	CursorShapeDeviceV1ShapeGrabbing     CursorShapeDeviceV1Shape = 17 // Drag-and-drop: something is being grabbed
	CursorShapeDeviceV1ShapeEResize      CursorShapeDeviceV1Shape = 18 // Resizing: the east border is to be moved
	CursorShapeDeviceV1ShapeNResize      CursorShapeDeviceV1Shape = 19 // Resizing: the north border is to be moved
	CursorShapeDeviceV1ShapeNeResize     CursorShapeDeviceV1Shape = 20 // Resizing: the north-east corner is to be moved
	CursorShapeDeviceV1ShapeNwResize     CursorShapeDeviceV1Shape = 21 // Resizing: the north-west corner is to be moved
	CursorShapeDeviceV1ShapeSResize      CursorShapeDeviceV1Shape = 22 // Resizing: the south border is to be moved
	CursorShapeDeviceV1ShapeSeResize     CursorShapeDeviceV1Shape = 23 // Resizing: the south-east corner is to be moved
	CursorShapeDeviceV1ShapeSwResize     CursorShapeDeviceV1Shape = 24 // Resizing: the south-west corner is to be moved
	CursorShapeDeviceV1ShapeWResize      CursorShapeDeviceV1Shape = 25 // Resizing: the west border is to be moved
	CursorShapeDeviceV1ShapeEwResize     CursorShapeDeviceV1Shape = 26 // Resizing: the east and west borders are to be moved
	CursorShapeDeviceV1ShapeNsResize     CursorShapeDeviceV1Shape = 27 // Resizing: the north and south borders are to be moved
	CursorShapeDeviceV1ShapeNeswResize   CursorShapeDeviceV1Shape = 28 // Resizing: the north-east and south-west corners are to be moved
	CursorShapeDeviceV1ShapeNwseResize   CursorShapeDeviceV1Shape = 29 // Resizing: the north-west and south-east corners are to be moved
	CursorShapeDeviceV1ShapeColResize    CursorShapeDeviceV1Shape = 30 // Resizing: that the item/column can be resized horizontally
	CursorShapeDeviceV1ShapeRowResize    CursorShapeDeviceV1Shape = 31 // Resizing: that the item/row can be resized vertically
	CursorShapeDeviceV1ShapeAllScroll    CursorShapeDeviceV1Shape = 32 // Something can be scrolled in any direction
	CursorShapeDeviceV1ShapeZoomIn       CursorShapeDeviceV1Shape = 33 // Something can be zoomed in
	CursorShapeDeviceV1ShapeZoomOut      CursorShapeDeviceV1Shape = 34 // Something can be zoomed out
	CursorShapeDeviceV1ShapeDndAsk       CursorShapeDeviceV1Shape = 35 // Drag-and-drop: the user will select which action will be carried out (non-css value)
	CursorShapeDeviceV1ShapeAllResize    CursorShapeDeviceV1Shape = 36 // Resizing: something can be moved or resized in any direction (non-css value)
)

const strCursorShapeDeviceV1Shape = "defaultcontext_menuhelppointerprogresswaitcellcrosshairtextvertical_textaliascopymoveno_dropnot_allowedgrabgrabbinge_resizen_resizene_resizenw_resizes_resizese_resizesw_resizew_resizeew_resizens_resizenesw_resizenwse_resizecol_resizerow_resizeall_scrollzoom_inzoom_outdnd_askall_resize"

var mapCursorShapeDeviceV1Shape = map[CursorShapeDeviceV1Shape]string{1: strCursorShapeDeviceV1Shape[0:7], 10: strCursorShapeDeviceV1Shape[59:72], 11: strCursorShapeDeviceV1Shape[72:77], 12: strCursorShapeDeviceV1Shape[77:81], 13: strCursorShapeDeviceV1Shape[81:85], 14: strCursorShapeDeviceV1Shape[85:92], 15: strCursorShapeDeviceV1Shape[92:103], 16: strCursorShapeDeviceV1Shape[103:107], 17: strCursorShapeDeviceV1Shape[107:115], 18: strCursorShapeDeviceV1Shape[115:123], 19: strCursorShapeDeviceV1Shape[123:131], 2: strCursorShapeDeviceV1Shape[7:19], 20: strCursorShapeDeviceV1Shape[131:140], 21: strCursorShapeDeviceV1Shape[140:149], 22: strCursorShapeDeviceV1Shape[149:157], 23: strCursorShapeDeviceV1Shape[157:166], 24: strCursorShapeDeviceV1Shape[166:175], 25: strCursorShapeDeviceV1Shape[175:183], 26: strCursorShapeDeviceV1Shape[183:192], 27: strCursorShapeDeviceV1Shape[192:201], 28: strCursorShapeDeviceV1Shape[201:212], 29: strCursorShapeDeviceV1Shape[212:223], 3: strCursorShapeDeviceV1Shape[19:23], 30: strCursorShapeDeviceV1Shape[223:233], 31: strCursorShapeDeviceV1Shape[233:243], 32: strCursorShapeDeviceV1Shape[243:253], 33: strCursorShapeDeviceV1Shape[253:260], 34: strCursorShapeDeviceV1Shape[260:268], 35: strCursorShapeDeviceV1Shape[268:275], 36: strCursorShapeDeviceV1Shape[275:285], 4: strCursorShapeDeviceV1Shape[23:30], 5: strCursorShapeDeviceV1Shape[30:38], 6: strCursorShapeDeviceV1Shape[38:42], 7: strCursorShapeDeviceV1Shape[42:46], 8: strCursorShapeDeviceV1Shape[46:55], 9: strCursorShapeDeviceV1Shape[55:59]}

func (v CursorShapeDeviceV1Shape) String() string {
	if str, ok := mapCursorShapeDeviceV1Shape[v]; ok {
		return str
	}
	return fmt.Sprintf("CursorShapeDeviceV1Shape(%d)", v)
}

type CursorShapeDeviceV1Error int32

const (
	CursorShapeDeviceV1ErrorInvalidShape CursorShapeDeviceV1Error = 1 // The specified shape value is invalid
)

const strCursorShapeDeviceV1Error = "invalid_shape"

var mapCursorShapeDeviceV1Error = map[CursorShapeDeviceV1Error]string{1: strCursorShapeDeviceV1Error[0:13]}

func (v CursorShapeDeviceV1Error) String() string {
	if str, ok := mapCursorShapeDeviceV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("CursorShapeDeviceV1Error(%d)", v)
}

// # Destroy the cursor shape device
//
// Destroy the cursor shape device.
//
// The device cursor shape remains unchanged.
func (S *CursorShapeDeviceV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set device cursor to the shape
//
// Sets the device cursor to the specified shape. The compositor will
// change the cursor image based on the specified shape.
//
// The cursor actually changes only if the input device focus is one of
// the requesting client's surfaces. If any, the previous cursor image
// (surface or shape) is replaced.
//
// The "shape" argument must be a valid enum entry, otherwise the
// invalid_shape protocol error is raised.
//
// This is similar to the wl_pointer.set_cursor and
// zwp_tablet_tool_v2.set_cursor requests, but this request accepts a
// shape instead of contents in the form of a surface. Clients can mix
// set_cursor and set_shape requests.
//
// The serial parameter must match the latest wl_pointer.enter or
// zwp_tablet_tool_v2.proximity_in serial number sent to the client.
// Otherwise the request will be ignored.
func (S *CursorShapeDeviceV1) SetShape(serial uint32, shape CursorShapeDeviceV1Shape) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(serial)
	M.WriteUint(uint32(shape))
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_shape", serial, uint32(shape))
	}
}
