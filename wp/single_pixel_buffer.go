// Copyright © 2022 Simon Ser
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

import "codeberg.org/tesselslate/wl"

// # Global factory for single-pixel buffers
//
// The wp_single_pixel_buffer_manager_v1 interface is a factory for
// single-pixel buffers.
type SinglePixelBufferManagerV1 wl.Object

// Note: Do not modify this variable.
var SinglePixelBufferManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_single_pixel_buffer_manager_v1",
}

// # Destroy the manager
//
// Destroy the wp_single_pixel_buffer_manager_v1 object.
//
// The child objects created via this interface are unaffected.
func (S *SinglePixelBufferManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create a 1×1 buffer from 32-bit RGBA values
//
// Create a single-pixel buffer from four 32-bit RGBA values.
//
// Unless specified in another protocol extension, the RGBA values use
// pre-multiplied alpha.
//
// The width and height of the buffer are 1.
//
// The r, g, b and a arguments valid range is from UINT32_MIN (0)
// to UINT32_MAX (0xffffffff).
//
// These arguments should be interpreted as a percentage, i.e.
// - UINT32_MIN = 0% of the given color component
// - UINT32_MAX = 100% of the given color component
func (S *SinglePixelBufferManagerV1) CreateU32RgbaBuffer(r uint32, g uint32, b uint32, a uint32) wl.Buffer {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &wl.BufferInterface)
	M.WriteUint(r)
	M.WriteUint(g)
	M.WriteUint(b)
	M.WriteUint(a)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_u32_rgba_buffer", wl.NewId(R), r, g, b, a)
	}
	return wl.Buffer(R)
}
