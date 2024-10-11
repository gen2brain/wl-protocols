// Copyright © 2020 Aleix Pol Gonzalez <aleixpol@kde.org>
// Copyright © 2020 Carlos Garnacho <carlosg@gnome.org>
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

// # Interface for activating surfaces
//
// A global interface used for informing the compositor about applications
// being activated or started, or for applications to request to be
// activated.
type ActivationV1 wl.Object

// Note: Do not modify this variable.
var ActivationV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "xdg_activation_v1",
}

// # Destroy the xdg_activation object
//
// Notify the compositor that the xdg_activation object will no longer be
// used.
//
// The child objects created via this interface are unaffected and should
// be destroyed separately.
func (S *ActivationV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Requests a token
//
// Creates an xdg_activation_token_v1 object that will provide
// the initiating client with a unique token for this activation. This
// token should be offered to the clients to be activated.
func (S *ActivationV1) GetActivationToken() ActivationTokenV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ActivationTokenV1Interface)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_activation_token", wl.NewId(R))
	}
	return ActivationTokenV1(R)
}

// # Notify new interaction being available
//
// Requests surface activation. It's up to the compositor to display
// this information as desired, for example by placing the surface above
// the rest.
//
// The compositor may know who requested this by checking the activation
// token and might decide not to follow through with the activation if it's
// considered unwanted.
//
// Compositors can ignore unknown activation tokens when an invalid
// token is passed.
func (S *ActivationV1) Activate(token string, surface wl.Surface) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(token, false)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "activate", token, wl.Object(surface))
	}
}

// # An exported activation handle
//
// An object for setting up a token and receiving a token handle that can
// be passed as an activation token to another client.
//
// The object is created using the xdg_activation_v1.get_activation_token
// request. This object should then be populated with the app_id, surface
// and serial information and committed. The compositor shall then issue a
// done event with the token. In case the request's parameters are invalid,
// the compositor will provide an invalid token.
type ActivationTokenV1 wl.Object

type ActivationTokenV1Listener struct {
	// # The exported activation token
	//
	// The 'done' event contains the unique token of this activation request
	// and notifies that the provider is done.
	Done func(data any, self ActivationTokenV1, token string) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ActivationTokenV1Interface = wl.Interface{
	ErrorStr: errorStrActivationTokenV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchActivationTokenV1Done},
	NumFd:    []int{0},
	Name:     "xdg_activation_token_v1",
}

func errorStrActivationTokenV1(code uint32) string {
	return ActivationTokenV1Error(code).String()
}

// SetListener sets the event listener for the ActivationTokenV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ActivationTokenV1) SetListener(listener ActivationTokenV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

type ActivationTokenV1Error int32

const (
	ActivationTokenV1ErrorAlreadyUsed ActivationTokenV1Error = 0 // The token has already been used previously
)

const strActivationTokenV1Error = "already_used"

var idxActivationTokenV1Error = [...]uint8{0, 12}

func (v ActivationTokenV1Error) String() string {
	if v < 0 || v >= ActivationTokenV1Error(len(idxActivationTokenV1Error)-1) {
		return fmt.Sprintf("ActivationTokenV1Error(%d)", v)
	}
	return strActivationTokenV1Error[idxActivationTokenV1Error[v]:idxActivationTokenV1Error[v+1]]
}

func dispatchActivationTokenV1Done(O wl.Object, M wl.Message) error {
	token, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ActivationTokenV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "done", token)
		return nil
	}

	F := L.Done
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "done", token)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ActivationTokenV1(O), token)
	}
	return R
}

// # Specifies the seat and serial of the activating event
//
// Provides information about the seat and serial event that requested the
// token.
//
// The serial can come from an input or focus event. For instance, if a
// click triggers the launch of a third-party client, the launcher client
// should send a set_serial request with the serial and seat from the
// wl_pointer.button event.
//
// Some compositors might refuse to activate toplevels when the token
// doesn't have a valid and recent enough event serial.
//
// Must be sent before commit. This information is optional.
func (S *ActivationTokenV1) SetSerial(serial uint32, seat wl.Seat) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(serial)
	M.WriteObject(wl.Object(seat), false)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_serial", serial, wl.Object(seat))
	}
}

// # Specifies the application being activated
//
// The requesting client can specify an app_id to associate the token
// being created with it.
//
// Must be sent before commit. This information is optional.
func (S *ActivationTokenV1) SetAppId(appId string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(appId, false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_app_id", appId)
	}
}

// # Specifies the surface requesting activation
//
// This request sets the surface requesting the activation. Note, this is
// different from the surface that will be activated.
//
// Some compositors might refuse to activate toplevels when the token
// doesn't have a requesting surface.
//
// Must be sent before commit. This information is optional.
func (S *ActivationTokenV1) SetSurface(surface wl.Surface) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_surface", wl.Object(surface))
	}
}

// # Issues the token request
//
// Requests an activation token based on the different parameters that
// have been offered through set_serial, set_surface and set_app_id.
func (S *ActivationTokenV1) Commit() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "commit")
	}
}

// # Destroy the xdg_activation_token_v1 object
//
// Notify the compositor that the xdg_activation_token_v1 object will no
// longer be used. The received token stays valid.
func (S *ActivationTokenV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 4)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
