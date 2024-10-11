// Copyright © 2018 Ilia Bozhinov
// Copyright © 2020 Isaac Freund
// Copyright © 2022 wb9688
// Copyright © 2023 i509VCB
//
// Permission to use, copy, modify, distribute, and sell this
// software and its documentation for any purpose is hereby granted
// without fee, provided that the above copyright notice appear in
// all copies and that both that copyright notice and this permission
// notice appear in supporting documentation, and that the name of
// the copyright holders not be used in advertising or publicity
// pertaining to distribution of the software without specific,
// written prior permission.  The copyright holders make no
// representations about the suitability of this software for any
// purpose.  It is provided "as is" without express or implied
// warranty.
//
// THE COPYRIGHT HOLDERS DISCLAIM ALL WARRANTIES WITH REGARD TO THIS
// SOFTWARE, INCLUDING ALL IMPLIED WARRANTIES OF MERCHANTABILITY AND
// FITNESS, IN NO EVENT SHALL THE COPYRIGHT HOLDERS BE LIABLE FOR ANY
// SPECIAL, INDIRECT OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
// WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN
// AN ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION,
// ARISING OUT OF OR IN CONNECTION WITH THE USE OR PERFORMANCE OF
// THIS SOFTWARE.

package ext

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # List toplevels
//
// A toplevel is defined as a surface with a role similar to xdg_toplevel.
// XWayland surfaces may be treated like toplevels in this protocol.
//
// After a client binds the ext_foreign_toplevel_list_v1, each mapped
// toplevel window will be sent using the ext_foreign_toplevel_list_v1.toplevel
// event.
//
// Clients which only care about the current state can perform a roundtrip after
// binding this global.
//
// For each instance of ext_foreign_toplevel_list_v1, the compositor must
// create a new ext_foreign_toplevel_handle_v1 object for each mapped toplevel.
//
// If a compositor implementation sends the ext_foreign_toplevel_list_v1.finished
// event after the global is bound, the compositor must not send any
// ext_foreign_toplevel_list_v1.toplevel events.
type ForeignToplevelListV1 wl.Object

type ForeignToplevelListV1Listener struct {
	// # A toplevel has been created
	//
	// This event is emitted whenever a new toplevel window is created. It is
	// emitted for all toplevels, regardless of the app that has created them.
	//
	// All initial properties of the toplevel (identifier, title, app_id) will be sent
	// immediately after this event using the corresponding events for
	// ext_foreign_toplevel_handle_v1. The compositor will use the
	// ext_foreign_toplevel_handle_v1.done event to indicate when all data has
	// been sent.
	Toplevel func(data any, toplevel ForeignToplevelHandleV1)

	// # The compositor has finished with the toplevel manager
	//
	// This event indicates that the compositor is done sending events
	// to this object. The client should destroy the object.
	// See ext_foreign_toplevel_list_v1.destroy for more information.
	//
	// The compositor must not send any more toplevel events after this event.
	Finished func(data any)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ForeignToplevelListV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchForeignToplevelListV1Toplevel, dispatchForeignToplevelListV1Finished},
	NumFd:    []int{0, 0},
	Name:     "ext_foreign_toplevel_list_v1",
}

// SetListener sets the event listener for the ForeignToplevelListV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ForeignToplevelListV1) SetListener(listener ForeignToplevelListV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchForeignToplevelListV1Toplevel(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ForeignToplevelListV1Listener).Toplevel
	if F == nil {
		return fmt.Errorf("ForeignToplevelListV1.Toplevel has nil callback")
	}

	toplevel, err := M.ReadNewId(O, &ForeignToplevelHandleV1Interface)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "toplevel", wl.NewId(toplevel))
	}
	F(O.GetData(), ForeignToplevelHandleV1(toplevel))
	return nil
}

func dispatchForeignToplevelListV1Finished(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ForeignToplevelListV1Listener).Finished
	if F == nil {
		return fmt.Errorf("ForeignToplevelListV1.Finished has nil callback")
	}

	F(O.GetData())
	return nil
}

// # Stop sending events
//
// This request indicates that the client no longer wishes to receive
// events for new toplevels.
//
// The Wayland protocol is asynchronous, meaning the compositor may send
// further toplevel events until the stop request is processed.
// The client should wait for a ext_foreign_toplevel_list_v1.finished
// event before destroying this object.
func (S *ForeignToplevelListV1) Stop() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "stop")
	}
}

// # Destroy the ext_foreign_toplevel_list_v1 object
//
// This request should be called either when the client will no longer
// use the ext_foreign_toplevel_list_v1 or after the finished event
// has been received to allow destruction of the object.
//
// If a client wishes to destroy this object it should send a
// ext_foreign_toplevel_list_v1.stop request and wait for a ext_foreign_toplevel_list_v1.finished
// event, then destroy the handles and then this object.
func (S *ForeignToplevelListV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # A mapped toplevel
//
// A ext_foreign_toplevel_handle_v1 object represents a mapped toplevel
// window. A single app may have multiple mapped toplevels.
type ForeignToplevelHandleV1 wl.Object

type ForeignToplevelHandleV1Listener struct {
	// # The toplevel has been closed
	//
	// The server will emit no further events on the ext_foreign_toplevel_handle_v1
	// after this event. Any requests received aside from the destroy request must
	// be ignored. Upon receiving this event, the client should destroy the handle.
	//
	// Other protocols which extend the ext_foreign_toplevel_handle_v1
	// interface must also ignore requests other than destructors.
	Closed func(data any)

	// # All information about the toplevel has been sent
	//
	// This event is sent after all changes in the toplevel state have
	// been sent.
	//
	// This allows changes to the ext_foreign_toplevel_handle_v1 properties
	// to be atomically applied. Other protocols which extend the
	// ext_foreign_toplevel_handle_v1 interface may use this event to also
	// atomically apply any pending state.
	//
	// This event must not be sent after the ext_foreign_toplevel_handle_v1.closed
	// event.
	Done func(data any)

	// # Title change
	//
	// The title of the toplevel has changed.
	//
	// The configured state must not be applied immediately. See
	// ext_foreign_toplevel_handle_v1.done for details.
	Title func(data any, title string)

	// # app_id change
	//
	// The app id of the toplevel has changed.
	//
	// The configured state must not be applied immediately. See
	// ext_foreign_toplevel_handle_v1.done for details.
	AppId func(data any, appId string)

	// # A stable identifier for a toplevel
	//
	// This identifier is used to check if two or more toplevel handles belong
	// to the same toplevel.
	//
	// The identifier is useful for command line tools or privileged clients
	// which may need to reference an exact toplevel across processes or
	// instances of the ext_foreign_toplevel_list_v1 global.
	//
	// The compositor must only send this event when the handle is created.
	//
	// The identifier must be unique per toplevel and it's handles. Two different
	// toplevels must not have the same identifier. The identifier is only valid
	// as long as the toplevel is mapped. If the toplevel is unmapped the identifier
	// must not be reused. An identifier must not be reused by the compositor to
	// ensure there are no races when sharing identifiers between processes.
	//
	// An identifier is a string that contains up to 32 printable ASCII bytes.
	// An identifier must not be an empty string. It is recommended that a
	// compositor includes an opaque generation value in identifiers. How the
	// generation value is used when generating the identifier is implementation
	// dependent.
	Identifier func(data any, identifier string)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ForeignToplevelHandleV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchForeignToplevelHandleV1Closed, dispatchForeignToplevelHandleV1Done, dispatchForeignToplevelHandleV1Title, dispatchForeignToplevelHandleV1AppId, dispatchForeignToplevelHandleV1Identifier},
	NumFd:    []int{0, 0, 0, 0, 0},
	Name:     "ext_foreign_toplevel_handle_v1",
}

// SetListener sets the event listener for the ForeignToplevelHandleV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ForeignToplevelHandleV1) SetListener(listener ForeignToplevelHandleV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchForeignToplevelHandleV1Closed(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ForeignToplevelHandleV1Listener).Closed
	if F == nil {
		return fmt.Errorf("ForeignToplevelHandleV1.Closed has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchForeignToplevelHandleV1Done(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ForeignToplevelHandleV1Listener).Done
	if F == nil {
		return fmt.Errorf("ForeignToplevelHandleV1.Done has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchForeignToplevelHandleV1Title(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ForeignToplevelHandleV1Listener).Title
	if F == nil {
		return fmt.Errorf("ForeignToplevelHandleV1.Title has nil callback")
	}

	title, err := M.ReadString(false)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "title", title)
	}
	F(O.GetData(), title)
	return nil
}

func dispatchForeignToplevelHandleV1AppId(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ForeignToplevelHandleV1Listener).AppId
	if F == nil {
		return fmt.Errorf("ForeignToplevelHandleV1.AppId has nil callback")
	}

	appId, err := M.ReadString(false)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "app_id", appId)
	}
	F(O.GetData(), appId)
	return nil
}

func dispatchForeignToplevelHandleV1Identifier(O wl.Object, M wl.Message) error {
	F := O.GetListener().(ForeignToplevelHandleV1Listener).Identifier
	if F == nil {
		return fmt.Errorf("ForeignToplevelHandleV1.Identifier has nil callback")
	}

	identifier, err := M.ReadString(false)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "identifier", identifier)
	}
	F(O.GetData(), identifier)
	return nil
}

// # Destroy the ext_foreign_toplevel_handle_v1 object
//
// This request should be used when the client will no longer use the handle
// or after the closed event has been received to allow destruction of the
// object.
//
// When a handle is destroyed, a new handle may not be created by the server
// until the toplevel is unmapped and then remapped. Destroying a toplevel handle
// is not recommended unless the client is cleaning up child objects
// before destroying the ext_foreign_toplevel_list_v1 object, the toplevel
// was closed or the toplevel handle will not be used in the future.
//
// Other protocols which extend the ext_foreign_toplevel_handle_v1
// interface should require destructors for extension interfaces be
// called before allowing the toplevel handle to be destroyed.
func (S *ForeignToplevelHandleV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
