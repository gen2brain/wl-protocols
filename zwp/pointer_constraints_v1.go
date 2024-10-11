// Copyright © 2014      Jonas Ådahl
// Copyright © 2015      Red Hat Inc.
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

// # Constrain the movement of a pointer
//
// The global interface exposing pointer constraining functionality. It
// exposes two requests: lock_pointer for locking the pointer to its
// position, and confine_pointer for locking the pointer to a region.
//
// The lock_pointer and confine_pointer requests create the objects
// wp_locked_pointer and wp_confined_pointer respectively, and the client can
// use these objects to interact with the lock.
//
// For any surface, only one lock or confinement may be active across all
// wl_pointer objects of the same seat. If a lock or confinement is requested
// when another lock or confinement is active or requested on the same surface
// and with any of the wl_pointer objects of the same seat, an
// 'already_constrained' error will be raised.
type PointerConstraintsV1 wl.Object

// Note: Do not modify this variable.
var PointerConstraintsV1Interface = wl.Interface{
	ErrorStr: errorStrPointerConstraintsV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_pointer_constraints_v1",
}

func errorStrPointerConstraintsV1(code uint32) string {
	return PointerConstraintsV1Error(code).String()
}

// # wp_pointer_constraints error values
//
// These errors can be emitted in response to wp_pointer_constraints
// requests.
type PointerConstraintsV1Error int32

const (
	PointerConstraintsV1ErrorAlreadyConstrained PointerConstraintsV1Error = 1 // Pointer constraint already requested on that surface
)

const strPointerConstraintsV1Error = "already_constrained"

var mapPointerConstraintsV1Error = map[PointerConstraintsV1Error]string{1: strPointerConstraintsV1Error[0:19]}

func (v PointerConstraintsV1Error) String() string {
	if str, ok := mapPointerConstraintsV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("PointerConstraintsV1Error(%d)", v)
}

// # Constraint lifetime
//
// These values represent different lifetime semantics. They are passed
// as arguments to the factory requests to specify how the constraint
// lifetimes should be managed.
type PointerConstraintsV1Lifetime int32

const (
	// # The pointer constraint is defunct once deactivated
	//
	// A oneshot pointer constraint will never reactivate once it has been
	// deactivated. See the corresponding deactivation event
	// (wp_locked_pointer.unlocked and wp_confined_pointer.unconfined) for
	// details.
	PointerConstraintsV1LifetimeOneshot PointerConstraintsV1Lifetime = 1
	// # The pointer constraint may reactivate
	//
	// A persistent pointer constraint may again reactivate once it has
	// been deactivated. See the corresponding deactivation event
	// (wp_locked_pointer.unlocked and wp_confined_pointer.unconfined) for
	// details.
	PointerConstraintsV1LifetimePersistent PointerConstraintsV1Lifetime = 2
)

const strPointerConstraintsV1Lifetime = "oneshotpersistent"

var mapPointerConstraintsV1Lifetime = map[PointerConstraintsV1Lifetime]string{1: strPointerConstraintsV1Lifetime[0:7], 2: strPointerConstraintsV1Lifetime[7:17]}

func (v PointerConstraintsV1Lifetime) String() string {
	if str, ok := mapPointerConstraintsV1Lifetime[v]; ok {
		return str
	}
	return fmt.Sprintf("PointerConstraintsV1Lifetime(%d)", v)
}

// # Destroy the pointer constraints manager object
//
// Used by the client to notify the server that it will no longer use this
// pointer constraints object.
func (S *PointerConstraintsV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Lock pointer to a position
//
// The lock_pointer request lets the client request to disable movements of
// the virtual pointer (i.e. the cursor), effectively locking the pointer
// to a position. This request may not take effect immediately; in the
// future, when the compositor deems implementation-specific constraints
// are satisfied, the pointer lock will be activated and the compositor
// sends a locked event.
//
// The protocol provides no guarantee that the constraints are ever
// satisfied, and does not require the compositor to send an error if the
// constraints cannot ever be satisfied. It is thus possible to request a
// lock that will never activate.
//
// There may not be another pointer constraint of any kind requested or
// active on the surface for any of the wl_pointer objects of the seat of
// the passed pointer when requesting a lock. If there is, an error will be
// raised. See general pointer lock documentation for more details.
//
// The intersection of the region passed with this request and the input
// region of the surface is used to determine where the pointer must be
// in order for the lock to activate. It is up to the compositor whether to
// warp the pointer or require some kind of user interaction for the lock
// to activate. If the region is null the surface input region is used.
//
// A surface may receive pointer focus without the lock being activated.
//
// The request creates a new object wp_locked_pointer which is used to
// interact with the lock as well as receive updates about its state. See
// the the description of wp_locked_pointer for further information.
//
// Note that while a pointer is locked, the wl_pointer objects of the
// corresponding seat will not emit any wl_pointer.motion events, but
// relative motion events will still be emitted via wp_relative_pointer
// objects of the same seat. wl_pointer.axis and wl_pointer.button events
// are unaffected.
func (S *PointerConstraintsV1) LockPointer(surface wl.Surface, pointer wl.Pointer, region wl.Region, lifetime PointerConstraintsV1Lifetime) LockedPointerV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &LockedPointerV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteObject(wl.Object(pointer), false)
	M.WriteObject(wl.Object(region), true)
	M.WriteUint(uint32(lifetime))
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "lock_pointer", wl.NewId(R), wl.Object(surface), wl.Object(pointer), wl.Object(region), uint32(lifetime))
	}
	return LockedPointerV1(R)
}

// # Confine pointer to a region
//
// The confine_pointer request lets the client request to confine the
// pointer cursor to a given region. This request may not take effect
// immediately; in the future, when the compositor deems implementation-
// specific constraints are satisfied, the pointer confinement will be
// activated and the compositor sends a confined event.
//
// The intersection of the region passed with this request and the input
// region of the surface is used to determine where the pointer must be
// in order for the confinement to activate. It is up to the compositor
// whether to warp the pointer or require some kind of user interaction for
// the confinement to activate. If the region is null the surface input
// region is used.
//
// The request will create a new object wp_confined_pointer which is used
// to interact with the confinement as well as receive updates about its
// state. See the the description of wp_confined_pointer for further
// information.
func (S *PointerConstraintsV1) ConfinePointer(surface wl.Surface, pointer wl.Pointer, region wl.Region, lifetime PointerConstraintsV1Lifetime) ConfinedPointerV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ConfinedPointerV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteObject(wl.Object(pointer), false)
	M.WriteObject(wl.Object(region), true)
	M.WriteUint(uint32(lifetime))
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "confine_pointer", wl.NewId(R), wl.Object(surface), wl.Object(pointer), wl.Object(region), uint32(lifetime))
	}
	return ConfinedPointerV1(R)
}

// # Receive relative pointer motion events
//
// The wp_locked_pointer interface represents a locked pointer state.
//
// While the lock of this object is active, the wl_pointer objects of the
// associated seat will not emit any wl_pointer.motion events.
//
// This object will send the event 'locked' when the lock is activated.
// Whenever the lock is activated, it is guaranteed that the locked surface
// will already have received pointer focus and that the pointer will be
// within the region passed to the request creating this object.
//
// To unlock the pointer, send the destroy request. This will also destroy
// the wp_locked_pointer object.
//
// If the compositor decides to unlock the pointer the unlocked event is
// sent. See wp_locked_pointer.unlock for details.
//
// When unlocking, the compositor may warp the cursor position to the set
// cursor position hint. If it does, it will not result in any relative
// motion events emitted via wp_relative_pointer.
//
// If the surface the lock was requested on is destroyed and the lock is not
// yet activated, the wp_locked_pointer object is now defunct and must be
// destroyed.
type LockedPointerV1 wl.Object

type LockedPointerV1Listener struct {
	// # Lock activation event
	//
	// Notification that the pointer lock of the seat's pointer is activated.
	Locked func(data any, self LockedPointerV1) error

	// # Lock deactivation event
	//
	// Notification that the pointer lock of the seat's pointer is no longer
	// active. If this is a oneshot pointer lock (see
	// wp_pointer_constraints.lifetime) this object is now defunct and should
	// be destroyed. If this is a persistent pointer lock (see
	// wp_pointer_constraints.lifetime) this pointer lock may again
	// reactivate in the future.
	Unlocked func(data any, self LockedPointerV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var LockedPointerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchLockedPointerV1Locked, dispatchLockedPointerV1Unlocked},
	NumFd:    []int{0, 0},
	Name:     "zwp_locked_pointer_v1",
}

// SetListener sets the event listener for the LockedPointerV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *LockedPointerV1) SetListener(listener LockedPointerV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchLockedPointerV1Locked(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(LockedPointerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "locked")
		return nil
	}

	F := L.Locked
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "locked")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LockedPointerV1(O))
	}
	return R
}

func dispatchLockedPointerV1Unlocked(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(LockedPointerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "unlocked")
		return nil
	}

	F := L.Unlocked
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "unlocked")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), LockedPointerV1(O))
	}
	return R
}

// # Destroy the locked pointer object
//
// Destroy the locked pointer object. If applicable, the compositor will
// unlock the pointer.
func (S *LockedPointerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set the pointer cursor position hint
//
// Set the cursor position hint relative to the top left corner of the
// surface.
//
// If the client is drawing its own cursor, it should update the position
// hint to the position of its own cursor. A compositor may use this
// information to warp the pointer upon unlock in order to avoid pointer
// jumps.
//
// The cursor position hint is double-buffered state, see
// wl_surface.commit.
func (S *LockedPointerV1) SetCursorPositionHint(surfaceX float64, surfaceY float64) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteFixed(surfaceX)
	M.WriteFixed(surfaceY)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_cursor_position_hint", surfaceX, surfaceY)
	}
}

// # Set a new lock region
//
// Set a new region used to lock the pointer.
//
// The new lock region is double-buffered, see wl_surface.commit.
//
// For details about the lock region, see wp_locked_pointer.
func (S *LockedPointerV1) SetRegion(region wl.Region) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(region), true)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_region", wl.Object(region))
	}
}

// # Confined pointer object
//
// The wp_confined_pointer interface represents a confined pointer state.
//
// This object will send the event 'confined' when the confinement is
// activated. Whenever the confinement is activated, it is guaranteed that
// the surface the pointer is confined to will already have received pointer
// focus and that the pointer will be within the region passed to the request
// creating this object. It is up to the compositor to decide whether this
// requires some user interaction and if the pointer will warp to within the
// passed region if outside.
//
// To unconfine the pointer, send the destroy request. This will also destroy
// the wp_confined_pointer object.
//
// If the compositor decides to unconfine the pointer the unconfined event is
// sent. The wp_confined_pointer object is at this point defunct and should
// be destroyed.
type ConfinedPointerV1 wl.Object

type ConfinedPointerV1Listener struct {
	// # Pointer confined
	//
	// Notification that the pointer confinement of the seat's pointer is
	// activated.
	Confined func(data any, self ConfinedPointerV1) error

	// # Pointer unconfined
	//
	// Notification that the pointer confinement of the seat's pointer is no
	// longer active. If this is a oneshot pointer confinement (see
	// wp_pointer_constraints.lifetime) this object is now defunct and should
	// be destroyed. If this is a persistent pointer confinement (see
	// wp_pointer_constraints.lifetime) this pointer confinement may again
	// reactivate in the future.
	Unconfined func(data any, self ConfinedPointerV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ConfinedPointerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchConfinedPointerV1Confined, dispatchConfinedPointerV1Unconfined},
	NumFd:    []int{0, 0},
	Name:     "zwp_confined_pointer_v1",
}

// SetListener sets the event listener for the ConfinedPointerV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ConfinedPointerV1) SetListener(listener ConfinedPointerV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchConfinedPointerV1Confined(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(ConfinedPointerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "confined")
		return nil
	}

	F := L.Confined
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "confined")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ConfinedPointerV1(O))
	}
	return R
}

func dispatchConfinedPointerV1Unconfined(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(ConfinedPointerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "unconfined")
		return nil
	}

	F := L.Unconfined
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "unconfined")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ConfinedPointerV1(O))
	}
	return R
}

// # Destroy the confined pointer object
//
// Destroy the confined pointer object. If applicable, the compositor will
// unconfine the pointer.
func (S *ConfinedPointerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set a new confine region
//
// Set a new region used to confine the pointer.
//
// The new confine region is double-buffered, see wl_surface.commit.
//
// If the confinement is active when the new confinement region is applied
// and the pointer ends up outside of newly applied region, the pointer may
// warped to a position within the new confinement region. If warped, a
// wl_pointer.motion event will be emitted, but no
// wp_relative_pointer.relative_motion event.
//
// The compositor may also, instead of using the new region, unconfine the
// pointer.
//
// For details about the confine region, see wp_confined_pointer.
func (S *ConfinedPointerV1) SetRegion(region wl.Region) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(region), true)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_region", wl.Object(region))
	}
}
