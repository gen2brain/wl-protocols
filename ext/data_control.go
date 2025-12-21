// Copyright © 2018 Simon Ser
// Copyright © 2019 Ivan Molodetskikh
// Copyright © 2024 Neal Gompa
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

// # Manager to control data devices
//
// This interface is a manager that allows creating per-seat data device
// controls.
type DataControlManagerV1 wl.Object

// Note: Do not modify this variable.
var DataControlManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "ext_data_control_manager_v1",
}

// # Create a new data source
//
// Create a new data source.
func (S *DataControlManagerV1) CreateDataSource() DataControlSourceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &DataControlSourceV1Interface)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_data_source", wl.NewId(R))
	}
	return DataControlSourceV1(R)
}

// # Get a data device for a seat
//
// Create a data device that can be used to manage a seat's selection.
func (S *DataControlManagerV1) GetDataDevice(seat wl.Seat) DataControlDeviceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &DataControlDeviceV1Interface)
	M.WriteObject(wl.Object(seat), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_data_device", wl.NewId(R), wl.Object(seat))
	}
	return DataControlDeviceV1(R)
}

// # Destroy the manager
//
// All objects created by the manager will still remain valid, until their
// appropriate destroy request has been called.
func (S *DataControlManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Manage a data device for a seat
//
// This interface allows a client to manage a seat's selection.
//
// When the seat is destroyed, this object becomes inert.
type DataControlDeviceV1 wl.Object

type DataControlDeviceV1Listener struct {
	// # Introduce a new ext_data_control_offer
	//
	// The data_offer event introduces a new ext_data_control_offer object,
	// which will subsequently be used in either the
	// ext_data_control_device.selection event (for the regular clipboard
	// selections) or the ext_data_control_device.primary_selection event (for
	// the primary clipboard selections). Immediately following the
	// ext_data_control_device.data_offer event, the new data_offer object
	// will send out ext_data_control_offer.offer events to describe the MIME
	// types it offers.
	DataOffer func(data any, self DataControlDeviceV1, id DataControlOfferV1) error

	// # Advertise new selection
	//
	// The selection event is sent out to notify the client of a new
	// ext_data_control_offer for the selection for this device. The
	// ext_data_control_device.data_offer and the ext_data_control_offer.offer
	// events are sent out immediately before this event to introduce the data
	// offer object. The selection event is sent to a client when a new
	// selection is set. The ext_data_control_offer is valid until a new
	// ext_data_control_offer or NULL is received. The client must destroy the
	// previous selection ext_data_control_offer, if any, upon receiving this
	// event. Regardless, the previous selection will be ignored once a new
	// selection ext_data_control_offer is received.
	//
	// The first selection event is sent upon binding the
	// ext_data_control_device object.
	Selection func(data any, self DataControlDeviceV1, id DataControlOfferV1) error

	// # This data control is no longer valid
	//
	// This data control object is no longer valid and should be destroyed by
	// the client.
	Finished func(data any, self DataControlDeviceV1) error

	// # Advertise new primary selection
	//
	// The primary_selection event is sent out to notify the client of a new
	// ext_data_control_offer for the primary selection for this device. The
	// ext_data_control_device.data_offer and the ext_data_control_offer.offer
	// events are sent out immediately before this event to introduce the data
	// offer object. The primary_selection event is sent to a client when a
	// new primary selection is set. The ext_data_control_offer is valid until
	// a new ext_data_control_offer or NULL is received. The client must
	// destroy the previous primary selection ext_data_control_offer, if any,
	// upon receiving this event. Regardless, the previous primary selection
	// will be ignored once a new primary selection ext_data_control_offer is
	// received.
	//
	// If the compositor supports primary selection, the first
	// primary_selection event is sent upon binding the
	// ext_data_control_device object.
	PrimarySelection func(data any, self DataControlDeviceV1, id DataControlOfferV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var DataControlDeviceV1Interface = wl.Interface{
	ErrorStr: errorStrDataControlDeviceV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchDataControlDeviceV1DataOffer, dispatchDataControlDeviceV1Selection, dispatchDataControlDeviceV1Finished, dispatchDataControlDeviceV1PrimarySelection},
	NumFd:    []int{0, 0, 0, 0},
	Name:     "ext_data_control_device_v1",
}

func errorStrDataControlDeviceV1(code uint32) string {
	return DataControlDeviceV1Error(code).String()
}

// SetListener sets the event listener for the DataControlDeviceV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *DataControlDeviceV1) SetListener(listener DataControlDeviceV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

type DataControlDeviceV1Error int32

const (
	DataControlDeviceV1ErrorUsedSource DataControlDeviceV1Error = 1 // Source given to set_selection or set_primary_selection was already used before
)

const strDataControlDeviceV1Error = "used_source"

var mapDataControlDeviceV1Error = map[DataControlDeviceV1Error]string{1: strDataControlDeviceV1Error[0:11]}

func (v DataControlDeviceV1Error) String() string {
	if str, ok := mapDataControlDeviceV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("DataControlDeviceV1Error(%d)", v)
}

func dispatchDataControlDeviceV1DataOffer(O wl.Object, M wl.Message) error {
	id, err := M.ReadNewId(O, &DataControlOfferV1Interface)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(DataControlDeviceV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "data_offer", wl.NewId(id))
		return nil
	}

	F := L.DataOffer
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "data_offer", wl.NewId(id))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DataControlDeviceV1(O), DataControlOfferV1(id))
	}
	return R
}

func dispatchDataControlDeviceV1Selection(O wl.Object, M wl.Message) error {
	id, err := M.ReadObject(O.GetDisplay(), true)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(DataControlDeviceV1Listener)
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
		R = F(O.GetData(), DataControlDeviceV1(O), DataControlOfferV1(id))
	}
	return R
}

func dispatchDataControlDeviceV1Finished(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(DataControlDeviceV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "finished")
		return nil
	}

	F := L.Finished
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "finished")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DataControlDeviceV1(O))
	}
	return R
}

func dispatchDataControlDeviceV1PrimarySelection(O wl.Object, M wl.Message) error {
	id, err := M.ReadObject(O.GetDisplay(), true)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(DataControlDeviceV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "primary_selection", wl.Object(id))
		return nil
	}

	F := L.PrimarySelection
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "primary_selection", wl.Object(id))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DataControlDeviceV1(O), DataControlOfferV1(id))
	}
	return R
}

// # Copy data to the selection
//
// This request asks the compositor to set the selection to the data from
// the source on behalf of the client.
//
// The given source may not be used in any further set_selection or
// set_primary_selection requests. Attempting to use a previously used
// source triggers the used_source protocol error.
//
// To unset the selection, set the source to NULL.
func (S *DataControlDeviceV1) SetSelection(source DataControlSourceV1) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(source), true)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_selection", wl.Object(source))
	}
}

// # Destroy this data device
//
// Destroys the data device object.
func (S *DataControlDeviceV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Copy data to the primary selection
//
// This request asks the compositor to set the primary selection to the
// data from the source on behalf of the client.
//
// The given source may not be used in any further set_selection or
// set_primary_selection requests. Attempting to use a previously used
// source triggers the used_source protocol error.
//
// To unset the primary selection, set the source to NULL.
//
// The compositor will ignore this request if it does not support primary
// selection.
func (S *DataControlDeviceV1) SetPrimarySelection(source DataControlSourceV1) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(source), true)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_primary_selection", wl.Object(source))
	}
}

// # Offer to transfer data
//
// The ext_data_control_source object is the source side of a
// ext_data_control_offer. It is created by the source client in a data
// transfer and provides a way to describe the offered data and a way to
// respond to requests to transfer the data.
type DataControlSourceV1 wl.Object

type DataControlSourceV1Listener struct {
	// # Send the data
	//
	// Request for data from the client. Send the data as the specified MIME
	// type over the passed file descriptor, then close it.
	Send func(data any, self DataControlSourceV1, mimeType string, fd int) error

	// # Selection was cancelled
	//
	// This data source is no longer valid. The data source has been replaced
	// by another data source.
	//
	// The client should clean up and destroy this data source.
	Cancelled func(data any, self DataControlSourceV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var DataControlSourceV1Interface = wl.Interface{
	ErrorStr: errorStrDataControlSourceV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchDataControlSourceV1Send, dispatchDataControlSourceV1Cancelled},
	NumFd:    []int{1, 0},
	Name:     "ext_data_control_source_v1",
}

func errorStrDataControlSourceV1(code uint32) string {
	return DataControlSourceV1Error(code).String()
}

// SetListener sets the event listener for the DataControlSourceV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *DataControlSourceV1) SetListener(listener DataControlSourceV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

type DataControlSourceV1Error int32

const (
	DataControlSourceV1ErrorInvalidOffer DataControlSourceV1Error = 1 // Offer sent after ext_data_control_device.set_selection
)

const strDataControlSourceV1Error = "invalid_offer"

var mapDataControlSourceV1Error = map[DataControlSourceV1Error]string{1: strDataControlSourceV1Error[0:13]}

func (v DataControlSourceV1Error) String() string {
	if str, ok := mapDataControlSourceV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("DataControlSourceV1Error(%d)", v)
}

func dispatchDataControlSourceV1Send(O wl.Object, M wl.Message) error {
	mimeType, err := M.ReadString(false)
	if err != nil {
		return err
	}
	fd := M.ReadFd()

	L, K := O.GetListener().(DataControlSourceV1Listener)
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
		R = F(O.GetData(), DataControlSourceV1(O), mimeType, fd)
	}
	return R
}

func dispatchDataControlSourceV1Cancelled(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(DataControlSourceV1Listener)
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
		R = F(O.GetData(), DataControlSourceV1(O))
	}
	return R
}

// # Add an offered MIME type
//
// This request adds a MIME type to the set of MIME types advertised to
// targets. Can be called several times to offer multiple types.
//
// Calling this after ext_data_control_device.set_selection is a protocol
// error.
func (S *DataControlSourceV1) Offer(mimeType string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(mimeType, false)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "offer", mimeType)
	}
}

// # Destroy this source
//
// Destroys the data source object.
func (S *DataControlSourceV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Offer to transfer data
//
// A ext_data_control_offer represents a piece of data offered for transfer
// by another client (the source client). The offer describes the different
// MIME types that the data can be converted to and provides the mechanism
// for transferring the data directly from the source client.
type DataControlOfferV1 wl.Object

type DataControlOfferV1Listener struct {
	// # Advertise offered MIME type
	//
	// Sent immediately after creating the ext_data_control_offer object.
	// One event per offered MIME type.
	Offer func(data any, self DataControlOfferV1, mimeType string) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var DataControlOfferV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchDataControlOfferV1Offer},
	NumFd:    []int{0},
	Name:     "ext_data_control_offer_v1",
}

// SetListener sets the event listener for the DataControlOfferV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *DataControlOfferV1) SetListener(listener DataControlOfferV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchDataControlOfferV1Offer(O wl.Object, M wl.Message) error {
	mimeType, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(DataControlOfferV1Listener)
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
		R = F(O.GetData(), DataControlOfferV1(O), mimeType)
	}
	return R
}

// # Request that the data is transferred
//
// To transfer the offered data, the client issues this request and
// indicates the MIME type it wants to receive. The transfer happens
// through the passed file descriptor (typically created with the pipe
// system call). The source client writes the data in the MIME type
// representation requested and then closes the file descriptor.
//
// The receiving client reads from the read end of the pipe until EOF and
// then closes its end, at which point the transfer is complete.
//
// This request may happen multiple times for different MIME types.
func (S *DataControlOfferV1) Receive(mimeType string, fd int) {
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

// # Destroy this offer
//
// Destroys the data offer object.
func (S *DataControlOfferV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
