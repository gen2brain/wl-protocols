// Copyright © 2015 Martin Gräßlin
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

package ext

import "codeberg.org/tesselslate/wl"

// # Idle notification manager
//
// This interface allows clients to monitor user idle status.
//
// After binding to this global, clients can create ext_idle_notification_v1
// objects to get notified when the user is idle for a given amount of time.
type IdleNotifierV1 wl.Object

// Note: Do not modify this variable.
var IdleNotifierV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "ext_idle_notifier_v1",
}

// # Destroy the manager
//
// Destroy the manager object. All objects created via this interface
// remain valid.
func (S *IdleNotifierV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create a notification object
//
// Create a new idle notification object.
//
// The notification object has a minimum timeout duration and is tied to a
// seat. The client will be notified if the seat is inactive for at least
// the provided timeout. See ext_idle_notification_v1 for more details.
//
// A zero timeout is valid and means the client wants to be notified as
// soon as possible when the seat is inactive.
func (S *IdleNotifierV1) GetIdleNotification(timeout uint32, seat wl.Seat) IdleNotificationV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &IdleNotificationV1Interface)
	M.WriteUint(timeout)
	M.WriteObject(wl.Object(seat), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_idle_notification", wl.NewId(R), timeout, wl.Object(seat))
	}
	return IdleNotificationV1(R)
}

// # Create a notification object
//
// Create a new idle notification object to track input from the
// user, such as keyboard and mouse movement. Because this object is
// meant to track user input alone, it ignores idle inhibitors.
//
// The notification object has a minimum timeout duration and is tied to a
// seat. The client will be notified if the seat is inactive for at least
// the provided timeout. See ext_idle_notification_v1 for more details.
//
// A zero timeout is valid and means the client wants to be notified as
// soon as possible when the seat is inactive.
func (S *IdleNotifierV1) GetInputIdleNotification(timeout uint32, seat wl.Seat) IdleNotificationV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &IdleNotificationV1Interface)
	M.WriteUint(timeout)
	M.WriteObject(wl.Object(seat), false)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_input_idle_notification", wl.NewId(R), timeout, wl.Object(seat))
	}
	return IdleNotificationV1(R)
}

// # Idle notification
//
// This interface is used by the compositor to send idle notification events
// to clients.
//
// Initially the notification object is not idle. The notification object
// becomes idle when no user activity has happened for at least the timeout
// duration, starting from the creation of the notification object. User
// activity may include input events or a presence sensor, but is
// compositor-specific.
//
// How this notification responds to idle inhibitors depends on how
// it was constructed. If constructed from the
// get_idle_notification request, then if an idle inhibitor is
// active (e.g. another client has created a zwp_idle_inhibitor_v1
// on a visible surface), the compositor must not make the
// notification object idle. However, if constructed from the
// get_input_idle_notification request, then idle inhibitors are
// ignored, and only input from the user, e.g. from a keyboard or
// mouse, counts as activity.
//
// When the notification object becomes idle, an idled event is sent. When
// user activity starts again, the notification object stops being idle,
// a resumed event is sent and the timeout is restarted.
type IdleNotificationV1 wl.Object

type IdleNotificationV1Listener struct {
	// # Notification object is idle
	//
	// This event is sent when the notification object becomes idle.
	//
	// It's a compositor protocol error to send this event twice without a
	// resumed event in-between.
	Idled func(data any, self IdleNotificationV1) error

	// # Notification object is no longer idle
	//
	// This event is sent when the notification object stops being idle.
	//
	// It's a compositor protocol error to send this event twice without an
	// idled event in-between. It's a compositor protocol error to send this
	// event prior to any idled event.
	Resumed func(data any, self IdleNotificationV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var IdleNotificationV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchIdleNotificationV1Idled, dispatchIdleNotificationV1Resumed},
	NumFd:    []int{0, 0},
	Name:     "ext_idle_notification_v1",
}

// SetListener sets the event listener for the IdleNotificationV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *IdleNotificationV1) SetListener(listener IdleNotificationV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchIdleNotificationV1Idled(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(IdleNotificationV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "idled")
		return nil
	}

	F := L.Idled
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "idled")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), IdleNotificationV1(O))
	}
	return R
}

func dispatchIdleNotificationV1Resumed(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(IdleNotificationV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "resumed")
		return nil
	}

	F := L.Resumed
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "resumed")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), IdleNotificationV1(O))
	}
	return R
}

// # Destroy the notification object
//
// Destroy the notification object.
func (S *IdleNotificationV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
