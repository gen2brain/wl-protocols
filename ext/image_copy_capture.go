// Copyright © 2021-2023 Andri Yngvason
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

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Manager to inform clients and begin capturing
//
// This object is a manager which offers requests to start capturing from a
// source.
type ImageCopyCaptureManagerV1 wl.Object

// Note: Do not modify this variable.
var ImageCopyCaptureManagerV1Interface = wl.Interface{
	ErrorStr: errorStrImageCopyCaptureManagerV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "ext_image_copy_capture_manager_v1",
}

func errorStrImageCopyCaptureManagerV1(code uint32) string {
	return ImageCopyCaptureManagerV1Error(code).String()
}

type ImageCopyCaptureManagerV1Error int32

const (
	ImageCopyCaptureManagerV1ErrorInvalidOption ImageCopyCaptureManagerV1Error = 1 // Invalid option flag
)

const strImageCopyCaptureManagerV1Error = "invalid_option"

var mapImageCopyCaptureManagerV1Error = map[ImageCopyCaptureManagerV1Error]string{1: strImageCopyCaptureManagerV1Error[0:14]}

func (v ImageCopyCaptureManagerV1Error) String() string {
	if str, ok := mapImageCopyCaptureManagerV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("ImageCopyCaptureManagerV1Error(%d)", v)
}

type ImageCopyCaptureManagerV1Options uint32

const (
	ImageCopyCaptureManagerV1OptionsPaintCursors ImageCopyCaptureManagerV1Options = 1 // Paint cursors onto captured frames
)

func (v ImageCopyCaptureManagerV1Options) String() string {
	return fmt.Sprintf("ImageCopyCaptureManagerV1Options(%x)", uint32(v))
}

// # Capture an image capture source
//
// Create a capturing session for an image capture source.
//
// If the paint_cursors option is set, cursors shall be composited onto
// the captured frame. The cursor must not be composited onto the frame
// if this flag is not set.
//
// If the options bitfield is invalid, the invalid_option protocol error
// is sent.
func (S *ImageCopyCaptureManagerV1) CreateSession(source ImageCaptureSourceV1, options ImageCopyCaptureManagerV1Options) ImageCopyCaptureSessionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageCopyCaptureSessionV1Interface)
	M.WriteObject(wl.Object(source), false)
	M.WriteUint(uint32(options))
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_session", wl.NewId(R), wl.Object(source), uint32(options))
	}
	return ImageCopyCaptureSessionV1(R)
}

// # Capture the pointer cursor of an image capture source
//
// Create a cursor capturing session for the pointer of an image capture
// source.
func (S *ImageCopyCaptureManagerV1) CreatePointerCursorSession(source ImageCaptureSourceV1, pointer wl.Pointer) ImageCopyCaptureCursorSessionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageCopyCaptureCursorSessionV1Interface)
	M.WriteObject(wl.Object(source), false)
	M.WriteObject(wl.Object(pointer), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_pointer_cursor_session", wl.NewId(R), wl.Object(source), wl.Object(pointer))
	}
	return ImageCopyCaptureCursorSessionV1(R)
}

// # Destroy the manager
//
// Destroy the manager object.
//
// Other objects created via this interface are unaffected.
func (S *ImageCopyCaptureManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Image copy capture session
//
// This object represents an active image copy capture session.
//
// After a capture session is created, buffer constraint events will be
// emitted from the compositor to tell the client which buffer types and
// formats are supported for reading from the session. The compositor may
// re-send buffer constraint events whenever they change.
//
// The advertise buffer constraints, the compositor must send in no
// particular order: zero or more shm_format and dmabuf_format events, zero
// or one dmabuf_device event, and exactly one buffer_size event. Then the
// compositor must send a done event.
//
// When the client has received all the buffer constraints, it can create a
// buffer accordingly, attach it to the capture session using the
// attach_buffer request, set the buffer damage using the damage_buffer
// request and then send the capture request.
type ImageCopyCaptureSessionV1 wl.Object

type ImageCopyCaptureSessionV1Listener struct {
	// # Image capture source dimensions
	//
	// Provides the dimensions of the source image in buffer pixel coordinates.
	//
	// The client must attach buffers that match this size.
	BufferSize func(data any, width uint32, height uint32)

	// # Shm buffer format
	//
	// Provides the format that must be used for shared-memory buffers.
	//
	// This event may be emitted multiple times, in which case the client may
	// choose any given format.
	ShmFormat func(data any, format wl.ShmFormat)

	// # Dma-buf device
	//
	// This event advertises the device buffers must be allocated on for
	// dma-buf buffers.
	//
	// In general the device is a DRM node. The DRM node type (primary vs.
	// render) is unspecified. Clients must not rely on the compositor sending
	// a particular node type. Clients cannot check two devices for equality
	// by comparing the dev_t value.
	DmabufDevice func(data any, device []byte)

	// # Dma-buf format
	//
	// Provides the format that must be used for dma-buf buffers.
	//
	// The client may choose any of the modifiers advertised in the array of
	// 64-bit unsigned integers.
	//
	// This event may be emitted multiple times, in which case the client may
	// choose any given format.
	DmabufFormat func(data any, format uint32, modifiers []byte)

	// # All constraints have been sent
	//
	// This event is sent once when all buffer constraint events have been
	// sent.
	//
	// The compositor must always end a batch of buffer constraint events with
	// this event, regardless of whether it sends the initial constraints or
	// an update.
	Done func(data any)

	// # Session is no longer available
	//
	// This event indicates that the capture session has stopped and is no
	// longer available. This can happen in a number of cases, e.g. when the
	// underlying source is destroyed, if the user decides to end the image
	// capture, or if an unrecoverable runtime error has occurred.
	//
	// The client should destroy the session after receiving this event.
	Stopped func(data any)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ImageCopyCaptureSessionV1Interface = wl.Interface{
	ErrorStr: errorStrImageCopyCaptureSessionV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchImageCopyCaptureSessionV1BufferSize, dispatchImageCopyCaptureSessionV1ShmFormat, dispatchImageCopyCaptureSessionV1DmabufDevice, dispatchImageCopyCaptureSessionV1DmabufFormat, dispatchImageCopyCaptureSessionV1Done, dispatchImageCopyCaptureSessionV1Stopped},
	NumFd:    []int{0, 0, 0, 0, 0, 0},
	Name:     "ext_image_copy_capture_session_v1",
}

func errorStrImageCopyCaptureSessionV1(code uint32) string {
	return ImageCopyCaptureSessionV1Error(code).String()
}

// SetListener sets the event listener for the ImageCopyCaptureSessionV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ImageCopyCaptureSessionV1) SetListener(listener ImageCopyCaptureSessionV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

type ImageCopyCaptureSessionV1Error int32

const (
	ImageCopyCaptureSessionV1ErrorDuplicateFrame ImageCopyCaptureSessionV1Error = 1 // create_frame sent before destroying previous frame
)

const strImageCopyCaptureSessionV1Error = "duplicate_frame"

var mapImageCopyCaptureSessionV1Error = map[ImageCopyCaptureSessionV1Error]string{1: strImageCopyCaptureSessionV1Error[0:15]}

func (v ImageCopyCaptureSessionV1Error) String() string {
	if str, ok := mapImageCopyCaptureSessionV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("ImageCopyCaptureSessionV1Error(%d)", v)
}

func dispatchImageCopyCaptureSessionV1BufferSize(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureSessionV1Listener).BufferSize
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureSessionV1.BufferSize has nil callback")
	}

	width, err := M.ReadUint()
	if err != nil {
		return err
	}
	height, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "buffer_size", width, height)
	}
	F(O.GetData(), width, height)
	return nil
}

func dispatchImageCopyCaptureSessionV1ShmFormat(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureSessionV1Listener).ShmFormat
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureSessionV1.ShmFormat has nil callback")
	}

	format, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "shm_format", uint32(format))
	}
	F(O.GetData(), wl.ShmFormat(format))
	return nil
}

func dispatchImageCopyCaptureSessionV1DmabufDevice(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureSessionV1Listener).DmabufDevice
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureSessionV1.DmabufDevice has nil callback")
	}

	device, err := M.ReadArray()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "dmabuf_device", device)
	}
	F(O.GetData(), device)
	return nil
}

func dispatchImageCopyCaptureSessionV1DmabufFormat(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureSessionV1Listener).DmabufFormat
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureSessionV1.DmabufFormat has nil callback")
	}

	format, err := M.ReadUint()
	if err != nil {
		return err
	}
	modifiers, err := M.ReadArray()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "dmabuf_format", format, modifiers)
	}
	F(O.GetData(), format, modifiers)
	return nil
}

func dispatchImageCopyCaptureSessionV1Done(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureSessionV1Listener).Done
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureSessionV1.Done has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchImageCopyCaptureSessionV1Stopped(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureSessionV1Listener).Stopped
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureSessionV1.Stopped has nil callback")
	}

	F(O.GetData())
	return nil
}

// # Create a frame
//
// Create a capture frame for this session.
//
// At most one frame object can exist for a given session at any time. If
// a client sends a create_frame request before a previous frame object
// has been destroyed, the duplicate_frame protocol error is raised.
func (S *ImageCopyCaptureSessionV1) CreateFrame() ImageCopyCaptureFrameV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageCopyCaptureFrameV1Interface)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_frame", wl.NewId(R))
	}
	return ImageCopyCaptureFrameV1(R)
}

// # Delete this object
//
// Destroys the session. This request can be sent at any time by the
// client.
//
// This request doesn't affect ext_image_copy_capture_frame_v1 objects created by
// this object.
func (S *ImageCopyCaptureSessionV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Image capture frame
//
// This object represents an image capture frame.
//
// The client should attach a buffer, damage the buffer, and then send a
// capture request.
//
// If the capture is successful, the compositor must send the frame metadata
// (transform, damage, presentation_time in any order) followed by the ready
// event.
//
// If the capture fails, the compositor must send the failed event.
type ImageCopyCaptureFrameV1 wl.Object

type ImageCopyCaptureFrameV1Listener struct {
	// # Buffer transform
	//
	// This event is sent before the ready event and holds the transform that
	// the compositor has applied to the buffer contents.
	Transform func(data any, transform wl.OutputTransform)

	// # Buffer damaged region
	//
	// This event is sent before the ready event. It may be generated multiple
	// times to describe a region.
	//
	// The first captured frame in a session will always carry full damage.
	// Subsequent frames' damaged regions describe which parts of the buffer
	// have changed since the last ready event.
	//
	// These coordinates originate in the upper left corner of the buffer.
	Damage func(data any, x int32, y int32, width int32, height int32)

	// # Presentation time of the frame
	//
	// This event indicates the time at which the frame is presented to the
	// output in system monotonic time. This event is sent before the ready
	// event.
	//
	// The timestamp is expressed as tv_sec_hi, tv_sec_lo, tv_nsec triples,
	// each component being an unsigned 32-bit value. Whole seconds are in
	// tv_sec which is a 64-bit value combined from tv_sec_hi and tv_sec_lo,
	// and the additional fractional part in tv_nsec as nanoseconds. Hence,
	// for valid timestamps tv_nsec must be in [0, 999999999].
	PresentationTime func(data any, tvSecHi uint32, tvSecLo uint32, tvNsec uint32)

	// # Frame is available for reading
	//
	// Called as soon as the frame is copied, indicating it is available
	// for reading.
	//
	// The buffer may be re-used by the client after this event.
	//
	// After receiving this event, the client must destroy the object.
	Ready func(data any)

	// # Capture failed
	//
	// This event indicates that the attempted frame copy has failed.
	//
	// After receiving this event, the client must destroy the object.
	Failed func(data any, reason ImageCopyCaptureFrameV1FailureReason)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ImageCopyCaptureFrameV1Interface = wl.Interface{
	ErrorStr: errorStrImageCopyCaptureFrameV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchImageCopyCaptureFrameV1Transform, dispatchImageCopyCaptureFrameV1Damage, dispatchImageCopyCaptureFrameV1PresentationTime, dispatchImageCopyCaptureFrameV1Ready, dispatchImageCopyCaptureFrameV1Failed},
	NumFd:    []int{0, 0, 0, 0, 0},
	Name:     "ext_image_copy_capture_frame_v1",
}

func errorStrImageCopyCaptureFrameV1(code uint32) string {
	return ImageCopyCaptureFrameV1Error(code).String()
}

// SetListener sets the event listener for the ImageCopyCaptureFrameV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ImageCopyCaptureFrameV1) SetListener(listener ImageCopyCaptureFrameV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

type ImageCopyCaptureFrameV1Error int32

const (
	ImageCopyCaptureFrameV1ErrorNoBuffer            ImageCopyCaptureFrameV1Error = 1 // Capture sent without attach_buffer
	ImageCopyCaptureFrameV1ErrorInvalidBufferDamage ImageCopyCaptureFrameV1Error = 2 // Invalid buffer damage
	ImageCopyCaptureFrameV1ErrorAlreadyCaptured     ImageCopyCaptureFrameV1Error = 3 // Capture request has been sent
)

const strImageCopyCaptureFrameV1Error = "no_bufferinvalid_buffer_damagealready_captured"

var mapImageCopyCaptureFrameV1Error = map[ImageCopyCaptureFrameV1Error]string{1: strImageCopyCaptureFrameV1Error[0:9], 2: strImageCopyCaptureFrameV1Error[9:30], 3: strImageCopyCaptureFrameV1Error[30:46]}

func (v ImageCopyCaptureFrameV1Error) String() string {
	if str, ok := mapImageCopyCaptureFrameV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("ImageCopyCaptureFrameV1Error(%d)", v)
}

type ImageCopyCaptureFrameV1FailureReason int32

const (
	// # Unknown runtime error
	//
	// An unspecified runtime error has occurred. The client may retry.
	ImageCopyCaptureFrameV1FailureReasonUnknown ImageCopyCaptureFrameV1FailureReason = 0
	// # Buffer constraints mismatch
	//
	// The buffer submitted by the client doesn't match the latest session
	// constraints. The client should re-allocate its buffers and retry.
	ImageCopyCaptureFrameV1FailureReasonBufferConstraints ImageCopyCaptureFrameV1FailureReason = 1
	// # Session is no longer available
	//
	// The session has stopped. See ext_image_copy_capture_session_v1.stopped.
	ImageCopyCaptureFrameV1FailureReasonStopped ImageCopyCaptureFrameV1FailureReason = 2
)

const strImageCopyCaptureFrameV1FailureReason = "unknownbuffer_constraintsstopped"

var idxImageCopyCaptureFrameV1FailureReason = [...]uint8{0, 7, 25, 32}

func (v ImageCopyCaptureFrameV1FailureReason) String() string {
	if v < 0 || v >= ImageCopyCaptureFrameV1FailureReason(len(idxImageCopyCaptureFrameV1FailureReason)-1) {
		return fmt.Sprintf("ImageCopyCaptureFrameV1FailureReason(%d)", v)
	}
	return strImageCopyCaptureFrameV1FailureReason[idxImageCopyCaptureFrameV1FailureReason[v]:idxImageCopyCaptureFrameV1FailureReason[v+1]]
}

func dispatchImageCopyCaptureFrameV1Transform(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureFrameV1Listener).Transform
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureFrameV1.Transform has nil callback")
	}

	transform, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "transform", uint32(transform))
	}
	F(O.GetData(), wl.OutputTransform(transform))
	return nil
}

func dispatchImageCopyCaptureFrameV1Damage(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureFrameV1Listener).Damage
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureFrameV1.Damage has nil callback")
	}

	x, err := M.ReadInt()
	if err != nil {
		return err
	}
	y, err := M.ReadInt()
	if err != nil {
		return err
	}
	width, err := M.ReadInt()
	if err != nil {
		return err
	}
	height, err := M.ReadInt()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "damage", x, y, width, height)
	}
	F(O.GetData(), x, y, width, height)
	return nil
}

func dispatchImageCopyCaptureFrameV1PresentationTime(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureFrameV1Listener).PresentationTime
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureFrameV1.PresentationTime has nil callback")
	}

	tvSecHi, err := M.ReadUint()
	if err != nil {
		return err
	}
	tvSecLo, err := M.ReadUint()
	if err != nil {
		return err
	}
	tvNsec, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "presentation_time", tvSecHi, tvSecLo, tvNsec)
	}
	F(O.GetData(), tvSecHi, tvSecLo, tvNsec)
	return nil
}

func dispatchImageCopyCaptureFrameV1Ready(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureFrameV1Listener).Ready
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureFrameV1.Ready has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchImageCopyCaptureFrameV1Failed(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureFrameV1Listener).Failed
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureFrameV1.Failed has nil callback")
	}

	reason, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "failed", uint32(reason))
	}
	F(O.GetData(), ImageCopyCaptureFrameV1FailureReason(reason))
	return nil
}

// # Destroy this object
//
// Destroys the session. This request can be sent at any time by the
// client.
func (S *ImageCopyCaptureFrameV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Attach buffer to session
//
// Attach a buffer to the session.
//
// The wl_buffer.release request is unused.
//
// The new buffer replaces any previously attached buffer.
//
// This request must not be sent after capture, or else the
// already_captured protocol error is raised.
func (S *ImageCopyCaptureFrameV1) AttachBuffer(buffer wl.Buffer) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(buffer), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "attach_buffer", wl.Object(buffer))
	}
}

// # Damage buffer
//
// Apply damage to the buffer which is to be captured next. This request
// may be sent multiple times to describe a region.
//
// The client indicates the accumulated damage since this wl_buffer was
// last captured. During capture, the compositor will update the buffer
// with at least the union of the region passed by the client and the
// region advertised by ext_image_copy_capture_frame_v1.damage.
//
// When a wl_buffer is captured for the first time, or when the client
// doesn't track damage, the client must damage the whole buffer.
//
// This is for optimisation purposes. The compositor may use this
// information to reduce copying.
//
// These coordinates originate from the upper left corner of the buffer.
//
// If x or y are strictly negative, or if width or height are negative or
// zero, the invalid_buffer_damage protocol error is raised.
//
// This request must not be sent after capture, or else the
// already_captured protocol error is raised.
func (S *ImageCopyCaptureFrameV1) DamageBuffer(x int32, y int32, width int32, height int32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteInt(x)
	M.WriteInt(y)
	M.WriteInt(width)
	M.WriteInt(height)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "damage_buffer", x, y, width, height)
	}
}

// # Capture a frame
//
// Capture a frame.
//
// Unless this is the first successful captured frame performed in this
// session, the compositor may wait an indefinite amount of time for the
// source content to change before performing the copy.
//
// This request may only be sent once, or else the already_captured
// protocol error is raised. A buffer must be attached before this request
// is sent, or else the no_buffer protocol error is raised.
func (S *ImageCopyCaptureFrameV1) Capture() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "capture")
	}
}

// # Cursor capture session
//
// This object represents a cursor capture session. It extends the base
// capture session with cursor-specific metadata.
type ImageCopyCaptureCursorSessionV1 wl.Object

type ImageCopyCaptureCursorSessionV1Listener struct {
	// # Cursor entered captured area
	//
	// Sent when a cursor enters the captured area. It shall be generated
	// before the "position" and "hotspot" events when and only when a cursor
	// enters the area.
	//
	// The cursor enters the captured area when the cursor image intersects
	// with the captured area. Note, this is different from e.g.
	// wl_pointer.enter.
	Enter func(data any)

	// # Cursor left captured area
	//
	// Sent when a cursor leaves the captured area. No "position" or "hotspot"
	// event is generated for the cursor until the cursor enters the captured
	// area again.
	Leave func(data any)

	// # Position changed
	//
	// Cursors outside the image capture source do not get captured and no
	// event will be generated for them.
	//
	// The given position is the position of the cursor's hotspot and it is
	// relative to the main buffer's top left corner in transformed buffer
	// pixel coordinates. The coordinates may be negative or greater than the
	// main buffer size.
	Position func(data any, x int32, y int32)

	// # Hotspot changed
	//
	// The hotspot describes the offset between the cursor image and the
	// position of the input device.
	//
	// The given coordinates are the hotspot's offset from the origin in
	// buffer coordinates.
	//
	// Clients should not apply the hotspot immediately: the hotspot becomes
	// effective when the next ext_image_copy_capture_frame_v1.ready event is received.
	//
	// Compositors may delay this event until the client captures a new frame.
	Hotspot func(data any, x int32, y int32)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ImageCopyCaptureCursorSessionV1Interface = wl.Interface{
	ErrorStr: errorStrImageCopyCaptureCursorSessionV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchImageCopyCaptureCursorSessionV1Enter, dispatchImageCopyCaptureCursorSessionV1Leave, dispatchImageCopyCaptureCursorSessionV1Position, dispatchImageCopyCaptureCursorSessionV1Hotspot},
	NumFd:    []int{0, 0, 0, 0},
	Name:     "ext_image_copy_capture_cursor_session_v1",
}

func errorStrImageCopyCaptureCursorSessionV1(code uint32) string {
	return ImageCopyCaptureCursorSessionV1Error(code).String()
}

// SetListener sets the event listener for the ImageCopyCaptureCursorSessionV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ImageCopyCaptureCursorSessionV1) SetListener(listener ImageCopyCaptureCursorSessionV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

type ImageCopyCaptureCursorSessionV1Error int32

const (
	ImageCopyCaptureCursorSessionV1ErrorDuplicateSession ImageCopyCaptureCursorSessionV1Error = 1 // get_captuerer_session sent twice
)

const strImageCopyCaptureCursorSessionV1Error = "duplicate_session"

var mapImageCopyCaptureCursorSessionV1Error = map[ImageCopyCaptureCursorSessionV1Error]string{1: strImageCopyCaptureCursorSessionV1Error[0:17]}

func (v ImageCopyCaptureCursorSessionV1Error) String() string {
	if str, ok := mapImageCopyCaptureCursorSessionV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("ImageCopyCaptureCursorSessionV1Error(%d)", v)
}

func dispatchImageCopyCaptureCursorSessionV1Enter(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureCursorSessionV1Listener).Enter
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureCursorSessionV1.Enter has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchImageCopyCaptureCursorSessionV1Leave(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureCursorSessionV1Listener).Leave
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureCursorSessionV1.Leave has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchImageCopyCaptureCursorSessionV1Position(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureCursorSessionV1Listener).Position
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureCursorSessionV1.Position has nil callback")
	}

	x, err := M.ReadInt()
	if err != nil {
		return err
	}
	y, err := M.ReadInt()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "position", x, y)
	}
	F(O.GetData(), x, y)
	return nil
}

func dispatchImageCopyCaptureCursorSessionV1Hotspot(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ImageCopyCaptureCursorSessionV1Listener).Hotspot
	if F == nil {
		return fmt.Errorf("ImageCopyCaptureCursorSessionV1.Hotspot has nil callback")
	}

	x, err := M.ReadInt()
	if err != nil {
		return err
	}
	y, err := M.ReadInt()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "hotspot", x, y)
	}
	F(O.GetData(), x, y)
	return nil
}

// # Delete this object
//
// Destroys the session. This request can be sent at any time by the
// client.
//
// This request doesn't affect ext_image_copy_capture_frame_v1 objects created by
// this object.
func (S *ImageCopyCaptureCursorSessionV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Get image copy captuerer session
//
// Gets the image copy capture session for this cursor session.
//
// The session will produce frames of the cursor image. The compositor may
// pause the session when the cursor leaves the captured area.
//
// This request must not be sent more than once, or else the
// duplicate_session protocol error is raised.
func (S *ImageCopyCaptureCursorSessionV1) GetCaptureSession() ImageCopyCaptureSessionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageCopyCaptureSessionV1Interface)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_capture_session", wl.NewId(R))
	}
	return ImageCopyCaptureSessionV1(R)
}
