// Copyright 2014 © Stephen "Lyude" Chandler Paul
// Copyright 2015-2016 © Red Hat, Inc.
//
// Permission is hereby granted, free of charge, to any person
// obtaining a copy of this software and associated documentation files
// (the "Software"), to deal in the Software without restriction,
// including without limitation the rights to use, copy, modify, merge,
// publish, distribute, sublicense, and/or sell copies of the Software,
// and to permit persons to whom the Software is furnished to do so,
// subject to the following conditions:
//
// The above copyright notice and this permission notice (including the
// next paragraph) shall be included in all copies or substantial
// portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
// EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
// MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND
// NONINFRINGEMENT.  IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS
// BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN
// ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN
// CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package zwp

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Controller object for graphic tablet devices
//
// An object that provides access to the graphics tablets available on this
// system. All tablets are associated with a seat, to get access to the
// actual tablets, use wp_tablet_manager.get_tablet_seat.
type TabletManagerV1 wl.Object

// Note: Do not modify this variable.
var TabletManagerV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_tablet_manager_v1",
}

// # Get the tablet seat
//
// Get the wp_tablet_seat object for the given seat. This object
// provides access to all graphics tablets in this seat.
func (S *TabletManagerV1) GetTabletSeat(seat wl.Seat) TabletSeatV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &TabletSeatV1Interface)
	M.WriteObject(wl.Object(seat), false)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_tablet_seat", wl.NewId(R), wl.Object(seat))
	}
	return TabletSeatV1(R)
}

// # Release the memory for the tablet manager object
//
// Destroy the wp_tablet_manager object. Objects created from this
// object are unaffected and should be destroyed separately.
func (S *TabletManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Controller object for graphic tablet devices of a seat
//
// An object that provides access to the graphics tablets available on this
// seat. After binding to this interface, the compositor sends a set of
// wp_tablet_seat.tablet_added and wp_tablet_seat.tool_added events.
type TabletSeatV1 wl.Object

type TabletSeatV1Listener struct {
	// # New device notification
	//
	// This event is sent whenever a new tablet becomes available on this
	// seat. This event only provides the object id of the tablet, any
	// static information about the tablet (device name, vid/pid, etc.) is
	// sent through the wp_tablet interface.
	TabletAdded func(data any, id TabletV1)

	// # A new tool has been used with a tablet
	//
	// This event is sent whenever a tool that has not previously been used
	// with a tablet comes into use. This event only provides the object id
	// of the tool; any static information about the tool (capabilities,
	// type, etc.) is sent through the wp_tablet_tool interface.
	ToolAdded func(data any, id TabletToolV1)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var TabletSeatV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTabletSeatV1TabletAdded, dispatchTabletSeatV1ToolAdded},
	NumFd:    []int{0, 0},
	Name:     "zwp_tablet_seat_v1",
}

// SetListener sets the event listener for the TabletSeatV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TabletSeatV1) SetListener(listener TabletSeatV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchTabletSeatV1TabletAdded(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletSeatV1Listener).TabletAdded
	if F == nil {
		return fmt.Errorf("TabletSeatV1.TabletAdded has nil callback")
	}

	id, err := M.ReadNewId(O, &TabletV1Interface)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "tablet_added", wl.NewId(id))
	}
	F(O.GetData(), TabletV1(id))
	return nil
}

func dispatchTabletSeatV1ToolAdded(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletSeatV1Listener).ToolAdded
	if F == nil {
		return fmt.Errorf("TabletSeatV1.ToolAdded has nil callback")
	}

	id, err := M.ReadNewId(O, &TabletToolV1Interface)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "tool_added", wl.NewId(id))
	}
	F(O.GetData(), TabletToolV1(id))
	return nil
}

// # Release the memory for the tablet seat object
//
// Destroy the wp_tablet_seat object. Objects created from this
// object are unaffected and should be destroyed separately.
func (S *TabletSeatV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # A physical tablet tool
//
// An object that represents a physical tool that has been, or is
// currently in use with a tablet in this seat. Each wp_tablet_tool
// object stays valid until the client destroys it; the compositor
// reuses the wp_tablet_tool object to indicate that the object's
// respective physical tool has come into proximity of a tablet again.
//
// A wp_tablet_tool object's relation to a physical tool depends on the
// tablet's ability to report serial numbers. If the tablet supports
// this capability, then the object represents a specific physical tool
// and can be identified even when used on multiple tablets.
//
// A tablet tool has a number of static characteristics, e.g. tool type,
// hardware_serial and capabilities. These capabilities are sent in an
// event sequence after the wp_tablet_seat.tool_added event before any
// actual events from this tool. This initial event sequence is
// terminated by a wp_tablet_tool.done event.
//
// Tablet tool events are grouped by wp_tablet_tool.frame events.
// Any events received before a wp_tablet_tool.frame event should be
// considered part of the same hardware state change.
type TabletToolV1 wl.Object

type TabletToolV1Listener struct {
	// # Tool type
	//
	// The tool type is the high-level type of the tool and usually decides
	// the interaction expected from this tool.
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet_tool.done event.
	Type func(data any, toolType TabletToolV1Type)

	// # Unique hardware serial number of the tool
	//
	// If the physical tool can be identified by a unique 64-bit serial
	// number, this event notifies the client of this serial number.
	//
	// If multiple tablets are available in the same seat and the tool is
	// uniquely identifiable by the serial number, that tool may move
	// between tablets.
	//
	// Otherwise, if the tool has no serial number and this event is
	// missing, the tool is tied to the tablet it first comes into
	// proximity with. Even if the physical tool is used on multiple
	// tablets, separate wp_tablet_tool objects will be created, one per
	// tablet.
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet_tool.done event.
	HardwareSerial func(data any, hardwareSerialHi uint32, hardwareSerialLo uint32)

	// # Hardware id notification in Wacom's format
	//
	// This event notifies the client of a hardware id available on this tool.
	//
	// The hardware id is a device-specific 64-bit id that provides extra
	// information about the tool in use, beyond the wl_tool.type
	// enumeration. The format of the id is specific to tablets made by
	// Wacom Inc. For example, the hardware id of a Wacom Grip
	// Pen (a stylus) is 0x802.
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet_tool.done event.
	HardwareIdWacom func(data any, hardwareIdHi uint32, hardwareIdLo uint32)

	// # Tool capability notification
	//
	// This event notifies the client of any capabilities of this tool,
	// beyond the main set of x/y axes and tip up/down detection.
	//
	// One event is sent for each extra capability available on this tool.
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet_tool.done event.
	Capability func(data any, capability TabletToolV1Capability)

	// # Tool description events sequence complete
	//
	// This event signals the end of the initial burst of descriptive
	// events. A client may consider the static description of the tool to
	// be complete and finalize initialization of the tool.
	Done func(data any)

	// # Tool removed
	//
	// This event is sent when the tool is removed from the system and will
	// send no further events. Should the physical tool come back into
	// proximity later, a new wp_tablet_tool object will be created.
	//
	// It is compositor-dependent when a tool is removed. A compositor may
	// remove a tool on proximity out, tablet removal or any other reason.
	// A compositor may also keep a tool alive until shutdown.
	//
	// If the tool is currently in proximity, a proximity_out event will be
	// sent before the removed event. See wp_tablet_tool.proximity_out for
	// the handling of any buttons logically down.
	//
	// When this event is received, the client must wp_tablet_tool.destroy
	// the object.
	Removed func(data any)

	// # Proximity in event
	//
	// Notification that this tool is focused on a certain surface.
	//
	// This event can be received when the tool has moved from one surface to
	// another, or when the tool has come back into proximity above the
	// surface.
	//
	// If any button is logically down when the tool comes into proximity,
	// the respective button event is sent after the proximity_in event but
	// within the same frame as the proximity_in event.
	ProximityIn func(data any, serial uint32, tablet TabletV1, surface wl.Surface)

	// # Proximity out event
	//
	// Notification that this tool has either left proximity, or is no
	// longer focused on a certain surface.
	//
	// When the tablet tool leaves proximity of the tablet, button release
	// events are sent for each button that was held down at the time of
	// leaving proximity. These events are sent before the proximity_out
	// event but within the same wp_tablet.frame.
	//
	// If the tool stays within proximity of the tablet, but the focus
	// changes from one surface to another, a button release event may not
	// be sent until the button is actually released or the tool leaves the
	// proximity of the tablet.
	ProximityOut func(data any)

	// # Tablet tool is making contact
	//
	// Sent whenever the tablet tool comes in contact with the surface of the
	// tablet.
	//
	// If the tool is already in contact with the tablet when entering the
	// input region, the client owning said region will receive a
	// wp_tablet.proximity_in event, followed by a wp_tablet.down
	// event and a wp_tablet.frame event.
	//
	// Note that this event describes logical contact, not physical
	// contact. On some devices, a compositor may not consider a tool in
	// logical contact until a minimum physical pressure threshold is
	// exceeded.
	Down func(data any, serial uint32)

	// # Tablet tool is no longer making contact
	//
	// Sent whenever the tablet tool stops making contact with the surface of
	// the tablet, or when the tablet tool moves out of the input region
	// and the compositor grab (if any) is dismissed.
	//
	// If the tablet tool moves out of the input region while in contact
	// with the surface of the tablet and the compositor does not have an
	// ongoing grab on the surface, the client owning said region will
	// receive a wp_tablet.up event, followed by a wp_tablet.proximity_out
	// event and a wp_tablet.frame event. If the compositor has an ongoing
	// grab on this device, this event sequence is sent whenever the grab
	// is dismissed in the future.
	//
	// Note that this event describes logical contact, not physical
	// contact. On some devices, a compositor may not consider a tool out
	// of logical contact until physical pressure falls below a specific
	// threshold.
	Up func(data any)

	// # Motion event
	//
	// Sent whenever a tablet tool moves.
	Motion func(data any, x float64, y float64)

	// # Pressure change event
	//
	// Sent whenever the pressure axis on a tool changes. The value of this
	// event is normalized to a value between 0 and 65535.
	//
	// Note that pressure may be nonzero even when a tool is not in logical
	// contact. See the down and up events for more details.
	Pressure func(data any, pressure uint32)

	// # Distance change event
	//
	// Sent whenever the distance axis on a tool changes. The value of this
	// event is normalized to a value between 0 and 65535.
	//
	// Note that distance may be nonzero even when a tool is not in logical
	// contact. See the down and up events for more details.
	Distance func(data any, distance uint32)

	// # Tilt change event
	//
	// Sent whenever one or both of the tilt axes on a tool change. Each tilt
	// value is in 0.01 of a degree, relative to the z-axis of the tablet.
	// The angle is positive when the top of a tool tilts along the
	// positive x or y axis.
	Tilt func(data any, tiltX int32, tiltY int32)

	// # Z-rotation change event
	//
	// Sent whenever the z-rotation axis on the tool changes. The
	// rotation value is in 0.01 of a degree clockwise from the tool's
	// logical neutral position.
	Rotation func(data any, degrees int32)

	// # Slider position change event
	//
	// Sent whenever the slider position on the tool changes. The
	// value is normalized between -65535 and 65535, with 0 as the logical
	// neutral position of the slider.
	//
	// The slider is available on e.g. the Wacom Airbrush tool.
	Slider func(data any, position int32)

	// # Wheel delta event
	//
	// Sent whenever the wheel on the tool emits an event. This event
	// contains two values for the same axis change. The degrees value is
	// in 0.01 of a degree in the same orientation as the
	// wl_pointer.vertical_scroll axis. The clicks value is in discrete
	// logical clicks of the mouse wheel. This value may be zero if the
	// movement of the wheel was less than one logical click.
	//
	// Clients should choose either value and avoid mixing degrees and
	// clicks. The compositor may accumulate values smaller than a logical
	// click and emulate click events when a certain threshold is met.
	// Thus, wl_tablet_tool.wheel events with non-zero clicks values may
	// have different degrees values.
	Wheel func(data any, degrees int32, clicks int32)

	// # Button event
	//
	// Sent whenever a button on the tool is pressed or released.
	//
	// If a button is held down when the tool moves in or out of proximity,
	// button events are generated by the compositor. See
	// wp_tablet_tool.proximity_in and wp_tablet_tool.proximity_out for
	// details.
	Button func(data any, serial uint32, button uint32, state TabletToolV1ButtonState)

	// # Frame event
	//
	// Marks the end of a series of axis and/or button updates from the
	// tablet. The Wayland protocol requires axis updates to be sent
	// sequentially, however all events within a frame should be considered
	// one hardware event.
	Frame func(data any, time uint32)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var TabletToolV1Interface = wl.Interface{
	ErrorStr: errorStrTabletToolV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTabletToolV1Type, dispatchTabletToolV1HardwareSerial, dispatchTabletToolV1HardwareIdWacom, dispatchTabletToolV1Capability, dispatchTabletToolV1Done, dispatchTabletToolV1Removed, dispatchTabletToolV1ProximityIn, dispatchTabletToolV1ProximityOut, dispatchTabletToolV1Down, dispatchTabletToolV1Up, dispatchTabletToolV1Motion, dispatchTabletToolV1Pressure, dispatchTabletToolV1Distance, dispatchTabletToolV1Tilt, dispatchTabletToolV1Rotation, dispatchTabletToolV1Slider, dispatchTabletToolV1Wheel, dispatchTabletToolV1Button, dispatchTabletToolV1Frame},
	NumFd:    []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	Name:     "zwp_tablet_tool_v1",
}

func errorStrTabletToolV1(code uint32) string {
	return TabletToolV1Error(code).String()
}

// SetListener sets the event listener for the TabletToolV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TabletToolV1) SetListener(listener TabletToolV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

// # A physical tool type
//
// Describes the physical type of a tool. The physical type of a tool
// generally defines its base usage.
//
// The mouse tool represents a mouse-shaped tool that is not a relative
// device but bound to the tablet's surface, providing absolute
// coordinates.
//
// The lens tool is a mouse-shaped tool with an attached lens to
// provide precision focus.
type TabletToolV1Type int32

const (
	TabletToolV1TypePen      TabletToolV1Type = 0x140 // Pen
	TabletToolV1TypeEraser   TabletToolV1Type = 0x141 // Eraser
	TabletToolV1TypeBrush    TabletToolV1Type = 0x142 // Brush
	TabletToolV1TypePencil   TabletToolV1Type = 0x143 // Pencil
	TabletToolV1TypeAirbrush TabletToolV1Type = 0x144 // Airbrush
	TabletToolV1TypeFinger   TabletToolV1Type = 0x145 // Finger
	TabletToolV1TypeMouse    TabletToolV1Type = 0x146 // Mouse
	TabletToolV1TypeLens     TabletToolV1Type = 0x147 // Lens
)

const strTabletToolV1Type = "peneraserbrushpencilairbrushfingermouselens"

var mapTabletToolV1Type = map[TabletToolV1Type]string{0x140: strTabletToolV1Type[0:3], 0x141: strTabletToolV1Type[3:9], 0x142: strTabletToolV1Type[9:14], 0x143: strTabletToolV1Type[14:20], 0x144: strTabletToolV1Type[20:28], 0x145: strTabletToolV1Type[28:34], 0x146: strTabletToolV1Type[34:39], 0x147: strTabletToolV1Type[39:43]}

func (v TabletToolV1Type) String() string {
	if str, ok := mapTabletToolV1Type[v]; ok {
		return str
	}
	return fmt.Sprintf("TabletToolV1Type(%d)", v)
}

// # Capability flags for a tool
//
// Describes extra capabilities on a tablet.
//
// Any tool must provide x and y values, extra axes are
// device-specific.
type TabletToolV1Capability int32

const (
	TabletToolV1CapabilityTilt     TabletToolV1Capability = 1 // Tilt axes
	TabletToolV1CapabilityPressure TabletToolV1Capability = 2 // Pressure axis
	TabletToolV1CapabilityDistance TabletToolV1Capability = 3 // Distance axis
	TabletToolV1CapabilityRotation TabletToolV1Capability = 4 // Z-rotation axis
	TabletToolV1CapabilitySlider   TabletToolV1Capability = 5 // Slider axis
	TabletToolV1CapabilityWheel    TabletToolV1Capability = 6 // Wheel axis
)

const strTabletToolV1Capability = "tiltpressuredistancerotationsliderwheel"

var mapTabletToolV1Capability = map[TabletToolV1Capability]string{1: strTabletToolV1Capability[0:4], 2: strTabletToolV1Capability[4:12], 3: strTabletToolV1Capability[12:20], 4: strTabletToolV1Capability[20:28], 5: strTabletToolV1Capability[28:34], 6: strTabletToolV1Capability[34:39]}

func (v TabletToolV1Capability) String() string {
	if str, ok := mapTabletToolV1Capability[v]; ok {
		return str
	}
	return fmt.Sprintf("TabletToolV1Capability(%d)", v)
}

// # Physical button state
//
// Describes the physical state of a button that produced the button event.
type TabletToolV1ButtonState int32

const (
	TabletToolV1ButtonStateReleased TabletToolV1ButtonState = 0 // Button is not pressed
	TabletToolV1ButtonStatePressed  TabletToolV1ButtonState = 1 // Button is pressed
)

const strTabletToolV1ButtonState = "releasedpressed"

var idxTabletToolV1ButtonState = [...]uint8{0, 8, 15}

func (v TabletToolV1ButtonState) String() string {
	if v < 0 || v >= TabletToolV1ButtonState(len(idxTabletToolV1ButtonState)-1) {
		return fmt.Sprintf("TabletToolV1ButtonState(%d)", v)
	}
	return strTabletToolV1ButtonState[idxTabletToolV1ButtonState[v]:idxTabletToolV1ButtonState[v+1]]
}

type TabletToolV1Error int32

const (
	TabletToolV1ErrorRole TabletToolV1Error = 0 // Given wl_surface has another role
)

const strTabletToolV1Error = "role"

var idxTabletToolV1Error = [...]uint8{0, 4}

func (v TabletToolV1Error) String() string {
	if v < 0 || v >= TabletToolV1Error(len(idxTabletToolV1Error)-1) {
		return fmt.Sprintf("TabletToolV1Error(%d)", v)
	}
	return strTabletToolV1Error[idxTabletToolV1Error[v]:idxTabletToolV1Error[v+1]]
}

func dispatchTabletToolV1Type(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Type
	if F == nil {
		return fmt.Errorf("TabletToolV1.Type has nil callback")
	}

	toolType, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "type", uint32(toolType))
	}
	F(O.GetData(), TabletToolV1Type(toolType))
	return nil
}

func dispatchTabletToolV1HardwareSerial(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).HardwareSerial
	if F == nil {
		return fmt.Errorf("TabletToolV1.HardwareSerial has nil callback")
	}

	hardwareSerialHi, err := M.ReadUint()
	if err != nil {
		return err
	}
	hardwareSerialLo, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "hardware_serial", hardwareSerialHi, hardwareSerialLo)
	}
	F(O.GetData(), hardwareSerialHi, hardwareSerialLo)
	return nil
}

func dispatchTabletToolV1HardwareIdWacom(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).HardwareIdWacom
	if F == nil {
		return fmt.Errorf("TabletToolV1.HardwareIdWacom has nil callback")
	}

	hardwareIdHi, err := M.ReadUint()
	if err != nil {
		return err
	}
	hardwareIdLo, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "hardware_id_wacom", hardwareIdHi, hardwareIdLo)
	}
	F(O.GetData(), hardwareIdHi, hardwareIdLo)
	return nil
}

func dispatchTabletToolV1Capability(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Capability
	if F == nil {
		return fmt.Errorf("TabletToolV1.Capability has nil callback")
	}

	capability, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "capability", uint32(capability))
	}
	F(O.GetData(), TabletToolV1Capability(capability))
	return nil
}

func dispatchTabletToolV1Done(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Done
	if F == nil {
		return fmt.Errorf("TabletToolV1.Done has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletToolV1Removed(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Removed
	if F == nil {
		return fmt.Errorf("TabletToolV1.Removed has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletToolV1ProximityIn(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).ProximityIn
	if F == nil {
		return fmt.Errorf("TabletToolV1.ProximityIn has nil callback")
	}

	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	tablet, err := M.ReadObject(O.GetDisplay(), false)
	if err != nil {
		return err
	}
	surface, err := M.ReadObject(O.GetDisplay(), false)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "proximity_in", serial, wl.Object(tablet), wl.Object(surface))
	}
	F(O.GetData(), serial, TabletV1(tablet), wl.Surface(surface))
	return nil
}

func dispatchTabletToolV1ProximityOut(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).ProximityOut
	if F == nil {
		return fmt.Errorf("TabletToolV1.ProximityOut has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletToolV1Down(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Down
	if F == nil {
		return fmt.Errorf("TabletToolV1.Down has nil callback")
	}

	serial, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "down", serial)
	}
	F(O.GetData(), serial)
	return nil
}

func dispatchTabletToolV1Up(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Up
	if F == nil {
		return fmt.Errorf("TabletToolV1.Up has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletToolV1Motion(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Motion
	if F == nil {
		return fmt.Errorf("TabletToolV1.Motion has nil callback")
	}

	x, err := M.ReadFixed()
	if err != nil {
		return err
	}
	y, err := M.ReadFixed()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "motion", x, y)
	}
	F(O.GetData(), x, y)
	return nil
}

func dispatchTabletToolV1Pressure(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Pressure
	if F == nil {
		return fmt.Errorf("TabletToolV1.Pressure has nil callback")
	}

	pressure, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "pressure", pressure)
	}
	F(O.GetData(), pressure)
	return nil
}

func dispatchTabletToolV1Distance(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Distance
	if F == nil {
		return fmt.Errorf("TabletToolV1.Distance has nil callback")
	}

	distance, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "distance", distance)
	}
	F(O.GetData(), distance)
	return nil
}

func dispatchTabletToolV1Tilt(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Tilt
	if F == nil {
		return fmt.Errorf("TabletToolV1.Tilt has nil callback")
	}

	tiltX, err := M.ReadInt()
	if err != nil {
		return err
	}
	tiltY, err := M.ReadInt()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "tilt", tiltX, tiltY)
	}
	F(O.GetData(), tiltX, tiltY)
	return nil
}

func dispatchTabletToolV1Rotation(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Rotation
	if F == nil {
		return fmt.Errorf("TabletToolV1.Rotation has nil callback")
	}

	degrees, err := M.ReadInt()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "rotation", degrees)
	}
	F(O.GetData(), degrees)
	return nil
}

func dispatchTabletToolV1Slider(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Slider
	if F == nil {
		return fmt.Errorf("TabletToolV1.Slider has nil callback")
	}

	position, err := M.ReadInt()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "slider", position)
	}
	F(O.GetData(), position)
	return nil
}

func dispatchTabletToolV1Wheel(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Wheel
	if F == nil {
		return fmt.Errorf("TabletToolV1.Wheel has nil callback")
	}

	degrees, err := M.ReadInt()
	if err != nil {
		return err
	}
	clicks, err := M.ReadInt()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "wheel", degrees, clicks)
	}
	F(O.GetData(), degrees, clicks)
	return nil
}

func dispatchTabletToolV1Button(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Button
	if F == nil {
		return fmt.Errorf("TabletToolV1.Button has nil callback")
	}

	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	button, err := M.ReadUint()
	if err != nil {
		return err
	}
	state, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "button", serial, button, uint32(state))
	}
	F(O.GetData(), serial, button, TabletToolV1ButtonState(state))
	return nil
}

func dispatchTabletToolV1Frame(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV1Listener).Frame
	if F == nil {
		return fmt.Errorf("TabletToolV1.Frame has nil callback")
	}

	time, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "frame", time)
	}
	F(O.GetData(), time)
	return nil
}

// # Set the tablet tool's surface
//
// Sets the surface of the cursor used for this tool on the given
// tablet. This request only takes effect if the tool is in proximity
// of one of the requesting client's surfaces or the surface parameter
// is the current pointer surface. If there was a previous surface set
// with this request it is replaced. If surface is NULL, the cursor
// image is hidden.
//
// The parameters hotspot_x and hotspot_y define the position of the
// pointer surface relative to the pointer location. Its top-left corner
// is always at (x, y) - (hotspot_x, hotspot_y), where (x, y) are the
// coordinates of the pointer location, in surface-local coordinates.
//
// On surface.attach requests to the pointer surface, hotspot_x and
// hotspot_y are decremented by the x and y parameters passed to the
// request. Attach must be confirmed by wl_surface.commit as usual.
//
// The hotspot can also be updated by passing the currently set pointer
// surface to this request with new values for hotspot_x and hotspot_y.
//
// The current and pending input regions of the wl_surface are cleared,
// and wl_surface.set_input_region is ignored until the wl_surface is no
// longer used as the cursor. When the use as a cursor ends, the current
// and pending input regions become undefined, and the wl_surface is
// unmapped.
//
// This request gives the surface the role of a cursor. The role
// assigned by this request is the same as assigned by
// wl_pointer.set_cursor meaning the same surface can be
// used both as a wl_pointer cursor and a wp_tablet cursor. If the
// surface already has another role, it raises a protocol error.
// The surface may be used on multiple tablets and across multiple
// seats.
func (S *TabletToolV1) SetCursor(serial uint32, surface wl.Surface, hotspotX int32, hotspotY int32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(serial)
	M.WriteObject(wl.Object(surface), true)
	M.WriteInt(hotspotX)
	M.WriteInt(hotspotY)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_cursor", serial, wl.Object(surface), hotspotX, hotspotY)
	}
}

// # Destroy the tool object
//
// This destroys the client's resource for this tool object.
func (S *TabletToolV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Graphics tablet device
//
// The wp_tablet interface represents one graphics tablet device. The
// tablet interface itself does not generate events; all events are
// generated by wp_tablet_tool objects when in proximity above a tablet.
//
// A tablet has a number of static characteristics, e.g. device name and
// pid/vid. These capabilities are sent in an event sequence after the
// wp_tablet_seat.tablet_added event. This initial event sequence is
// terminated by a wp_tablet.done event.
type TabletV1 wl.Object

type TabletV1Listener struct {
	// # Tablet device name
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet.done event.
	Name func(data any, name string)

	// # Tablet device USB vendor/product id
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet.done event.
	Id func(data any, vid uint32, pid uint32)

	// # Path to the device
	//
	// A system-specific device path that indicates which device is behind
	// this wp_tablet. This information may be used to gather additional
	// information about the device, e.g. through libwacom.
	//
	// A device may have more than one device path. If so, multiple
	// wp_tablet.path events are sent. A device may be emulated and not
	// have a device path, and in that case this event will not be sent.
	//
	// The format of the path is unspecified, it may be a device node, a
	// sysfs path, or some other identifier. It is up to the client to
	// identify the string provided.
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet.done event.
	Path func(data any, path string)

	// # Tablet description events sequence complete
	//
	// This event is sent immediately to signal the end of the initial
	// burst of descriptive events. A client may consider the static
	// description of the tablet to be complete and finalize initialization
	// of the tablet.
	Done func(data any)

	// # Tablet removed event
	//
	// Sent when the tablet has been removed from the system. When a tablet
	// is removed, some tools may be removed.
	//
	// When this event is received, the client must wp_tablet.destroy
	// the object.
	Removed func(data any)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var TabletV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTabletV1Name, dispatchTabletV1Id, dispatchTabletV1Path, dispatchTabletV1Done, dispatchTabletV1Removed},
	NumFd:    []int{0, 0, 0, 0, 0},
	Name:     "zwp_tablet_v1",
}

// SetListener sets the event listener for the TabletV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TabletV1) SetListener(listener TabletV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchTabletV1Name(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletV1Listener).Name
	if F == nil {
		return fmt.Errorf("TabletV1.Name has nil callback")
	}

	name, err := M.ReadString(false)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "name", name)
	}
	F(O.GetData(), name)
	return nil
}

func dispatchTabletV1Id(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletV1Listener).Id
	if F == nil {
		return fmt.Errorf("TabletV1.Id has nil callback")
	}

	vid, err := M.ReadUint()
	if err != nil {
		return err
	}
	pid, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "id", vid, pid)
	}
	F(O.GetData(), vid, pid)
	return nil
}

func dispatchTabletV1Path(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletV1Listener).Path
	if F == nil {
		return fmt.Errorf("TabletV1.Path has nil callback")
	}

	path, err := M.ReadString(false)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "path", path)
	}
	F(O.GetData(), path)
	return nil
}

func dispatchTabletV1Done(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletV1Listener).Done
	if F == nil {
		return fmt.Errorf("TabletV1.Done has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletV1Removed(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletV1Listener).Removed
	if F == nil {
		return fmt.Errorf("TabletV1.Removed has nil callback")
	}

	F(O.GetData())
	return nil
}

// # Destroy the tablet object
//
// This destroys the client's resource for this tablet object.
func (S *TabletV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
