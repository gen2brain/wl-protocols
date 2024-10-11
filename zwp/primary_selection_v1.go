// Copyright © 2015, 2016 Red Hat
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

import "codeberg.org/tesselslate/wl"

// # X primary selection emulation
//
// The primary selection device manager is a singleton global object that
// provides access to the primary selection. It allows to create
// wp_primary_selection_source objects, as well as retrieving the per-seat
// wp_primary_selection_device objects.
type PrimarySelectionDeviceManagerV1 wl.Object

// Note: Do not modify this variable.
var PrimarySelectionDeviceManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_primary_selection_device_manager_v1",
}

// # Create a new primary selection source
//
// Create a new primary selection source.
func (S *PrimarySelectionDeviceManagerV1) CreateSource() PrimarySelectionSourceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &PrimarySelectionSourceV1Interface)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_source", wl.NewId(R))
	}
	return PrimarySelectionSourceV1(R)
}

// # Create a new primary selection device
//
// Create a new data device for a given seat.
func (S *PrimarySelectionDeviceManagerV1) GetDevice(seat wl.Seat) PrimarySelectionDeviceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &PrimarySelectionDeviceV1Interface)
	M.WriteObject(wl.Object(seat), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_device", wl.NewId(R), wl.Object(seat))
	}
	return PrimarySelectionDeviceV1(R)
}

// # Destroy the primary selection device manager
//
// Destroy the primary selection device manager.
func (S *PrimarySelectionDeviceManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

type PrimarySelectionDeviceV1 wl.Object

type PrimarySelectionDeviceV1Listener struct {
	// # Introduce a new wp_primary_selection_offer
	//
	// Introduces a new wp_primary_selection_offer object that may be used
	// to receive the current primary selection. Immediately following this
	// event, the new wp_primary_selection_offer object will send
	// wp_primary_selection_offer.offer events to describe the offered mime
	// types.
	DataOffer func(data any, self PrimarySelectionDeviceV1, offer PrimarySelectionOfferV1) error

	// # Advertise a new primary selection
	//
	// The wp_primary_selection_device.selection event is sent to notify the
	// client of a new primary selection. This event is sent after the
	// wp_primary_selection.data_offer event introducing this object, and after
	// the offer has announced its mimetypes through
	// wp_primary_selection_offer.offer.
	//
	// The data_offer is valid until a new offer or NULL is received
	// or until the client loses keyboard focus. The client must destroy the
	// previous selection data_offer, if any, upon receiving this event.
	Selection func(data any, self PrimarySelectionDeviceV1, id PrimarySelectionOfferV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var PrimarySelectionDeviceV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchPrimarySelectionDeviceV1DataOffer, dispatchPrimarySelectionDeviceV1Selection},
	NumFd:    []int{0, 0},
	Name:     "zwp_primary_selection_device_v1",
}

// SetListener sets the event listener for the PrimarySelectionDeviceV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *PrimarySelectionDeviceV1) SetListener(listener PrimarySelectionDeviceV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchPrimarySelectionDeviceV1DataOffer(O wl.Object, M wl.Message) error {
	offer, err := M.ReadNewId(O, &PrimarySelectionOfferV1Interface)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(PrimarySelectionDeviceV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "data_offer", wl.NewId(offer))
		return nil
	}

	F := L.DataOffer
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "data_offer", wl.NewId(offer))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PrimarySelectionDeviceV1(O), PrimarySelectionOfferV1(offer))
	}
	return R
}

func dispatchPrimarySelectionDeviceV1Selection(O wl.Object, M wl.Message) error {
	id, err := M.ReadObject(O.GetDisplay(), true)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(PrimarySelectionDeviceV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "selection", wl.Object(id))
		return nil
	}

	F := L.Selection
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "selection", wl.Object(id))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PrimarySelectionDeviceV1(O), PrimarySelectionOfferV1(id))
	}
	return R
}

// # Set the primary selection
//
// Replaces the current selection. The previous owner of the primary
// selection will receive a wp_primary_selection_source.cancelled event.
//
// To unset the selection, set the source to NULL.
func (S *PrimarySelectionDeviceV1) SetSelection(source PrimarySelectionSourceV1, serial uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(source), true)
	M.WriteUint(serial)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_selection", wl.Object(source), serial)
	}
}

// # Destroy the primary selection device
//
// Destroy the primary selection device.
func (S *PrimarySelectionDeviceV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Offer to transfer primary selection contents
//
// A wp_primary_selection_offer represents an offer to transfer the contents
// of the primary selection clipboard to the client. Similar to
// wl_data_offer, the offer also describes the mime types that the data can
// be converted to and provides the mechanisms for transferring the data
// directly to the client.
type PrimarySelectionOfferV1 wl.Object

type PrimarySelectionOfferV1Listener struct {
	// # Advertise offered mime type
	//
	// Sent immediately after creating announcing the
	// wp_primary_selection_offer through
	// wp_primary_selection_device.data_offer. One event is sent per offered
	// mime type.
	Offer func(data any, self PrimarySelectionOfferV1, mimeType string) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var PrimarySelectionOfferV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchPrimarySelectionOfferV1Offer},
	NumFd:    []int{0},
	Name:     "zwp_primary_selection_offer_v1",
}

// SetListener sets the event listener for the PrimarySelectionOfferV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *PrimarySelectionOfferV1) SetListener(listener PrimarySelectionOfferV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchPrimarySelectionOfferV1Offer(O wl.Object, M wl.Message) error {
	mimeType, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(PrimarySelectionOfferV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "offer", mimeType)
		return nil
	}

	F := L.Offer
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "offer", mimeType)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PrimarySelectionOfferV1(O), mimeType)
	}
	return R
}

// # Request that the data is transferred
//
// To transfer the contents of the primary selection clipboard, the client
// issues this request and indicates the mime type that it wants to
// receive. The transfer happens through the passed file descriptor
// (typically created with the pipe system call). The source client writes
// the data in the mime type representation requested and then closes the
// file descriptor.
//
// The receiving client reads from the read end of the pipe until EOF and
// closes its end, at which point the transfer is complete.
func (S *PrimarySelectionOfferV1) Receive(mimeType string, fd int) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(1)
	M.WriteString(mimeType, false)
	M.WriteFd(fd)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "receive", mimeType, fd)
	}
}

// # Destroy the primary selection offer
//
// Destroy the primary selection offer.
func (S *PrimarySelectionOfferV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Offer to replace the contents of the primary selection
//
// The source side of a wp_primary_selection_offer, it provides a way to
// describe the offered data and respond to requests to transfer the
// requested contents of the primary selection clipboard.
type PrimarySelectionSourceV1 wl.Object

type PrimarySelectionSourceV1Listener struct {
	// # Send the primary selection contents
	//
	// Request for the current primary selection contents from the client.
	// Send the specified mime type over the passed file descriptor, then
	// close it.
	Send func(data any, self PrimarySelectionSourceV1, mimeType string, fd int) error

	// # Request for primary selection contents was canceled
	//
	// This primary selection source is no longer valid. The client should
	// clean up and destroy this primary selection source.
	Cancelled func(data any, self PrimarySelectionSourceV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var PrimarySelectionSourceV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchPrimarySelectionSourceV1Send, dispatchPrimarySelectionSourceV1Cancelled},
	NumFd:    []int{1, 0},
	Name:     "zwp_primary_selection_source_v1",
}

// SetListener sets the event listener for the PrimarySelectionSourceV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *PrimarySelectionSourceV1) SetListener(listener PrimarySelectionSourceV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchPrimarySelectionSourceV1Send(O wl.Object, M wl.Message) error {
	mimeType, err := M.ReadString(false)
	if err != nil {
		return err
	}
	fd := M.ReadFd()

	L, K := O.GetListener().(PrimarySelectionSourceV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "send", mimeType, fd)
		return nil
	}

	F := L.Send
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "send", mimeType, fd)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PrimarySelectionSourceV1(O), mimeType, fd)
	}
	return R
}

func dispatchPrimarySelectionSourceV1Cancelled(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(PrimarySelectionSourceV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "cancelled")
		return nil
	}

	F := L.Cancelled
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "cancelled")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), PrimarySelectionSourceV1(O))
	}
	return R
}

// # Add an offered mime type
//
// This request adds a mime type to the set of mime types advertised to
// targets. Can be called several times to offer multiple types.
func (S *PrimarySelectionSourceV1) Offer(mimeType string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(mimeType, false)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "offer", mimeType)
	}
}

// # Destroy the primary selection source
//
// Destroy the primary selection source.
func (S *PrimarySelectionSourceV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
