// Copyright 2016 The Chromium Authors.
// Copyright 2017 Intel Corporation
// Copyright 2018 Collabora, Ltd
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
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL
// THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
// FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER
// DEALINGS IN THE SOFTWARE.

package zwp

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Protocol for providing explicit synchronization
//
// This global is a factory interface, allowing clients to request
// explicit synchronization for buffers on a per-surface basis.
//
// See zwp_linux_surface_synchronization_v1 for more information.
//
// This interface is derived from Chromium's
// zcr_linux_explicit_synchronization_v1.
//
// Note: this protocol is superseded by linux-drm-syncobj.
//
// Warning! The protocol described in this file is experimental and
// backward incompatible changes may be made. Backward compatible changes
// may be added together with the corresponding interface version bump.
// Backward incompatible changes are done by bumping the version number in
// the protocol and interface names and resetting the interface version.
// Once the protocol is to be declared stable, the 'z' prefix and the
// version number in the protocol and interface names are removed and the
// interface version number is reset.
type LinuxExplicitSynchronizationV1 wl.Object

// Note: Do not modify this variable.
var LinuxExplicitSynchronizationV1Interface = wl.Interface{
	ErrorStr: errorStrLinuxExplicitSynchronizationV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_linux_explicit_synchronization_v1",
}

func errorStrLinuxExplicitSynchronizationV1(code uint32) string {
	return LinuxExplicitSynchronizationV1Error(code).String()
}

type LinuxExplicitSynchronizationV1Error int32

const (
	LinuxExplicitSynchronizationV1ErrorSynchronizationExists LinuxExplicitSynchronizationV1Error = 0 // The surface already has a synchronization object associated
)

const strLinuxExplicitSynchronizationV1Error = "synchronization_exists"

var idxLinuxExplicitSynchronizationV1Error = [...]uint8{0, 22}

func (v LinuxExplicitSynchronizationV1Error) String() string {
	if v < 0 || v >= LinuxExplicitSynchronizationV1Error(len(idxLinuxExplicitSynchronizationV1Error)-1) {
		return fmt.Sprintf("LinuxExplicitSynchronizationV1Error(%d)", v)
	}
	return strLinuxExplicitSynchronizationV1Error[idxLinuxExplicitSynchronizationV1Error[v]:idxLinuxExplicitSynchronizationV1Error[v+1]]
}

// # Destroy explicit synchronization factory object
//
// Destroy this explicit synchronization factory object. Other objects,
// including zwp_linux_surface_synchronization_v1 objects created by this
// factory, shall not be affected by this request.
func (S *LinuxExplicitSynchronizationV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Extend surface interface for explicit synchronization
//
// Instantiate an interface extension for the given wl_surface to provide
// explicit synchronization.
//
// If the given wl_surface already has an explicit synchronization object
// associated, the synchronization_exists protocol error is raised.
//
// Graphics APIs, like EGL or Vulkan, that manage the buffer queue and
// commits of a wl_surface themselves, are likely to be using this
// extension internally. If a client is using such an API for a
// wl_surface, it should not directly use this extension on that surface,
// to avoid raising a synchronization_exists protocol error.
func (S *LinuxExplicitSynchronizationV1) GetSynchronization(surface wl.Surface) LinuxSurfaceSynchronizationV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &LinuxSurfaceSynchronizationV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_synchronization", wl.NewId(R), wl.Object(surface))
	}
	return LinuxSurfaceSynchronizationV1(R)
}

// # Per-surface explicit synchronization support
//
// This object implements per-surface explicit synchronization.
//
// Synchronization refers to co-ordination of pipelined operations performed
// on buffers. Most GPU clients will schedule an asynchronous operation to
// render to the buffer, then immediately send the buffer to the compositor
// to be attached to a surface.
//
// In implicit synchronization, ensuring that the rendering operation is
// complete before the compositor displays the buffer is an implementation
// detail handled by either the kernel or userspace graphics driver.
//
// By contrast, in explicit synchronization, dma_fence objects mark when the
// asynchronous operations are complete. When submitting a buffer, the
// client provides an acquire fence which will be waited on before the
// compositor accesses the buffer. The Wayland server, through a
// zwp_linux_buffer_release_v1 object, will inform the client with an event
// which may be accompanied by a release fence, when the compositor will no
// longer access the buffer contents due to the specific commit that
// requested the release event.
//
// Each surface can be associated with only one object of this interface at
// any time.
//
// In version 1 of this interface, explicit synchronization is only
// guaranteed to be supported for buffers created with any version of the
// wp_linux_dmabuf buffer factory. Version 2 additionally guarantees
// explicit synchronization support for opaque EGL buffers, which is a type
// of platform specific buffers described in the EGL_WL_bind_wayland_display
// extension. Compositors are free to support explicit synchronization for
// additional buffer types.
type LinuxSurfaceSynchronizationV1 wl.Object

// Note: Do not modify this variable.
var LinuxSurfaceSynchronizationV1Interface = wl.Interface{
	ErrorStr: errorStrLinuxSurfaceSynchronizationV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_linux_surface_synchronization_v1",
}

func errorStrLinuxSurfaceSynchronizationV1(code uint32) string {
	return LinuxSurfaceSynchronizationV1Error(code).String()
}

type LinuxSurfaceSynchronizationV1Error int32

const (
	LinuxSurfaceSynchronizationV1ErrorInvalidFence      LinuxSurfaceSynchronizationV1Error = 0 // The fence specified by the client could not be imported
	LinuxSurfaceSynchronizationV1ErrorDuplicateFence    LinuxSurfaceSynchronizationV1Error = 1 // Multiple fences added for a single surface commit
	LinuxSurfaceSynchronizationV1ErrorDuplicateRelease  LinuxSurfaceSynchronizationV1Error = 2 // Multiple releases added for a single surface commit
	LinuxSurfaceSynchronizationV1ErrorNoSurface         LinuxSurfaceSynchronizationV1Error = 3 // The associated wl_surface was destroyed
	LinuxSurfaceSynchronizationV1ErrorUnsupportedBuffer LinuxSurfaceSynchronizationV1Error = 4 // The buffer does not support explicit synchronization
	LinuxSurfaceSynchronizationV1ErrorNoBuffer          LinuxSurfaceSynchronizationV1Error = 5 // No buffer was attached
)

const strLinuxSurfaceSynchronizationV1Error = "invalid_fenceduplicate_fenceduplicate_releaseno_surfaceunsupported_bufferno_buffer"

var idxLinuxSurfaceSynchronizationV1Error = [...]uint8{0, 13, 28, 45, 55, 73, 82}

func (v LinuxSurfaceSynchronizationV1Error) String() string {
	if v < 0 || v >= LinuxSurfaceSynchronizationV1Error(len(idxLinuxSurfaceSynchronizationV1Error)-1) {
		return fmt.Sprintf("LinuxSurfaceSynchronizationV1Error(%d)", v)
	}
	return strLinuxSurfaceSynchronizationV1Error[idxLinuxSurfaceSynchronizationV1Error[v]:idxLinuxSurfaceSynchronizationV1Error[v+1]]
}

// # Destroy synchronization object
//
// Destroy this explicit synchronization object.
//
// Any fence set by this object with set_acquire_fence since the last
// commit will be discarded by the server. Any fences set by this object
// before the last commit are not affected.
//
// zwp_linux_buffer_release_v1 objects created by this object are not
// affected by this request.
func (S *LinuxSurfaceSynchronizationV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set the acquire fence
//
// Set the acquire fence that must be signaled before the compositor
// may sample from the buffer attached with wl_surface.attach. The fence
// is a dma_fence kernel object.
//
// The acquire fence is double-buffered state, and will be applied on the
// next wl_surface.commit request for the associated surface. Thus, it
// applies only to the buffer that is attached to the surface at commit
// time.
//
// If the provided fd is not a valid dma_fence fd, then an INVALID_FENCE
// error is raised.
//
// If a fence has already been attached during the same commit cycle, a
// DUPLICATE_FENCE error is raised.
//
// If the associated wl_surface was destroyed, a NO_SURFACE error is
// raised.
//
// If at surface commit time the attached buffer does not support explicit
// synchronization, an UNSUPPORTED_BUFFER error is raised.
//
// If at surface commit time there is no buffer attached, a NO_BUFFER
// error is raised.
func (S *LinuxSurfaceSynchronizationV1) SetAcquireFence(fd int) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(1)
	M.WriteFd(fd)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_acquire_fence", fd)
	}
}

// # Release fence for last-attached buffer
//
// Create a listener for the release of the buffer attached by the
// client with wl_surface.attach. See zwp_linux_buffer_release_v1
// documentation for more information.
//
// The release object is double-buffered state, and will be associated
// with the buffer that is attached to the surface at wl_surface.commit
// time.
//
// If a zwp_linux_buffer_release_v1 object has already been requested for
// the surface in the same commit cycle, a DUPLICATE_RELEASE error is
// raised.
//
// If the associated wl_surface was destroyed, a NO_SURFACE error
// is raised.
//
// If at surface commit time there is no buffer attached, a NO_BUFFER
// error is raised.
func (S *LinuxSurfaceSynchronizationV1) GetRelease() LinuxBufferReleaseV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &LinuxBufferReleaseV1Interface)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_release", wl.NewId(R))
	}
	return LinuxBufferReleaseV1(R)
}

// # Buffer release explicit synchronization
//
// This object is instantiated in response to a
// zwp_linux_surface_synchronization_v1.get_release request.
//
// It provides an alternative to wl_buffer.release events, providing a
// unique release from a single wl_surface.commit request. The release event
// also supports explicit synchronization, providing a fence FD for the
// client to synchronize against.
//
// Exactly one event, either a fenced_release or an immediate_release, will
// be emitted for the wl_surface.commit request. The compositor can choose
// release by release which event it uses.
//
// This event does not replace wl_buffer.release events; servers are still
// required to send those events.
//
// Once a buffer release object has delivered a 'fenced_release' or an
// 'immediate_release' event it is automatically destroyed.
type LinuxBufferReleaseV1 wl.Object

type LinuxBufferReleaseV1Listener struct {
	// # Release buffer with fence
	//
	// Sent when the compositor has finalised its usage of the associated
	// buffer for the relevant commit, providing a dma_fence which will be
	// signaled when all operations by the compositor on that buffer for that
	// commit have finished.
	//
	// Once the fence has signaled, and assuming the associated buffer is not
	// pending release from other wl_surface.commit requests, no additional
	// explicit or implicit synchronization is required to safely reuse or
	// destroy the buffer.
	//
	// This event destroys the zwp_linux_buffer_release_v1 object.
	FencedRelease func(data any, self LinuxBufferReleaseV1, fence int) error

	// # Release buffer immediately
	//
	// Sent when the compositor has finalised its usage of the associated
	// buffer for the relevant commit, and either performed no operations
	// using it, or has a guarantee that all its operations on that buffer for
	// that commit have finished.
	//
	// Once this event is received, and assuming the associated buffer is not
	// pending release from other wl_surface.commit requests, no additional
	// explicit or implicit synchronization is required to safely reuse or
	// destroy the buffer.
	//
	// This event destroys the zwp_linux_buffer_release_v1 object.
	ImmediateRelease func(data any, self LinuxBufferReleaseV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var LinuxBufferReleaseV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchLinuxBufferReleaseV1FencedRelease, dispatchLinuxBufferReleaseV1ImmediateRelease},
	NumFd:    []int{1, 0},
	Name:     "zwp_linux_buffer_release_v1",
}

// Destroy renders the LinuxBufferReleaseV1 inert and prepares to recycle its ID.
func (o *LinuxBufferReleaseV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

// SetListener sets the event listener for the LinuxBufferReleaseV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *LinuxBufferReleaseV1) SetListener(listener LinuxBufferReleaseV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchLinuxBufferReleaseV1FencedRelease(O wl.Object, M wl.Message) error {
	fence := M.ReadFd()

	L, K := O.GetListener().(LinuxBufferReleaseV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "fenced_release", fence)
		return nil
	}

	F := L.FencedRelease
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "fenced_release", fence)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LinuxBufferReleaseV1(O), fence)
	}
	O.Destroy()

	return R
}

func dispatchLinuxBufferReleaseV1ImmediateRelease(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(LinuxBufferReleaseV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "immediate_release")
		return nil
	}

	F := L.ImmediateRelease
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "immediate_release")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LinuxBufferReleaseV1(O))
	}
	O.Destroy()

	return R
}
