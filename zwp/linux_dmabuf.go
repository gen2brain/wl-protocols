// Copyright © 2014, 2015 Collabora, Ltd.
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

// # Factory for creating dmabuf-based wl_buffers
//
// This interface offers ways to create generic dmabuf-based wl_buffers.
//
// For more information about dmabuf, see:
// https://www.kernel.org/doc/html/next/userspace-api/dma-buf-alloc-exchange.html
//
// Clients can use the get_surface_feedback request to get dmabuf feedback
// for a particular surface. If the client wants to retrieve feedback not
// tied to a surface, they can use the get_default_feedback request.
//
// The following are required from clients:
//
//   - Clients must ensure that either all data in the dma-buf is
//     coherent for all subsequent read access or that coherency is
//     correctly handled by the underlying kernel-side dma-buf
//     implementation.
//
//   - Don't make any more attachments after sending the buffer to the
//     compositor. Making more attachments later increases the risk of
//     the compositor not being able to use (re-import) an existing
//     dmabuf-based wl_buffer.
//
// The underlying graphics stack must ensure the following:
//
//   - The dmabuf file descriptors relayed to the server will stay valid
//     for the whole lifetime of the wl_buffer. This means the server may
//     at any time use those fds to import the dmabuf into any kernel
//     sub-system that might accept it.
//
// However, when the underlying graphics stack fails to deliver the
// promise, because of e.g. a device hot-unplug which raises internal
// errors, after the wl_buffer has been successfully created the
// compositor must not raise protocol errors to the client when dmabuf
// import later fails.
//
// To create a wl_buffer from one or more dmabufs, a client creates a
// zwp_linux_buffer_params_v1 object with a zwp_linux_dmabuf_v1.create_params
// request. All planes required by the intended format are added with
// the 'add' request. Finally, a 'create' or 'create_immed' request is
// issued, which has the following outcome depending on the import success.
//
// The 'create' request,
//   - on success, triggers a 'created' event which provides the final
//     wl_buffer to the client.
//   - on failure, triggers a 'failed' event to convey that the server
//     cannot use the dmabufs received from the client.
//
// For the 'create_immed' request,
//   - on success, the server immediately imports the added dmabufs to
//     create a wl_buffer. No event is sent from the server in this case.
//   - on failure, the server can choose to either:
//   - terminate the client by raising a fatal error.
//   - mark the wl_buffer as failed, and send a 'failed' event to the
//     client. If the client uses a failed wl_buffer as an argument to any
//     request, the behaviour is compositor implementation-defined.
//
// For all DRM formats and unless specified in another protocol extension,
// pre-multiplied alpha is used for pixel values.
//
// Unless specified otherwise in another protocol extension, implicit
// synchronization is used. In other words, compositors and clients must
// wait and signal fences implicitly passed via the DMA-BUF's reservation
// mechanism.
type LinuxDmabufV1 wl.Object

type LinuxDmabufV1Listener struct {
	// # Supported buffer format
	//
	// This event advertises one buffer format that the server supports.
	// All the supported formats are advertised once when the client
	// binds to this interface. A roundtrip after binding guarantees
	// that the client has received all supported formats.
	//
	// For the definition of the format codes, see the
	// zwp_linux_buffer_params_v1::create request.
	//
	// Starting version 4, the format event is deprecated and must not be
	// sent by compositors. Instead, use get_default_feedback or
	// get_surface_feedback.
	//
	// Deprecated: This item was deprecated in version 4.
	Format func(data any, self LinuxDmabufV1, format uint32) error

	// # Supported buffer format modifier
	//
	// This event advertises the formats that the server supports, along with
	// the modifiers supported for each format. All the supported modifiers
	// for all the supported formats are advertised once when the client
	// binds to this interface. A roundtrip after binding guarantees that
	// the client has received all supported format-modifier pairs.
	//
	// For legacy support, DRM_FORMAT_MOD_INVALID (that is, modifier_hi ==
	// 0x00ffffff and modifier_lo == 0xffffffff) is allowed in this event.
	// It indicates that the server can support the format with an implicit
	// modifier. When a plane has DRM_FORMAT_MOD_INVALID as its modifier, it
	// is as if no explicit modifier is specified. The effective modifier
	// will be derived from the dmabuf.
	//
	// A compositor that sends valid modifiers and DRM_FORMAT_MOD_INVALID for
	// a given format supports both explicit modifiers and implicit modifiers.
	//
	// For the definition of the format and modifier codes, see the
	// zwp_linux_buffer_params_v1::create and zwp_linux_buffer_params_v1::add
	// requests.
	//
	// Starting version 4, the modifier event is deprecated and must not be
	// sent by compositors. Instead, use get_default_feedback or
	// get_surface_feedback.
	//
	// Deprecated: This item was deprecated in version 4.
	Modifier func(data any, self LinuxDmabufV1, format uint32, modifierHi uint32, modifierLo uint32) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var LinuxDmabufV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchLinuxDmabufV1Format, dispatchLinuxDmabufV1Modifier},
	NumFd:    []int{0, 0},
	Name:     "zwp_linux_dmabuf_v1",
}

// SetListener sets the event listener for the LinuxDmabufV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *LinuxDmabufV1) SetListener(listener LinuxDmabufV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchLinuxDmabufV1Format(O wl.Object, M wl.Message) error {
	format, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(LinuxDmabufV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "format", format)
		return nil
	}

	F := L.Format
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "format", format)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LinuxDmabufV1(O), format)
	}
	return R
}

func dispatchLinuxDmabufV1Modifier(O wl.Object, M wl.Message) error {
	format, err := M.ReadUint()
	if err != nil {
		return err
	}
	modifierHi, err := M.ReadUint()
	if err != nil {
		return err
	}
	modifierLo, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(LinuxDmabufV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "modifier", format, modifierHi, modifierLo)
		return nil
	}

	F := L.Modifier
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "modifier", format, modifierHi, modifierLo)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LinuxDmabufV1(O), format, modifierHi, modifierLo)
	}
	return R
}

// # Unbind the factory
//
// Objects created through this interface, especially wl_buffers, will
// remain valid.
func (S *LinuxDmabufV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create a temporary object for buffer parameters
//
// This temporary object is used to collect multiple dmabuf handles into
// a single batch to create a wl_buffer. It can only be used once and
// should be destroyed after a 'created' or 'failed' event has been
// received.
func (S *LinuxDmabufV1) CreateParams() LinuxBufferParamsV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &LinuxBufferParamsV1Interface)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_params", wl.NewId(R))
	}
	return LinuxBufferParamsV1(R)
}

// # Get default feedback
//
// This request creates a new zwp_linux_dmabuf_feedback_v1 object not bound
// to a particular surface. This object will deliver feedback about dmabuf
// parameters to use if the client doesn't support per-surface feedback
// (see get_surface_feedback).
func (S *LinuxDmabufV1) GetDefaultFeedback() LinuxDmabufFeedbackV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &LinuxDmabufFeedbackV1Interface)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_default_feedback", wl.NewId(R))
	}
	return LinuxDmabufFeedbackV1(R)
}

// # Get feedback for a surface
//
// This request creates a new zwp_linux_dmabuf_feedback_v1 object for the
// specified wl_surface. This object will deliver feedback about dmabuf
// parameters to use for buffers attached to this surface.
//
// If the surface is destroyed before the zwp_linux_dmabuf_feedback_v1 object,
// the feedback object becomes inert.
func (S *LinuxDmabufV1) GetSurfaceFeedback(surface wl.Surface) LinuxDmabufFeedbackV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &LinuxDmabufFeedbackV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_surface_feedback", wl.NewId(R), wl.Object(surface))
	}
	return LinuxDmabufFeedbackV1(R)
}

// # Parameters for creating a dmabuf-based wl_buffer
//
// This temporary object is a collection of dmabufs and other
// parameters that together form a single logical buffer. The temporary
// object may eventually create one wl_buffer unless cancelled by
// destroying it before requesting 'create'.
//
// Single-planar formats only require one dmabuf, however
// multi-planar formats may require more than one dmabuf. For all
// formats, an 'add' request must be called once per plane (even if the
// underlying dmabuf fd is identical).
//
// You must use consecutive plane indices ('plane_idx' argument for 'add')
// from zero to the number of planes used by the drm_fourcc format code.
// All planes required by the format must be given exactly once, but can
// be given in any order. Each plane index can only be set once; subsequent
// calls with a plane index which has already been set will result in a
// plane_set error being generated.
type LinuxBufferParamsV1 wl.Object

type LinuxBufferParamsV1Listener struct {
	// # Buffer creation succeeded
	//
	// This event indicates that the attempted buffer creation was
	// successful. It provides the new wl_buffer referencing the dmabuf(s).
	//
	// Upon receiving this event, the client should destroy the
	// zwp_linux_buffer_params_v1 object.
	Created func(data any, self LinuxBufferParamsV1, buffer wl.Buffer) error

	// # Buffer creation failed
	//
	// This event indicates that the attempted buffer creation has
	// failed. It usually means that one of the dmabuf constraints
	// has not been fulfilled.
	//
	// Upon receiving this event, the client should destroy the
	// zwp_linux_buffer_params_v1 object.
	Failed func(data any, self LinuxBufferParamsV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var LinuxBufferParamsV1Interface = wl.Interface{
	ErrorStr: errorStrLinuxBufferParamsV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchLinuxBufferParamsV1Created, dispatchLinuxBufferParamsV1Failed},
	NumFd:    []int{0, 0},
	Name:     "zwp_linux_buffer_params_v1",
}

func errorStrLinuxBufferParamsV1(code uint32) string {
	return LinuxBufferParamsV1Error(code).String()
}

// SetListener sets the event listener for the LinuxBufferParamsV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *LinuxBufferParamsV1) SetListener(listener LinuxBufferParamsV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

type LinuxBufferParamsV1Error int32

const (
	LinuxBufferParamsV1ErrorAlreadyUsed       LinuxBufferParamsV1Error = 0 // The zwp_linux_buffer_params_v1 object has already been used to create a wl_buffer
	LinuxBufferParamsV1ErrorPlaneIdx          LinuxBufferParamsV1Error = 1 // Plane index out of bounds
	LinuxBufferParamsV1ErrorPlaneSet          LinuxBufferParamsV1Error = 2 // The plane index was already set
	LinuxBufferParamsV1ErrorIncomplete        LinuxBufferParamsV1Error = 3 // Missing or too many planes to create a buffer
	LinuxBufferParamsV1ErrorInvalidFormat     LinuxBufferParamsV1Error = 4 // Format not supported
	LinuxBufferParamsV1ErrorInvalidDimensions LinuxBufferParamsV1Error = 5 // Invalid width or height
	LinuxBufferParamsV1ErrorOutOfBounds       LinuxBufferParamsV1Error = 6 // Offset + stride * height goes out of dmabuf bounds
	LinuxBufferParamsV1ErrorInvalidWlBuffer   LinuxBufferParamsV1Error = 7 // Invalid wl_buffer resulted from importing dmabufs via the create_immed request on given buffer_params
	LinuxBufferParamsV1ErrorInvalidDevTSize   LinuxBufferParamsV1Error = 8 // An array with mismatching size for a dev_t was used
)

const strLinuxBufferParamsV1Error = "already_usedplane_idxplane_setincompleteinvalid_formatinvalid_dimensionsout_of_boundsinvalid_wl_bufferinvalid_dev_t_size"

var idxLinuxBufferParamsV1Error = [...]uint8{0, 12, 21, 30, 40, 54, 72, 85, 102, 120}

func (v LinuxBufferParamsV1Error) String() string {
	if v < 0 || v >= LinuxBufferParamsV1Error(len(idxLinuxBufferParamsV1Error)-1) {
		return fmt.Sprintf("LinuxBufferParamsV1Error(%d)", v)
	}
	return strLinuxBufferParamsV1Error[idxLinuxBufferParamsV1Error[v]:idxLinuxBufferParamsV1Error[v+1]]
}

type LinuxBufferParamsV1Flags uint32

const (
	LinuxBufferParamsV1FlagsYInvert     LinuxBufferParamsV1Flags = 1 // Contents are y-inverted
	LinuxBufferParamsV1FlagsInterlaced  LinuxBufferParamsV1Flags = 2 // Content is interlaced
	LinuxBufferParamsV1FlagsBottomFirst LinuxBufferParamsV1Flags = 4 // Bottom field first
)

func (v LinuxBufferParamsV1Flags) String() string {
	return fmt.Sprintf("LinuxBufferParamsV1Flags(%x)", uint32(v))
}

func dispatchLinuxBufferParamsV1Created(O wl.Object, M wl.Message) error {
	buffer, err := M.ReadNewId(O, &wl.BufferInterface)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(LinuxBufferParamsV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "created", wl.NewId(buffer))
		return nil
	}

	F := L.Created
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "created", wl.NewId(buffer))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LinuxBufferParamsV1(O), wl.Buffer(buffer))
	}
	return R
}

func dispatchLinuxBufferParamsV1Failed(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(LinuxBufferParamsV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "failed")
		return nil
	}

	F := L.Failed
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "failed")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LinuxBufferParamsV1(O))
	}
	return R
}

// # Delete this object, used or not
//
// Cleans up the temporary data sent to the server for dmabuf-based
// wl_buffer creation.
func (S *LinuxBufferParamsV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Add a dmabuf to the temporary set
//
// This request adds one dmabuf to the set in this
// zwp_linux_buffer_params_v1.
//
// The 64-bit unsigned value combined from modifier_hi and modifier_lo
// is the dmabuf layout modifier. DRM AddFB2 ioctl calls this the
// fb modifier, which is defined in drm_mode.h of Linux UAPI.
// This is an opaque token. Drivers use this token to express tiling,
// compression, etc. driver-specific modifications to the base format
// defined by the DRM fourcc code.
//
// Starting from version 4, the invalid_format protocol error is sent if
// the format + modifier pair was not advertised as supported.
//
// Starting from version 5, the invalid_format protocol error is sent if
// all planes don't use the same modifier.
//
// This request raises the PLANE_IDX error if plane_idx is too large.
// The error PLANE_SET is raised if attempting to set a plane that
// was already set.
func (S *LinuxBufferParamsV1) Add(fd int, planeIdx uint32, offset uint32, stride uint32, modifierHi uint32, modifierLo uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(1)
	M.WriteFd(fd)
	M.WriteUint(planeIdx)
	M.WriteUint(offset)
	M.WriteUint(stride)
	M.WriteUint(modifierHi)
	M.WriteUint(modifierLo)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "add", fd, planeIdx, offset, stride, modifierHi, modifierLo)
	}
}

// # Create a wl_buffer from the given dmabufs
//
// This asks for creation of a wl_buffer from the added dmabuf
// buffers. The wl_buffer is not created immediately but returned via
// the 'created' event if the dmabuf sharing succeeds. The sharing
// may fail at runtime for reasons a client cannot predict, in
// which case the 'failed' event is triggered.
//
// The 'format' argument is a DRM_FORMAT code, as defined by the
// libdrm's drm_fourcc.h. The Linux kernel's DRM sub-system is the
// authoritative source on how the format codes should work.
//
// The 'flags' is a bitfield of the flags defined in enum "flags".
// 'y_invert' means that the image needs to be y-flipped.
//
// Flag 'interlaced' means that the frame in the buffer is not
// progressive as usual, but interlaced. An interlaced buffer as
// supported here must always contain both top and bottom fields.
// The top field always begins on the first pixel row. The temporal
// ordering between the two fields is top field first, unless
// 'bottom_first' is specified. It is undefined whether 'bottom_first'
// is ignored if 'interlaced' is not set.
//
// This protocol does not convey any information about field rate,
// duration, or timing, other than the relative ordering between the
// two fields in one buffer. A compositor may have to estimate the
// intended field rate from the incoming buffer rate. It is undefined
// whether the time of receiving wl_surface.commit with a new buffer
// attached, applying the wl_surface state, wl_surface.frame callback
// trigger, presentation, or any other point in the compositor cycle
// is used to measure the frame or field times. There is no support
// for detecting missed or late frames/fields/buffers either, and
// there is no support whatsoever for cooperating with interlaced
// compositor output.
//
// The composited image quality resulting from the use of interlaced
// buffers is explicitly undefined. A compositor may use elaborate
// hardware features or software to deinterlace and create progressive
// output frames from a sequence of interlaced input buffers, or it
// may produce substandard image quality. However, compositors that
// cannot guarantee reasonable image quality in all cases are recommended
// to just reject all interlaced buffers.
//
// Any argument errors, including non-positive width or height,
// mismatch between the number of planes and the format, bad
// format, bad offset or stride, may be indicated by fatal protocol
// errors: INCOMPLETE, INVALID_FORMAT, INVALID_DIMENSIONS,
// OUT_OF_BOUNDS.
//
// Dmabuf import errors in the server that are not obvious client
// bugs are returned via the 'failed' event as non-fatal. This
// allows attempting dmabuf sharing and falling back in the client
// if it fails.
//
// This request can be sent only once in the object's lifetime, after
// which the only legal request is destroy. This object should be
// destroyed after issuing a 'create' request. Attempting to use this
// object after issuing 'create' raises the ALREADY_USED protocol error.
//
// It is not mandatory to issue 'create'. If a client wants to
// cancel the buffer creation, it can just destroy this object.
func (S *LinuxBufferParamsV1) Create(width int32, height int32, format uint32, flags LinuxBufferParamsV1Flags) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteInt(width)
	M.WriteInt(height)
	M.WriteUint(format)
	M.WriteUint(uint32(flags))
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create", width, height, format, uint32(flags))
	}
}

// # Immediately create a wl_buffer from the given dmabufs
//
// This asks for immediate creation of a wl_buffer by importing the
// added dmabufs.
//
// In case of import success, no event is sent from the server, and the
// wl_buffer is ready to be used by the client.
//
// Upon import failure, either of the following may happen, as seen fit
// by the implementation:
//   - the client is terminated with one of the following fatal protocol
//     errors:
//   - INCOMPLETE, INVALID_FORMAT, INVALID_DIMENSIONS, OUT_OF_BOUNDS,
//     in case of argument errors such as mismatch between the number
//     of planes and the format, bad format, non-positive width or
//     height, or bad offset or stride.
//   - INVALID_WL_BUFFER, in case the cause for failure is unknown or
//     platform specific.
//   - the server creates an invalid wl_buffer, marks it as failed and
//     sends a 'failed' event to the client. The result of using this
//     invalid wl_buffer as an argument in any request by the client is
//     defined by the compositor implementation.
//
// This takes the same arguments as a 'create' request, and obeys the
// same restrictions.
func (S *LinuxBufferParamsV1) CreateImmed(width int32, height int32, format uint32, flags LinuxBufferParamsV1Flags) wl.Buffer {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &wl.BufferInterface)
	M.WriteInt(width)
	M.WriteInt(height)
	M.WriteUint(format)
	M.WriteUint(uint32(flags))
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_immed", wl.NewId(R), width, height, format, uint32(flags))
	}
	return wl.Buffer(R)
}

// # Set the target device of the wl_buffer
//
// Set the device the compositor should import the dmabufs to for sampling
// in the next create or create_immed request.
//
// To avoid race conditions when the compositor removes a device from the
// tranches, it is not a protocol error if the device hasn't been advertised
// by the compositor in a tranche with the sampling flag, but the import is
// likely to fail in that case.
//
// If the client doesn't know a suitable target device, it shouldn't set one,
// and the compositor should attempt import on all devices it supports.
//
// If the array is too small to contain a dev_t or larger than required, the
// invalid_dev_t_size error will be emitted.
func (S *LinuxBufferParamsV1) SetSamplingDevice(device []byte) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteArray(device)
	M.WriteHeader(O.GetId(), 4)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_sampling_device", device)
	}
}

// # Dmabuf feedback
//
// This object advertises dmabuf parameters feedback. This includes the
// preferred devices and the supported formats/modifiers.
//
// The parameters are sent once when this object is created and whenever they
// change. The done event is always sent once after all parameters have been
// sent. When a single parameter changes, all parameters are re-sent by the
// compositor.
//
// Compositors can re-send the parameters when the current client buffer
// allocations are sub-optimal. Compositors should not re-send the
// parameters if re-allocating the buffers would not result in a more optimal
// configuration. In particular, compositors should avoid sending the exact
// same parameters multiple times in a row.
//
// The tranche_target_device and tranche_formats events are grouped by
// tranches of preference. For each tranche, a tranche_target_device, one
// tranche_flags and one or more tranche_formats events are sent, followed
// by a tranche_done event finishing the list. The tranches are sent in
// descending order of preference. All formats and modifiers in the same
// tranche have the same preference.
//
// To send parameters, the compositor sends one main_device event (unless
// the client bound version 6 or above), tranches (each consisting of one
// tranche_target_device event, one tranche_flags event, tranche_formats
// events and then a tranche_done event), then one done event.
//
// With version 6 and above, the compositor must always advertise at least
// one tranche with the sampling flag set.
type LinuxDmabufFeedbackV1 wl.Object

type LinuxDmabufFeedbackV1Listener struct {
	// # All feedback has been sent
	//
	// This event is sent after all parameters of a zwp_linux_dmabuf_feedback_v1
	// object have been sent.
	//
	// This allows changes to the zwp_linux_dmabuf_feedback_v1 parameters to be
	// seen as atomic, even if they happen via multiple events.
	Done func(data any, self LinuxDmabufFeedbackV1) error

	// # Format and modifier table
	//
	// This event provides a file descriptor which can be memory-mapped to
	// access the format and modifier table.
	//
	// The table contains a tightly packed array of consecutive format +
	// modifier pairs. Each pair is 16 bytes wide. It contains a format as a
	// 32-bit unsigned integer, followed by 4 bytes of unused padding, and a
	// modifier as a 64-bit unsigned integer. The native endianness is used.
	//
	// The client must map the file descriptor in read-only private mode.
	//
	// Compositors are not allowed to mutate the table file contents once this
	// event has been sent. Instead, compositors must create a new, separate
	// table file and re-send feedback parameters. Compositors are allowed to
	// store duplicate format + modifier pairs in the table.
	FormatTable func(data any, self LinuxDmabufFeedbackV1, fd int, size uint32) error

	// # Preferred main device
	//
	// This event advertises the main device that the server prefers to use
	// when direct scan-out to the target device isn't possible. The
	// advertised main device may be different for each
	// zwp_linux_dmabuf_feedback_v1 object, and may change over time.
	//
	// There is exactly one main device. The compositor must send at least
	// one preference tranche with tranche_target_device equal to main_device.
	//
	// Clients need to create buffers that the main device can import and
	// read from, otherwise creating the dmabuf wl_buffer will fail (see the
	// zwp_linux_buffer_params_v1.create and create_immed requests for details).
	// The main device will also likely be kept active by the compositor,
	// so clients can use it instead of waking up another device for power
	// savings.
	//
	// In general the device is a DRM node. The DRM node type (primary vs.
	// render) is unspecified. Clients must not rely on the compositor sending
	// a particular node type. Clients cannot check two devices for equality
	// by comparing the dev_t value.
	//
	// If explicit modifiers are not supported and the client performs buffer
	// allocations on a different device than the main device, then the client
	// must force the buffer to have a linear layout.
	//
	// With version 6 and above, this event is no longer sent. Clients should
	// use a device with the sampling flag in the tranches instead.
	//
	// Deprecated: This item was deprecated in version 6.
	MainDevice func(data any, self LinuxDmabufFeedbackV1, device []byte) error

	// # A preference tranche has been sent
	//
	// This event splits tranche_target_device and tranche_formats events into
	// preference tranches. It is sent after a set of tranche_target_device
	// and tranche_formats events; it represents the end of a tranche. The
	// next tranche will have a lower preference.
	TrancheDone func(data any, self LinuxDmabufFeedbackV1) error

	// # Target device
	//
	// This event advertises the target device that the server prefers to use
	// for a buffer created given this tranche. The advertised target device
	// may be different for each preference tranche, and may change over time.
	//
	// There is exactly one target device per tranche.
	//
	// The target device may be a scan-out device, for example if the
	// compositor prefers to directly scan-out a buffer created given this
	// tranche. The target device may be a rendering device, for example if
	// the compositor prefers to texture from said buffer.
	//
	// The client can use this hint to allocate the buffer in a way that makes
	// it accessible from the target device, ideally directly. The buffer must
	// still be accessible from a device with the sampling flag, either through
	// direct import or a potentially more expensive fallback path. If the
	// buffer can't be directly imported for sampling, then clients must be
	// prepared for the compositor changing the tranche priority or making
	// wl_buffer creation fail (see the zwp_linux_buffer_params_v1.create and
	// create_immed requests for details).
	//
	// If the device is a DRM node, the DRM node type (primary vs. render) is
	// unspecified. Clients must not rely on the compositor sending a
	// particular node type. Clients cannot check two devices for equality by
	// comparing the dev_t value.
	//
	// This event is tied to a preference tranche, see the tranche_done event.
	TrancheTargetDevice func(data any, self LinuxDmabufFeedbackV1, device []byte) error

	// # Supported buffer format modifiers
	//
	// This event advertises the format + modifier combinations that the
	// compositor supports.
	//
	// It carries an array of indices, each referring to a format + modifier
	// pair in the last received format table (see the format_table event).
	// Each index is a 16-bit unsigned integer in native endianness.
	//
	// For legacy support, DRM_FORMAT_MOD_INVALID is an allowed modifier.
	// It indicates that the server can support the format with an implicit
	// modifier. When a buffer has DRM_FORMAT_MOD_INVALID as its modifier, it
	// is as if no explicit modifier is specified. The effective modifier
	// will be derived from the dmabuf.
	//
	// A compositor that sends valid modifiers and DRM_FORMAT_MOD_INVALID for
	// a given format supports both explicit modifiers and implicit modifiers.
	//
	// Compositors must not send duplicate format + modifier pairs within the
	// same tranche or across two different tranches with the same target
	// device and flags.
	//
	// This event is tied to a preference tranche, see the tranche_done event.
	//
	// For the definition of the format and modifier codes, see the
	// zwp_linux_buffer_params_v1.create request.
	TrancheFormats func(data any, self LinuxDmabufFeedbackV1, indices []byte) error

	// # Tranche flags
	//
	// This event sets tranche-specific flags. This event is tied to a
	// preference tranche, see the tranche_done event.
	// With version 6 and above, the compositor must set at least one flag
	// in each tranche.
	TrancheFlags func(data any, self LinuxDmabufFeedbackV1, flags LinuxDmabufFeedbackV1TrancheFlags) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var LinuxDmabufFeedbackV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchLinuxDmabufFeedbackV1Done, dispatchLinuxDmabufFeedbackV1FormatTable, dispatchLinuxDmabufFeedbackV1MainDevice, dispatchLinuxDmabufFeedbackV1TrancheDone, dispatchLinuxDmabufFeedbackV1TrancheTargetDevice, dispatchLinuxDmabufFeedbackV1TrancheFormats, dispatchLinuxDmabufFeedbackV1TrancheFlags},
	NumFd:    []int{0, 1, 0, 0, 0, 0, 0},
	Name:     "zwp_linux_dmabuf_feedback_v1",
}

// SetListener sets the event listener for the LinuxDmabufFeedbackV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *LinuxDmabufFeedbackV1) SetListener(listener LinuxDmabufFeedbackV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

type LinuxDmabufFeedbackV1TrancheFlags uint32

const (
	// # Direct scan-out tranche
	//
	// The scanout flag is a hint that direct scan-out may be attempted by
	// the compositor on the target device if the client appropriately
	// allocates a buffer. How to allocate a buffer that can be scanned out
	// on the target device is implementation-defined.
	LinuxDmabufFeedbackV1TrancheFlagsScanout LinuxDmabufFeedbackV1TrancheFlags = 1
	// # Sampling tranche
	//
	// The sampling flag describes that the compositor is able to efficiently
	// sample from buffers imported to the target device if the client
	// appropriately allocates a buffer. How to allocate a buffer that can be
	// efficiently sampled on the target device is implementation defined.
	LinuxDmabufFeedbackV1TrancheFlagsSampling LinuxDmabufFeedbackV1TrancheFlags = 2
)

func (v LinuxDmabufFeedbackV1TrancheFlags) String() string {
	return fmt.Sprintf("LinuxDmabufFeedbackV1TrancheFlags(%x)", uint32(v))
}

func dispatchLinuxDmabufFeedbackV1Done(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(LinuxDmabufFeedbackV1Listener)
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
		R = F(O.GetData(), LinuxDmabufFeedbackV1(O))
	}
	return R
}

func dispatchLinuxDmabufFeedbackV1FormatTable(O wl.Object, M wl.Message) error {
	fd := M.ReadFd()
	size, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(LinuxDmabufFeedbackV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "format_table", fd, size)
		return nil
	}

	F := L.FormatTable
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "format_table", fd, size)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LinuxDmabufFeedbackV1(O), fd, size)
	}
	return R
}

func dispatchLinuxDmabufFeedbackV1MainDevice(O wl.Object, M wl.Message) error {
	device, err := M.ReadArray()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(LinuxDmabufFeedbackV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "main_device", device)
		return nil
	}

	F := L.MainDevice
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "main_device", device)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LinuxDmabufFeedbackV1(O), device)
	}
	return R
}

func dispatchLinuxDmabufFeedbackV1TrancheDone(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(LinuxDmabufFeedbackV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "tranche_done")
		return nil
	}

	F := L.TrancheDone
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "tranche_done")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LinuxDmabufFeedbackV1(O))
	}
	return R
}

func dispatchLinuxDmabufFeedbackV1TrancheTargetDevice(O wl.Object, M wl.Message) error {
	device, err := M.ReadArray()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(LinuxDmabufFeedbackV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "tranche_target_device", device)
		return nil
	}

	F := L.TrancheTargetDevice
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "tranche_target_device", device)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LinuxDmabufFeedbackV1(O), device)
	}
	return R
}

func dispatchLinuxDmabufFeedbackV1TrancheFormats(O wl.Object, M wl.Message) error {
	indices, err := M.ReadArray()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(LinuxDmabufFeedbackV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "tranche_formats", indices)
		return nil
	}

	F := L.TrancheFormats
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "tranche_formats", indices)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LinuxDmabufFeedbackV1(O), indices)
	}
	return R
}

func dispatchLinuxDmabufFeedbackV1TrancheFlags(O wl.Object, M wl.Message) error {
	flags, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(LinuxDmabufFeedbackV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "tranche_flags", uint32(flags))
		return nil
	}

	F := L.TrancheFlags
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "tranche_flags", uint32(flags))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LinuxDmabufFeedbackV1(O), LinuxDmabufFeedbackV1TrancheFlags(flags))
	}
	return R
}

// # Destroy the feedback object
//
// Using this request a client can tell the server that it is not going to
// use the zwp_linux_dmabuf_feedback_v1 object anymore.
func (S *LinuxDmabufFeedbackV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
