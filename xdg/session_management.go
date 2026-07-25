// Copyright 2018 Mike Blumenkrantz
// Copyright 2018 Samsung Electronics Co., Ltd
// Copyright 2018 Red Hat Inc.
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

package xdg

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Manage sessions for applications
//
// The xdg_session_manager_v1 interface defines base requests for creating and
// managing a session for an application. Sessions persist across application
// and compositor restarts unless explicitly destroyed. A session is created
// for the purpose of maintaining an application's xdg_toplevel surfaces
// across compositor or application restarts. The compositor should remember
// as many states as possible for surfaces in a given session, but there is
// no requirement for which states must be remembered.
//
// Policies such as cache eviction are declared an implementation detail of
// the compositor. Clients should account for no longer existing sessions.
type SessionManagerV1 wl.Object

// Note: Do not modify this variable.
var SessionManagerV1Interface = wl.Interface{
	ErrorStr: errorStrSessionManagerV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "xdg_session_manager_v1",
}

func errorStrSessionManagerV1(code uint32) string {
	return SessionManagerV1Error(code).String()
}

type SessionManagerV1Error int32

const (
	SessionManagerV1ErrorInUse            SessionManagerV1Error = 1 // A requested session is already in use
	SessionManagerV1ErrorInvalidSessionId SessionManagerV1Error = 2 // Invalid session identifier
	SessionManagerV1ErrorInvalidReason    SessionManagerV1Error = 3 // Invalid reason
)

const strSessionManagerV1Error = "in_useinvalid_session_idinvalid_reason"

var mapSessionManagerV1Error = map[SessionManagerV1Error]string{1: strSessionManagerV1Error[0:6], 2: strSessionManagerV1Error[6:24], 3: strSessionManagerV1Error[24:38]}

func (v SessionManagerV1Error) String() string {
	if str, ok := mapSessionManagerV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("SessionManagerV1Error(%d)", v)
}

// # Reason for getting a session
//
// The reason may determine in what way a session restores the window
// management state of associated toplevels.
//
// For example newly launched applications might be launched on the active
// workspace with restored size and position, while a recovered
// application might restore additional state such as active workspace and
// stacking order.
type SessionManagerV1Reason int32

const (
	// # An app is newly launched
	//
	// A new app instance is launched, for example from an app launcher.
	SessionManagerV1ReasonLaunch SessionManagerV1Reason = 1
	// # An app recovered
	//
	// An app instance is recovering from for example a compositor or app crash.
	SessionManagerV1ReasonRecover SessionManagerV1Reason = 2
	// # An app restored
	//
	// An app instance is restored, for example part of a restored session, or
	// restored from having been temporarily terminated due to resource
	// constraints.
	SessionManagerV1ReasonSessionRestore SessionManagerV1Reason = 3
)

const strSessionManagerV1Reason = "launchrecoversession_restore"

var mapSessionManagerV1Reason = map[SessionManagerV1Reason]string{1: strSessionManagerV1Reason[0:6], 2: strSessionManagerV1Reason[6:13], 3: strSessionManagerV1Reason[13:28]}

func (v SessionManagerV1Reason) String() string {
	if str, ok := mapSessionManagerV1Reason[v]; ok {
		return str
	}
	return fmt.Sprintf("SessionManagerV1Reason(%d)", v)
}

// # Destroy this object
//
// Destroy the manager object. The existing session objects will be
// unaffected.
func (S *SessionManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create or restore a session
//
// Create a session object corresponding to either an existing session
// identified by the given session identifier string or a new session.
// While the session object exists, the session is considered to be "in
// use".
//
// If an identifier string represents a session that is currently actively
// in use by the the same client, an 'in_use' error is raised. If some
// other client is currently using the same session, the new session will
// replace managing the associated state.
//
// If the reason is not a valid enum entry, the 'invalid_reason' protocol
// error is raised.
//
// NULL is passed to initiate a new session. If a session_id is passed
// which does not represent a valid session, the compositor treats it as if
// NULL had been passed.
//
// The session id string must be UTF-8 encoded. It is also limited by the
// maximum length of wayland messages (around 4KB). The 'invalid_session_id'
// protocol error will be raised if an invalid string is provided.
//
// A client is allowed to have any number of in use sessions at the same
// time.
func (S *SessionManagerV1) GetSession(reason SessionManagerV1Reason, sessionId string) SessionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &SessionV1Interface)
	M.WriteUint(uint32(reason))
	M.WriteString(sessionId, true)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_session", wl.NewId(R), uint32(reason), sessionId)
	}
	return SessionV1(R)
}

// # A session for an application
//
// A xdg_session_v1 object represents a session for an application. While the
// object exists, all surfaces which have been added to the session will
// have states stored by the compositor which can be reapplied at a later
// time. Two sessions cannot exist for the same identifier string.
//
// States for surfaces added to a session are automatically updated by the
// compositor when they are changed.
type SessionV1 wl.Object

type SessionV1Listener struct {
	// # Newly-created session id
	//
	// Emitted at most once some time after getting a new session object. It
	// means that no previous state was restored, and a new session was created.
	// The passed id can be persistently stored and used to restore previous
	// sessions.
	Created func(data any, self SessionV1, sessionId string) error

	// # The session has been restored
	//
	// Emitted at most once some time after getting a new session object. It
	// means that previous state was at least partially restored. The same id
	// can again be used to restore previous sessions.
	Restored func(data any, self SessionV1) error

	// # The session has been replaced
	//
	// Emitted at most once, if the session was taken over by some other
	// client. When this happens, the session and all its toplevel session
	// objects become inert, and should be destroyed.
	Replaced func(data any, self SessionV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var SessionV1Interface = wl.Interface{
	ErrorStr: errorStrSessionV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchSessionV1Created, dispatchSessionV1Restored, dispatchSessionV1Replaced},
	NumFd:    []int{0, 0, 0},
	Name:     "xdg_session_v1",
}

func errorStrSessionV1(code uint32) string {
	return SessionV1Error(code).String()
}

// SetListener sets the event listener for the SessionV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *SessionV1) SetListener(listener SessionV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

type SessionV1Error int32

const (
	SessionV1ErrorNameInUse     SessionV1Error = 1 // Toplevel name is already in use
	SessionV1ErrorAlreadyMapped SessionV1Error = 2 // Toplevel was already mapped when restored
	SessionV1ErrorInvalidName   SessionV1Error = 3 // Provided toplevel name is invalid
	SessionV1ErrorAlreadyAdded  SessionV1Error = 4 // Toplevel already added
)

const strSessionV1Error = "name_in_usealready_mappedinvalid_namealready_added"

var mapSessionV1Error = map[SessionV1Error]string{1: strSessionV1Error[0:11], 2: strSessionV1Error[11:25], 3: strSessionV1Error[25:37], 4: strSessionV1Error[37:50]}

func (v SessionV1Error) String() string {
	if str, ok := mapSessionV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("SessionV1Error(%d)", v)
}

func dispatchSessionV1Created(O wl.Object, M wl.Message) error {
	sessionId, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(SessionV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "created", sessionId)
		return nil
	}

	F := L.Created
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "created", sessionId)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), SessionV1(O), sessionId)
	}
	return R
}

func dispatchSessionV1Restored(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(SessionV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "restored")
		return nil
	}

	F := L.Restored
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "restored")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), SessionV1(O))
	}
	return R
}

func dispatchSessionV1Replaced(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(SessionV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "replaced")
		return nil
	}

	F := L.Replaced
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "replaced")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), SessionV1(O))
	}
	return R
}

// # Destroy the session
//
// Destroy a session object, preserving the current state but not continuing
// to make further updates if state changes occur. This makes the associated
// xdg_toplevel_session_v1 objects inert.
func (S *SessionV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Remove the session
//
// Remove the session, making it no longer available for restoration. A
// compositor should in response to this request remove the data related to
// this session from its storage.
func (S *SessionV1) Remove() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "remove")
	}
	O.Destroy()
}

// # Add a new surface to the session
//
// Attempt to add a given surface to the session. The passed name is used
// to identify what window is being restored, and may be used to store
// window specific state within the session.
//
// The name given to the toplevel must not correspond to any previously
// existing toplevel names in the session. If the name matches an already
// known toplevel name in the session, a 'name_in_use' protocol error will
// be raised.
//
// The toplevel object must not be added more than once to any session
// created by the client, otherwise the 'already_added' protocol error
// will be raised.
//
// This request will return a xdg_toplevel_session_v1 for later
// manipulation. As this resource is created from an empty initial state,
// compositors must not emit a xdg_toplevel_session_v1.restored event for
// resources created through this request.
//
// The name string must be UTF-8 encoded. It is also limited by the maximum
// length of wayland messages (around 4KB). The 'invalid_name' protocol
// error will be raised if an invalid string is provided.
func (S *SessionV1) AddToplevel(toplevel Toplevel, name string) ToplevelSessionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ToplevelSessionV1Interface)
	M.WriteObject(wl.Object(toplevel), false)
	M.WriteString(name, false)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "add_toplevel", wl.NewId(R), wl.Object(toplevel), name)
	}
	return ToplevelSessionV1(R)
}

// # Restore a surface state
//
// Inform the compositor that the toplevel associated with the passed name
// should have its window management state restored.
//
// If the toplevel name was previously granted to another xdg_toplevel,
// the 'name_in_use' protocol error will be raised.
//
// The toplevel object must not be added more than once to any session
// created by the client, otherwise the 'already_added' protocol error
// will be raised.
//
// This request must be called prior to the first commit on the associated
// wl_surface after creating the toplevel, otherwise an 'already_mapped'
// error is raised.
//
// As part of the initial configure sequence, if the toplevel was
// successfully restored, a xdg_toplevel_session_v1.restored event is
// emitted. If the toplevel name was not known in the session, this request
// will be equivalent to the xdg_toplevel_session_v1.add_toplevel request,
// and no such event will be emitted. See the xdg_toplevel_session_v1.restored
// event for further details.
//
// The name string must be UTF-8 encoded. It is also limited by the maximum
// length of wayland messages (around 4KB). The 'invalid_name' protocol
// error will be raised if an invalid string is provided.
func (S *SessionV1) RestoreToplevel(toplevel Toplevel, name string) ToplevelSessionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ToplevelSessionV1Interface)
	M.WriteObject(wl.Object(toplevel), false)
	M.WriteString(name, false)
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "restore_toplevel", wl.NewId(R), wl.Object(toplevel), name)
	}
	return ToplevelSessionV1(R)
}

// # Remove a surface from the session
//
// Remove a specified surface from the session and render any related
// xdg_toplevel_session_v1 object inert. The compositor should remove any
// data related to the toplevel in the corresponding session from its internal
// storage.
//
// The window is specified by its name in the session. The name string
// must be encoded in UTF-8, and it is limited in size by the maximum
// length of wayland messages (around 4KB).
func (S *SessionV1) RemoveToplevel(name string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(name, false)
	M.WriteHeader(O.GetId(), 4)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "remove_toplevel", name)
	}
}

// # A session for an application
//
// A xdg_toplevel_session_v1 resource acts as a handle for the given
// toplevel in the session. It allows for receiving events after a
// toplevel state was restored, and has the requests to manage them.
type ToplevelSessionV1 wl.Object

type ToplevelSessionV1Listener struct {
	// # A toplevel's session has been restored
	//
	// The "restored" event is emitted prior to the first
	// xdg_toplevel.configure for the toplevel. It will only be emitted after
	// xdg_session_v1.restore_toplevel, and the initial empty surface state has
	// been applied, and it indicates that the surface's session is being
	// restored with this configure event.
	Restored func(data any, self ToplevelSessionV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ToplevelSessionV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchToplevelSessionV1Restored},
	NumFd:    []int{0},
	Name:     "xdg_toplevel_session_v1",
}

// SetListener sets the event listener for the ToplevelSessionV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ToplevelSessionV1) SetListener(listener ToplevelSessionV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchToplevelSessionV1Restored(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(ToplevelSessionV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "restored")
		return nil
	}

	F := L.Restored
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "restored")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ToplevelSessionV1(O))
	}
	return R
}

// # Destroy the object
//
// Destroy the object. This has no effect over window management of the
// associated toplevel.
func (S *ToplevelSessionV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Change the name of toplevel session
//
// Renames the toplevel session. The new name can be used in subsequent requests
// to identify this session object. The state associated with this toplevel
// session will be preserved.
//
// If the xdg_session_v1 already contains a toplevel with the specified name,
// the 'name_in_use' protocol error will be raised.
func (S *ToplevelSessionV1) Rename(name string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(name, false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "rename", name)
	}
}
