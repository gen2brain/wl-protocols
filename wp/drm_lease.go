// Copyright © 2018 NXP
// Copyright © 2019 Status Research & Development GmbH.
// Copyright © 2021 Xaver Hugl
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

// # Lease device
//
// This protocol is used by Wayland compositors which act as Direct
// Rendering Manager (DRM) masters to lease DRM resources to Wayland
// clients.
//
// The compositor will advertise one wp_drm_lease_device_v1 global for each
// DRM node. Some time after a client binds to the wp_drm_lease_device_v1
// global, the compositor will send a drm_fd event followed by zero, one or
// more connector events. After all currently available connectors have been
// sent, the compositor will send a wp_drm_lease_device_v1.done event.
//
// When the list of connectors available for lease changes the compositor
// will send wp_drm_lease_device_v1.connector events for added connectors and
// wp_drm_lease_connector_v1.withdrawn events for removed connectors,
// followed by a wp_drm_lease_device_v1.done event.
//
// The compositor will indicate when a device is gone by removing the global
// via a wl_registry.global_remove event. Upon receiving this event, the
// client should destroy any matching wp_drm_lease_device_v1 object.
//
// To destroy a wp_drm_lease_device_v1 object, the client must first issue
// a release request. Upon receiving this request, the compositor will
// immediately send a released event and destroy the object. The client must
// continue to process and discard drm_fd and connector events until it
// receives the released event. Upon receiving the released event, the
// client can safely cleanup any client-side resources.
//
// Warning! The protocol described in this file is currently in the testing
// phase. Backward compatible changes may be added together with the
// corresponding interface version bump. Backward incompatible changes can
// only be done by creating a new major version of the extension.
type DrmLeaseDeviceV1 wl.Object

type DrmLeaseDeviceV1Listener struct {
	// # Open a non-master fd for this DRM node
	//
	// The compositor will send this event when the wp_drm_lease_device_v1
	// global is bound, although there are no guarantees as to how long this
	// takes - the compositor might need to wait until regaining DRM master.
	// The included fd is a non-master DRM file descriptor opened for this
	// device and the compositor must not authenticate it.
	// The purpose of this event is to give the client the ability to
	// query DRM and discover information which may help them pick the
	// appropriate DRM device or select the appropriate connectors therein.
	DrmFd func(data any, self DrmLeaseDeviceV1, fd int) error

	// # Advertise connectors available for leases
	//
	// The compositor will use this event to advertise connectors available for
	// lease by clients. This object may be passed into a lease request to
	// indicate the client would like to lease that connector, see
	// wp_drm_lease_request_v1.request_connector for details. While the
	// compositor will make a best effort to not send disconnected connectors,
	// no guarantees can be made.
	//
	// The compositor must send the drm_fd event before sending connectors.
	// After the drm_fd event it will send all available connectors but may
	// send additional connectors at any time.
	Connector func(data any, self DrmLeaseDeviceV1, id DrmLeaseConnectorV1) error

	// # Signals grouping of connectors
	//
	// The compositor will send this event to indicate that it has sent all
	// currently available connectors after the client binds to the global or
	// when it updates the connector list, for example on hotplug, drm master
	// change or when a leased connector becomes available again. It will
	// similarly send this event to group wp_drm_lease_connector_v1.withdrawn
	// events of connectors of this device.
	Done func(data any, self DrmLeaseDeviceV1) error

	// # The compositor has finished using the device
	//
	// This event is sent in response to the release request and indicates
	// that the compositor is done sending connector events.
	// The compositor will destroy this object immediately after sending the
	// event and it will become invalid. The client should release any
	// resources associated with this device after receiving this event.
	Released func(data any, self DrmLeaseDeviceV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var DrmLeaseDeviceV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchDrmLeaseDeviceV1DrmFd, dispatchDrmLeaseDeviceV1Connector, dispatchDrmLeaseDeviceV1Done, dispatchDrmLeaseDeviceV1Released},
	NumFd:    []int{1, 0, 0, 0},
	Name:     "wp_drm_lease_device_v1",
}

// Destroy renders the DrmLeaseDeviceV1 inert and prepares to recycle its ID.
func (o *DrmLeaseDeviceV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

// SetListener sets the event listener for the DrmLeaseDeviceV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *DrmLeaseDeviceV1) SetListener(listener DrmLeaseDeviceV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchDrmLeaseDeviceV1DrmFd(O wl.Object, M wl.Message) error {
	fd := M.ReadFd()

	L, K := O.GetListener().(DrmLeaseDeviceV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "drm_fd", fd)
		return nil
	}

	F := L.DrmFd
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "drm_fd", fd)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DrmLeaseDeviceV1(O), fd)
	}
	return R
}

func dispatchDrmLeaseDeviceV1Connector(O wl.Object, M wl.Message) error {
	id, err := M.ReadNewId(O, &DrmLeaseConnectorV1Interface)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(DrmLeaseDeviceV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "connector", wl.NewId(id))
		return nil
	}

	F := L.Connector
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "connector", wl.NewId(id))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DrmLeaseDeviceV1(O), DrmLeaseConnectorV1(id))
	}
	return R
}

func dispatchDrmLeaseDeviceV1Done(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(DrmLeaseDeviceV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "done")
		return nil
	}

	F := L.Done
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "done")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DrmLeaseDeviceV1(O))
	}
	return R
}

func dispatchDrmLeaseDeviceV1Released(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(DrmLeaseDeviceV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "released")
		return nil
	}

	F := L.Released
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "released")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DrmLeaseDeviceV1(O))
	}
	O.Destroy()

	return R
}

// # Create a lease request object
//
// Creates a lease request object.
//
// See the documentation for wp_drm_lease_request_v1 for details.
func (S *DrmLeaseDeviceV1) CreateLeaseRequest() DrmLeaseRequestV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &DrmLeaseRequestV1Interface)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_lease_request", wl.NewId(R))
	}
	return DrmLeaseRequestV1(R)
}

// # Release this object
//
// Indicates the client no longer wishes to use this object. In response
// the compositor will immediately send the released event and destroy
// this object. It can however not guarantee that the client won't receive
// connector events before the released event. The client must not send any
// requests after this one, doing so will raise a wl_display error.
// Existing connectors, lease request and leases will not be affected.
func (S *DrmLeaseDeviceV1) Release() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "release")
	}
}

// # A leasable DRM connector
//
// Represents a DRM connector which is available for lease. These objects are
// created via wp_drm_lease_device_v1.connector events, and should be passed
// to lease requests via wp_drm_lease_request_v1.request_connector.
// Immediately after the wp_drm_lease_connector_v1 object is created the
// compositor will send a name, a description, a connector_id and a done
// event. When the description is updated the compositor will send a
// description event followed by a done event.
type DrmLeaseConnectorV1 wl.Object

type DrmLeaseConnectorV1Listener struct {
	// # Name
	//
	// The compositor sends this event once the connector is created to
	// indicate the name of this connector. This will not change for the
	// duration of the Wayland session, but is not guaranteed to be consistent
	// between sessions.
	//
	// If the compositor supports wl_output version 4 and this connector
	// corresponds to a wl_output, the compositor should use the same name as
	// for the wl_output.
	Name func(data any, self DrmLeaseConnectorV1, name string) error

	// # Description
	//
	// The compositor sends this event once the connector is created to provide
	// a human-readable description for this connector, which may be presented
	// to the user. The compositor may send this event multiple times over the
	// lifetime of this object to reflect changes in the description.
	Description func(data any, self DrmLeaseConnectorV1, description string) error

	// # Connector_id
	//
	// The compositor sends this event once the connector is created to
	// indicate the DRM object ID which represents the underlying connector
	// that is being offered. Note that the final lease may include additional
	// object IDs, such as CRTCs and planes.
	ConnectorId func(data any, self DrmLeaseConnectorV1, connectorId uint32) error

	// # All properties have been sent
	//
	// This event is sent after all properties of a connector have been sent.
	// This allows changes to the properties to be seen as atomic even if they
	// happen via multiple events.
	Done func(data any, self DrmLeaseConnectorV1) error

	// # Lease offer withdrawn
	//
	// Sent to indicate that the compositor will no longer honor requests for
	// DRM leases which include this connector. The client may still issue a
	// lease request including this connector, but the compositor will send
	// wp_drm_lease_v1.finished without issuing a lease fd. Compositors are
	// encouraged to send this event when they lose access to connector, for
	// example when the connector is hot-unplugged, when the connector gets
	// leased to a client or when the compositor loses DRM master.
	//
	// If a client holds a lease for the connector, the status of the lease
	// remains the same. The client should destroy the object after receiving
	// this event.
	Withdrawn func(data any, self DrmLeaseConnectorV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var DrmLeaseConnectorV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchDrmLeaseConnectorV1Name, dispatchDrmLeaseConnectorV1Description, dispatchDrmLeaseConnectorV1ConnectorId, dispatchDrmLeaseConnectorV1Done, dispatchDrmLeaseConnectorV1Withdrawn},
	NumFd:    []int{0, 0, 0, 0, 0},
	Name:     "wp_drm_lease_connector_v1",
}

// SetListener sets the event listener for the DrmLeaseConnectorV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *DrmLeaseConnectorV1) SetListener(listener DrmLeaseConnectorV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchDrmLeaseConnectorV1Name(O wl.Object, M wl.Message) error {
	name, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(DrmLeaseConnectorV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "name", name)
		return nil
	}

	F := L.Name
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "name", name)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DrmLeaseConnectorV1(O), name)
	}
	return R
}

func dispatchDrmLeaseConnectorV1Description(O wl.Object, M wl.Message) error {
	description, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(DrmLeaseConnectorV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "description", description)
		return nil
	}

	F := L.Description
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "description", description)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DrmLeaseConnectorV1(O), description)
	}
	return R
}

func dispatchDrmLeaseConnectorV1ConnectorId(O wl.Object, M wl.Message) error {
	connectorId, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(DrmLeaseConnectorV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "connector_id", connectorId)
		return nil
	}

	F := L.ConnectorId
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "connector_id", connectorId)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DrmLeaseConnectorV1(O), connectorId)
	}
	return R
}

func dispatchDrmLeaseConnectorV1Done(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(DrmLeaseConnectorV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "done")
		return nil
	}

	F := L.Done
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "done")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DrmLeaseConnectorV1(O))
	}
	return R
}

func dispatchDrmLeaseConnectorV1Withdrawn(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(DrmLeaseConnectorV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "withdrawn")
		return nil
	}

	F := L.Withdrawn
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "withdrawn")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DrmLeaseConnectorV1(O))
	}
	return R
}

// # Destroy connector
//
// The client may send this request to indicate that it will not use this
// connector. Clients are encouraged to send this after receiving the
// "withdrawn" event so that the server can release the resources
// associated with this connector offer. Neither existing lease requests
// nor leases will be affected.
func (S *DrmLeaseConnectorV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # DRM lease request
//
// A client that wishes to lease DRM resources will attach the list of
// connectors advertised with wp_drm_lease_device_v1.connector that they
// wish to lease, then use wp_drm_lease_request_v1.submit to submit the
// request.
type DrmLeaseRequestV1 wl.Object

// Note: Do not modify this variable.
var DrmLeaseRequestV1Interface = wl.Interface{
	ErrorStr: errorStrDrmLeaseRequestV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_drm_lease_request_v1",
}

// Destroy renders the DrmLeaseRequestV1 inert and prepares to recycle its ID.
func (o *DrmLeaseRequestV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

func errorStrDrmLeaseRequestV1(code uint32) string {
	return DrmLeaseRequestV1Error(code).String()
}

type DrmLeaseRequestV1Error int32

const (
	DrmLeaseRequestV1ErrorWrongDevice        DrmLeaseRequestV1Error = 0 // Requested a connector from a different lease device
	DrmLeaseRequestV1ErrorDuplicateConnector DrmLeaseRequestV1Error = 1 // Requested a connector twice
	DrmLeaseRequestV1ErrorEmptyLease         DrmLeaseRequestV1Error = 2 // Requested a lease without requesting a connector
)

const strDrmLeaseRequestV1Error = "wrong_deviceduplicate_connectorempty_lease"

var idxDrmLeaseRequestV1Error = [...]uint8{0, 12, 31, 42}

func (v DrmLeaseRequestV1Error) String() string {
	if v < 0 || v >= DrmLeaseRequestV1Error(len(idxDrmLeaseRequestV1Error)-1) {
		return fmt.Sprintf("DrmLeaseRequestV1Error(%d)", v)
	}
	return strDrmLeaseRequestV1Error[idxDrmLeaseRequestV1Error[v]:idxDrmLeaseRequestV1Error[v+1]]
}

// # Request a connector for this lease
//
// Indicates that the client would like to lease the given connector.
// This is only used as a suggestion, the compositor may choose to
// include any resources in the lease it issues, or change the set of
// leased resources at any time. Compositors are however encouraged to
// include the requested connector and other resources necessary
// to drive the connected output in the lease.
//
// Requesting a connector that was created from a different lease device
// than this lease request raises the wrong_device error. Requesting a
// connector twice will raise the duplicate_connector error.
func (S *DrmLeaseRequestV1) RequestConnector(connector DrmLeaseConnectorV1) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(connector), false)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "request_connector", wl.Object(connector))
	}
}

// # Submit the lease request
//
// Submits the lease request and creates a new wp_drm_lease_v1 object.
// After calling submit the compositor will immediately destroy this
// object, issuing any more requests will cause a wl_display error.
// The compositor doesn't make any guarantees about the events of the
// lease object, clients cannot expect an immediate response.
// Not requesting any connectors before submitting the lease request
// will raise the empty_lease error.
func (S *DrmLeaseRequestV1) Submit() DrmLeaseV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &DrmLeaseV1Interface)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "submit", wl.NewId(R))
	}
	O.Destroy()
	return DrmLeaseV1(R)
}

// # A DRM lease
//
// A DRM lease object is used to transfer the DRM file descriptor to the
// client and manage the lifetime of the lease.
//
// Some time after the wp_drm_lease_v1 object is created, the compositor
// will reply with the lease request's result. If the lease request is
// granted, the compositor will send a lease_fd event. If the lease request
// is denied, the compositor will send a finished event without a lease_fd
// event.
type DrmLeaseV1 wl.Object

type DrmLeaseV1Listener struct {
	// # Shares the DRM file descriptor
	//
	// This event returns a file descriptor suitable for use with DRM-related
	// ioctls. The client should use drmModeGetLease to enumerate the DRM
	// objects which have been leased to them. The compositor guarantees it
	// will not use the leased DRM objects itself until it sends the finished
	// event. If the compositor cannot or will not grant a lease for the
	// requested connectors, it will not send this event, instead sending the
	// finished event.
	//
	// The compositor will send this event at most once during this objects
	// lifetime.
	LeaseFd func(data any, self DrmLeaseV1, leasedFd int) error

	// # Sent when the lease has been revoked
	//
	// The compositor uses this event to either reject a lease request, or if
	// it previously sent a lease_fd, to notify the client that the lease has
	// been revoked. If the client requires a new lease, they should destroy
	// this object and submit a new lease request. The compositor will send
	// no further events for this object after sending the finish event.
	// Compositors should revoke the lease when any of the leased resources
	// become unavailable, namely when a hot-unplug occurs or when the
	// compositor loses DRM master. Compositors may advertise the connector
	// for leasing again, if the resource is available, by sending the
	// connector event through the wp_drm_lease_device_v1 interface.
	Finished func(data any, self DrmLeaseV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var DrmLeaseV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchDrmLeaseV1LeaseFd, dispatchDrmLeaseV1Finished},
	NumFd:    []int{1, 0},
	Name:     "wp_drm_lease_v1",
}

// SetListener sets the event listener for the DrmLeaseV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *DrmLeaseV1) SetListener(listener DrmLeaseV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchDrmLeaseV1LeaseFd(O wl.Object, M wl.Message) error {
	leasedFd := M.ReadFd()

	L, K := O.GetListener().(DrmLeaseV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "lease_fd", leasedFd)
		return nil
	}

	F := L.LeaseFd
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "lease_fd", leasedFd)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), DrmLeaseV1(O), leasedFd)
	}
	return R
}

func dispatchDrmLeaseV1Finished(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(DrmLeaseV1Listener)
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
		R = F(O.GetData(), DrmLeaseV1(O))
	}
	return R
}

// # Destroys the lease object
//
// The client should send this to indicate that it no longer wishes to use
// this lease. The compositor should use drmModeRevokeLease on the
// appropriate file descriptor, if necessary.
//
// Upon destruction, the compositor should advertise the connector for
// leasing again by sending the connector event through the
// wp_drm_lease_device_v1 interface.
func (S *DrmLeaseV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
