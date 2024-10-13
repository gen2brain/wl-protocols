// Copyright © 2023 Valve Corporation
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

// # Commit timing
//
// When a compositor latches on to new content updates it will check for
// any number of requirements of the available content updates (such as
// fences of all buffers being signalled) to consider the update ready.
//
// This protocol provides a method for adding a time constraint to surface
// content. This constraint indicates to the compositor that a content
// update should be presented as closely as possible to, but not before,
// a specified time.
//
// This protocol does not change the Wayland property that content
// updates are applied in the order they are received, even when some
// content updates contain timestamps and others do not.
//
// To provide timestamps, this global factory interface must be used to
// acquire a wp_commit_timing_v1 object for a surface, which may then be
// used to provide timestamp information for commits.
//
// Warning! The protocol described in this file is currently in the testing
// phase. Backward compatible changes may be added together with the
// corresponding interface version bump. Backward incompatible changes can
// only be done by creating a new major version of the extension.
type CommitTimingManagerV1 wl.Object

// Note: Do not modify this variable.
var CommitTimingManagerV1Interface = wl.Interface{
	ErrorStr: errorStrCommitTimingManagerV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_commit_timing_manager_v1",
}

func errorStrCommitTimingManagerV1(code uint32) string {
	return CommitTimingManagerV1Error(code).String()
}

type CommitTimingManagerV1Error int32

const (
	CommitTimingManagerV1ErrorCommitTimerExists CommitTimingManagerV1Error = 0 // Commit timer already exists for surface
)

const strCommitTimingManagerV1Error = "commit_timer_exists"

var idxCommitTimingManagerV1Error = [...]uint8{0, 19}

func (v CommitTimingManagerV1Error) String() string {
	if v < 0 || v >= CommitTimingManagerV1Error(len(idxCommitTimingManagerV1Error)-1) {
		return fmt.Sprintf("CommitTimingManagerV1Error(%d)", v)
	}
	return strCommitTimingManagerV1Error[idxCommitTimingManagerV1Error[v]:idxCommitTimingManagerV1Error[v+1]]
}

// # Unbind from the commit timing interface
//
// Informs the server that the client will no longer be using
// this protocol object. Existing objects created by this object
// are not affected.
func (S *CommitTimingManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Request commit timer interface for surface
//
// Establish a timing controller for a surface.
//
// Only one commit timer can be created for a surface, or a
// commit_timer_exists protocol error will be generated.
func (S *CommitTimingManagerV1) GetTimer(surface wl.Surface) CommitTimerV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &CommitTimerV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_timer", wl.NewId(R), wl.Object(surface))
	}
	return CommitTimerV1(R)
}

// # Surface commit timer
//
// An object to set a time constraint for a content update on a surface.
type CommitTimerV1 wl.Object

// Note: Do not modify this variable.
var CommitTimerV1Interface = wl.Interface{
	ErrorStr: errorStrCommitTimerV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_commit_timer_v1",
}

func errorStrCommitTimerV1(code uint32) string {
	return CommitTimerV1Error(code).String()
}

type CommitTimerV1Error int32

const (
	CommitTimerV1ErrorInvalidTimestamp CommitTimerV1Error = 0 // Timestamp contains an invalid value
	CommitTimerV1ErrorTimestampExists  CommitTimerV1Error = 1 // Timestamp exists
	CommitTimerV1ErrorSurfaceDestroyed CommitTimerV1Error = 2 // The associated surface no longer exists
)

const strCommitTimerV1Error = "invalid_timestamptimestamp_existssurface_destroyed"

var idxCommitTimerV1Error = [...]uint8{0, 17, 33, 50}

func (v CommitTimerV1Error) String() string {
	if v < 0 || v >= CommitTimerV1Error(len(idxCommitTimerV1Error)-1) {
		return fmt.Sprintf("CommitTimerV1Error(%d)", v)
	}
	return strCommitTimerV1Error[idxCommitTimerV1Error[v]:idxCommitTimerV1Error[v+1]]
}

// # Specify time the following commit takes effect
//
// Provide a timing constraint for a surface content update.
//
// A set_timestamp request may be made before a wl_surface.commit to
// tell the compositor that the content is intended to be presented
// as closely as possible to, but not before, the specified time.
// The time is in the domain of the compositor's presentation clock.
//
// An invalid_timestamp error will be generated for invalid tv_nsec.
//
// If a timestamp already exists on the surface, a timestamp_exists
// error is generated.
//
// Requesting set_timestamp after the commit_timer object's surface is
// destroyed will generate a "surface_destroyed" error.
func (S *CommitTimerV1) SetTimestamp(tvSecHi uint32, tvSecLo uint32, tvNsec uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(tvSecHi)
	M.WriteUint(tvSecLo)
	M.WriteUint(tvNsec)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_timestamp", tvSecHi, tvSecLo, tvNsec)
	}
}

// # Destroy the timer
//
// Informs the server that the client will no longer be using
// this protocol object.
//
// Existing timing constraints are not affected by the destruction.
func (S *CommitTimerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
