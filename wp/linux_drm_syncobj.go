// Copyright 2016 The Chromium Authors.
// Copyright 2017 Intel Corporation
// Copyright 2018 Collabora, Ltd
// Copyright 2021 Simon Ser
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

package wp

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Global for providing explicit synchronization
//
// This global is a factory interface, allowing clients to request
// explicit synchronization for buffers on a per-surface basis.
//
// See wp_linux_drm_syncobj_surface_v1 for more information.
type LinuxDrmSyncobjManagerV1 wl.Object

// Note: Do not modify this variable.
var LinuxDrmSyncobjManagerV1Interface = wl.Interface{
	ErrorStr: errorStrLinuxDrmSyncobjManagerV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_linux_drm_syncobj_manager_v1",
}

func errorStrLinuxDrmSyncobjManagerV1(code uint32) string {
	return LinuxDrmSyncobjManagerV1Error(code).String()
}

type LinuxDrmSyncobjManagerV1Error int32

const (
	LinuxDrmSyncobjManagerV1ErrorSurfaceExists   LinuxDrmSyncobjManagerV1Error = 0 // The surface already has a synchronization object associated
	LinuxDrmSyncobjManagerV1ErrorInvalidTimeline LinuxDrmSyncobjManagerV1Error = 1 // The timeline object could not be imported
)

const strLinuxDrmSyncobjManagerV1Error = "surface_existsinvalid_timeline"

var idxLinuxDrmSyncobjManagerV1Error = [...]uint8{0, 14, 30}

func (v LinuxDrmSyncobjManagerV1Error) String() string {
	if v < 0 || v >= LinuxDrmSyncobjManagerV1Error(len(idxLinuxDrmSyncobjManagerV1Error)-1) {
		return fmt.Sprintf("LinuxDrmSyncobjManagerV1Error(%d)", v)
	}
	return strLinuxDrmSyncobjManagerV1Error[idxLinuxDrmSyncobjManagerV1Error[v]:idxLinuxDrmSyncobjManagerV1Error[v+1]]
}

// # Destroy explicit synchronization factory object
//
// Destroy this explicit synchronization factory object. Other objects
// shall not be affected by this request.
func (S *LinuxDrmSyncobjManagerV1) Destroy() {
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
// associated, the surface_exists protocol error is raised.
//
// Graphics APIs, like EGL or Vulkan, that manage the buffer queue and
// commits of a wl_surface themselves, are likely to be using this
// extension internally. If a client is using such an API for a
// wl_surface, it should not directly use this extension on that surface,
// to avoid raising a surface_exists protocol error.
func (S *LinuxDrmSyncobjManagerV1) GetSurface(surface wl.Surface) LinuxDrmSyncobjSurfaceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &LinuxDrmSyncobjSurfaceV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_surface", wl.NewId(R), wl.Object(surface))
	}
	return LinuxDrmSyncobjSurfaceV1(R)
}

// # Import a DRM syncobj timeline
//
// Import a DRM synchronization object timeline.
//
// If the FD cannot be imported, the invalid_timeline error is raised.
func (S *LinuxDrmSyncobjManagerV1) ImportTimeline(fd int) LinuxDrmSyncobjTimelineV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(1)
	R := M.WriteNewIdStatic(*O, &LinuxDrmSyncobjTimelineV1Interface)
	M.WriteFd(fd)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "import_timeline", wl.NewId(R), fd)
	}
	return LinuxDrmSyncobjTimelineV1(R)
}

// # Synchronization object timeline
//
// This object represents an explicit synchronization object timeline
// imported by the client to the compositor.
type LinuxDrmSyncobjTimelineV1 wl.Object

// Note: Do not modify this variable.
var LinuxDrmSyncobjTimelineV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_linux_drm_syncobj_timeline_v1",
}

// # Destroy the timeline
//
// Destroy the synchronization object timeline. Other objects are not
// affected by this request, in particular timeline points set by
// set_acquire_point and set_release_point are not unset.
func (S *LinuxDrmSyncobjTimelineV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Per-surface explicit synchronization
//
// This object is an add-on interface for wl_surface to enable explicit
// synchronization.
//
// Each surface can be associated with only one object of this interface at
// any time.
//
// Explicit synchronization is guaranteed to be supported for buffers
// created with any version of the linux-dmabuf protocol. Compositors are
// free to support explicit synchronization for additional buffer types.
// If at surface commit time the attached buffer does not support explicit
// synchronization, an unsupported_buffer error is raised.
//
// As long as the wp_linux_drm_syncobj_surface_v1 object is alive, the
// compositor may ignore implicit synchronization for buffers attached and
// committed to the wl_surface. The delivery of wl_buffer.release events
// for buffers attached to the surface becomes undefined.
//
// Clients must set both acquire and release points if and only if a
// non-null buffer is attached in the same surface commit. See the
// no_buffer, no_acquire_point and no_release_point protocol errors.
//
// If at surface commit time the acquire and release DRM syncobj timelines
// are identical, the acquire point value must be strictly less than the
// release point value, or else the conflicting_points protocol error is
// raised.
type LinuxDrmSyncobjSurfaceV1 wl.Object

// Note: Do not modify this variable.
var LinuxDrmSyncobjSurfaceV1Interface = wl.Interface{
	ErrorStr: errorStrLinuxDrmSyncobjSurfaceV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_linux_drm_syncobj_surface_v1",
}

func errorStrLinuxDrmSyncobjSurfaceV1(code uint32) string {
	return LinuxDrmSyncobjSurfaceV1Error(code).String()
}

type LinuxDrmSyncobjSurfaceV1Error int32

const (
	LinuxDrmSyncobjSurfaceV1ErrorNoSurface         LinuxDrmSyncobjSurfaceV1Error = 1 // The associated wl_surface was destroyed
	LinuxDrmSyncobjSurfaceV1ErrorUnsupportedBuffer LinuxDrmSyncobjSurfaceV1Error = 2 // The buffer does not support explicit synchronization
	LinuxDrmSyncobjSurfaceV1ErrorNoBuffer          LinuxDrmSyncobjSurfaceV1Error = 3 // No buffer was attached
	LinuxDrmSyncobjSurfaceV1ErrorNoAcquirePoint    LinuxDrmSyncobjSurfaceV1Error = 4 // No acquire timeline point was set
	LinuxDrmSyncobjSurfaceV1ErrorNoReleasePoint    LinuxDrmSyncobjSurfaceV1Error = 5 // No release timeline point was set
	LinuxDrmSyncobjSurfaceV1ErrorConflictingPoints LinuxDrmSyncobjSurfaceV1Error = 6 // Acquire and release timeline points are in conflict
)

const strLinuxDrmSyncobjSurfaceV1Error = "no_surfaceunsupported_bufferno_bufferno_acquire_pointno_release_pointconflicting_points"

var mapLinuxDrmSyncobjSurfaceV1Error = map[LinuxDrmSyncobjSurfaceV1Error]string{1: strLinuxDrmSyncobjSurfaceV1Error[0:10], 2: strLinuxDrmSyncobjSurfaceV1Error[10:28], 3: strLinuxDrmSyncobjSurfaceV1Error[28:37], 4: strLinuxDrmSyncobjSurfaceV1Error[37:53], 5: strLinuxDrmSyncobjSurfaceV1Error[53:69], 6: strLinuxDrmSyncobjSurfaceV1Error[69:87]}

func (v LinuxDrmSyncobjSurfaceV1Error) String() string {
	if str, ok := mapLinuxDrmSyncobjSurfaceV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("LinuxDrmSyncobjSurfaceV1Error(%d)", v)
}

// # Destroy the surface synchronization object
//
// Destroy this surface synchronization object.
//
// Any timeline point set by this object with set_acquire_point or
// set_release_point since the last commit may be discarded by the
// compositor. Any timeline point set by this object before the last
// commit will not be affected.
func (S *LinuxDrmSyncobjSurfaceV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set the acquire timeline point
//
// Set the timeline point that must be signalled before the compositor may
// sample from the buffer attached with wl_surface.attach.
//
// The 64-bit unsigned value combined from point_hi and point_lo is the
// point value.
//
// The acquire point is double-buffered state, and will be applied on the
// next wl_surface.commit request for the associated surface. Thus, it
// applies only to the buffer that is attached to the surface at commit
// time.
//
// If an acquire point has already been attached during the same commit
// cycle, the new point replaces the old one.
//
// If the associated wl_surface was destroyed, a no_surface error is
// raised.
//
// If at surface commit time there is a pending acquire timeline point set
// but no pending buffer attached, a no_buffer error is raised. If at
// surface commit time there is a pending buffer attached but no pending
// acquire timeline point set, the no_acquire_point protocol error is
// raised.
func (S *LinuxDrmSyncobjSurfaceV1) SetAcquirePoint(timeline LinuxDrmSyncobjTimelineV1, pointHi uint32, pointLo uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(timeline), false)
	M.WriteUint(pointHi)
	M.WriteUint(pointLo)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_acquire_point", wl.Object(timeline), pointHi, pointLo)
	}
}

// # Set the release timeline point
//
// Set the timeline point that must be signalled by the compositor when it
// has finished its usage of the buffer attached with wl_surface.attach
// for the relevant commit.
//
// Once the timeline point is signaled, and assuming the associated buffer
// is not pending release from other wl_surface.commit requests, no
// additional explicit or implicit synchronization with the compositor is
// required to safely re-use the buffer.
//
// Note that clients cannot rely on the release point being always
// signaled after the acquire point: compositors may release buffers
// without ever reading from them. In addition, the compositor may use
// different presentation paths for different commits, which may have
// different release behavior. As a result, the compositor may signal the
// release points in a different order than the client committed them.
//
// Because signaling a timeline point also signals every previous point,
// it is generally not safe to use the same timeline object for the
// release points of multiple buffers. The out-of-order signaling
// described above may lead to a release point being signaled before the
// compositor has finished reading. To avoid this, it is strongly
// recommended that each buffer should use a separate timeline for its
// release points.
//
// The 64-bit unsigned value combined from point_hi and point_lo is the
// point value.
//
// The release point is double-buffered state, and will be applied on the
// next wl_surface.commit request for the associated surface. Thus, it
// applies only to the buffer that is attached to the surface at commit
// time.
//
// If a release point has already been attached during the same commit
// cycle, the new point replaces the old one.
//
// If the associated wl_surface was destroyed, a no_surface error is
// raised.
//
// If at surface commit time there is a pending release timeline point set
// but no pending buffer attached, a no_buffer error is raised. If at
// surface commit time there is a pending buffer attached but no pending
// release timeline point set, the no_release_point protocol error is
// raised.
func (S *LinuxDrmSyncobjSurfaceV1) SetReleasePoint(timeline LinuxDrmSyncobjTimelineV1, pointHi uint32, pointLo uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(timeline), false)
	M.WriteUint(pointHi)
	M.WriteUint(pointLo)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_release_point", wl.Object(timeline), pointHi, pointLo)
	}
}
