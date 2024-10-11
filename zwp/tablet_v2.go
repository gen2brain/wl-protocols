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
type TabletManagerV2 wl.Object

// Note: Do not modify this variable.
var TabletManagerV2Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zwp_tablet_manager_v2",
}

// # Get the tablet seat
//
// Get the wp_tablet_seat object for the given seat. This object
// provides access to all graphics tablets in this seat.
func (S *TabletManagerV2) GetTabletSeat(seat wl.Seat) TabletSeatV2 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &TabletSeatV2Interface)
	M.WriteObject(wl.Object(seat), false)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_tablet_seat", wl.NewId(R), wl.Object(seat))
	}
	return TabletSeatV2(R)
}

// # Release the memory for the tablet manager object
//
// Destroy the wp_tablet_manager object. Objects created from this
// object are unaffected and should be destroyed separately.
func (S *TabletManagerV2) Destroy() {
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
type TabletSeatV2 wl.Object

type TabletSeatV2Listener struct {
	// # New device notification
	//
	// This event is sent whenever a new tablet becomes available on this
	// seat. This event only provides the object id of the tablet, any
	// static information about the tablet (device name, vid/pid, etc.) is
	// sent through the wp_tablet interface.
	TabletAdded func(data any, id TabletV2)

	// # A new tool has been used with a tablet
	//
	// This event is sent whenever a tool that has not previously been used
	// with a tablet comes into use. This event only provides the object id
	// of the tool; any static information about the tool (capabilities,
	// type, etc.) is sent through the wp_tablet_tool interface.
	ToolAdded func(data any, id TabletToolV2)

	// # New pad notification
	//
	// This event is sent whenever a new pad is known to the system. Typically,
	// pads are physically attached to tablets and a pad_added event is
	// sent immediately after the wp_tablet_seat.tablet_added.
	// However, some standalone pad devices logically attach to tablets at
	// runtime, and the client must wait for wp_tablet_pad.enter to know
	// the tablet a pad is attached to.
	//
	// This event only provides the object id of the pad. All further
	// features (buttons, strips, rings) are sent through the wp_tablet_pad
	// interface.
	PadAdded func(data any, id TabletPadV2)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var TabletSeatV2Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTabletSeatV2TabletAdded, dispatchTabletSeatV2ToolAdded, dispatchTabletSeatV2PadAdded},
	NumFd:    []int{0, 0, 0},
	Name:     "zwp_tablet_seat_v2",
}

// SetListener sets the event listener for the TabletSeatV2. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TabletSeatV2) SetListener(listener TabletSeatV2Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchTabletSeatV2TabletAdded(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletSeatV2Listener).TabletAdded
	if F == nil {
		return fmt.Errorf("TabletSeatV2.TabletAdded has nil callback")
	}

	id, err := M.ReadNewId(O, &TabletV2Interface)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "tablet_added", wl.NewId(id))
	}
	F(O.GetData(), TabletV2(id))
	return nil
}

func dispatchTabletSeatV2ToolAdded(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletSeatV2Listener).ToolAdded
	if F == nil {
		return fmt.Errorf("TabletSeatV2.ToolAdded has nil callback")
	}

	id, err := M.ReadNewId(O, &TabletToolV2Interface)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "tool_added", wl.NewId(id))
	}
	F(O.GetData(), TabletToolV2(id))
	return nil
}

func dispatchTabletSeatV2PadAdded(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletSeatV2Listener).PadAdded
	if F == nil {
		return fmt.Errorf("TabletSeatV2.PadAdded has nil callback")
	}

	id, err := M.ReadNewId(O, &TabletPadV2Interface)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "pad_added", wl.NewId(id))
	}
	F(O.GetData(), TabletPadV2(id))
	return nil
}

// # Release the memory for the tablet seat object
//
// Destroy the wp_tablet_seat object. Objects created from this
// object are unaffected and should be destroyed separately.
func (S *TabletSeatV2) Destroy() {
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
type TabletToolV2 wl.Object

type TabletToolV2Listener struct {
	// # Tool type
	//
	// The tool type is the high-level type of the tool and usually decides
	// the interaction expected from this tool.
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet_tool.done event.
	Type func(data any, toolType TabletToolV2Type)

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
	Capability func(data any, capability TabletToolV2Capability)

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
	ProximityIn func(data any, serial uint32, tablet TabletV2, surface wl.Surface)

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
	// value is in degrees, relative to the z-axis of the tablet.
	// The angle is positive when the top of a tool tilts along the
	// positive x or y axis.
	Tilt func(data any, tiltX float64, tiltY float64)

	// # Z-rotation change event
	//
	// Sent whenever the z-rotation axis on the tool changes. The
	// rotation value is in degrees clockwise from the tool's
	// logical neutral position.
	Rotation func(data any, degrees float64)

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
	// in the same orientation as the wl_pointer.vertical_scroll axis. The
	// clicks value is in discrete logical clicks of the mouse wheel. This
	// value may be zero if the movement of the wheel was less
	// than one logical click.
	//
	// Clients should choose either value and avoid mixing degrees and
	// clicks. The compositor may accumulate values smaller than a logical
	// click and emulate click events when a certain threshold is met.
	// Thus, wl_tablet_tool.wheel events with non-zero clicks values may
	// have different degrees values.
	Wheel func(data any, degrees float64, clicks int32)

	// # Button event
	//
	// Sent whenever a button on the tool is pressed or released.
	//
	// If a button is held down when the tool moves in or out of proximity,
	// button events are generated by the compositor. See
	// wp_tablet_tool.proximity_in and wp_tablet_tool.proximity_out for
	// details.
	Button func(data any, serial uint32, button uint32, state TabletToolV2ButtonState)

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
var TabletToolV2Interface = wl.Interface{
	ErrorStr: errorStrTabletToolV2,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTabletToolV2Type, dispatchTabletToolV2HardwareSerial, dispatchTabletToolV2HardwareIdWacom, dispatchTabletToolV2Capability, dispatchTabletToolV2Done, dispatchTabletToolV2Removed, dispatchTabletToolV2ProximityIn, dispatchTabletToolV2ProximityOut, dispatchTabletToolV2Down, dispatchTabletToolV2Up, dispatchTabletToolV2Motion, dispatchTabletToolV2Pressure, dispatchTabletToolV2Distance, dispatchTabletToolV2Tilt, dispatchTabletToolV2Rotation, dispatchTabletToolV2Slider, dispatchTabletToolV2Wheel, dispatchTabletToolV2Button, dispatchTabletToolV2Frame},
	NumFd:    []int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	Name:     "zwp_tablet_tool_v2",
}

func errorStrTabletToolV2(code uint32) string {
	return TabletToolV2Error(code).String()
}

// SetListener sets the event listener for the TabletToolV2. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TabletToolV2) SetListener(listener TabletToolV2Listener, data any) {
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
type TabletToolV2Type int32

const (
	TabletToolV2TypePen      TabletToolV2Type = 0x140 // Pen
	TabletToolV2TypeEraser   TabletToolV2Type = 0x141 // Eraser
	TabletToolV2TypeBrush    TabletToolV2Type = 0x142 // Brush
	TabletToolV2TypePencil   TabletToolV2Type = 0x143 // Pencil
	TabletToolV2TypeAirbrush TabletToolV2Type = 0x144 // Airbrush
	TabletToolV2TypeFinger   TabletToolV2Type = 0x145 // Finger
	TabletToolV2TypeMouse    TabletToolV2Type = 0x146 // Mouse
	TabletToolV2TypeLens     TabletToolV2Type = 0x147 // Lens
)

const strTabletToolV2Type = "peneraserbrushpencilairbrushfingermouselens"

var mapTabletToolV2Type = map[TabletToolV2Type]string{0x140: strTabletToolV2Type[0:3], 0x141: strTabletToolV2Type[3:9], 0x142: strTabletToolV2Type[9:14], 0x143: strTabletToolV2Type[14:20], 0x144: strTabletToolV2Type[20:28], 0x145: strTabletToolV2Type[28:34], 0x146: strTabletToolV2Type[34:39], 0x147: strTabletToolV2Type[39:43]}

func (v TabletToolV2Type) String() string {
	if str, ok := mapTabletToolV2Type[v]; ok {
		return str
	}
	return fmt.Sprintf("TabletToolV2Type(%d)", v)
}

// # Capability flags for a tool
//
// Describes extra capabilities on a tablet.
//
// Any tool must provide x and y values, extra axes are
// device-specific.
type TabletToolV2Capability int32

const (
	TabletToolV2CapabilityTilt     TabletToolV2Capability = 1 // Tilt axes
	TabletToolV2CapabilityPressure TabletToolV2Capability = 2 // Pressure axis
	TabletToolV2CapabilityDistance TabletToolV2Capability = 3 // Distance axis
	TabletToolV2CapabilityRotation TabletToolV2Capability = 4 // Z-rotation axis
	TabletToolV2CapabilitySlider   TabletToolV2Capability = 5 // Slider axis
	TabletToolV2CapabilityWheel    TabletToolV2Capability = 6 // Wheel axis
)

const strTabletToolV2Capability = "tiltpressuredistancerotationsliderwheel"

var mapTabletToolV2Capability = map[TabletToolV2Capability]string{1: strTabletToolV2Capability[0:4], 2: strTabletToolV2Capability[4:12], 3: strTabletToolV2Capability[12:20], 4: strTabletToolV2Capability[20:28], 5: strTabletToolV2Capability[28:34], 6: strTabletToolV2Capability[34:39]}

func (v TabletToolV2Capability) String() string {
	if str, ok := mapTabletToolV2Capability[v]; ok {
		return str
	}
	return fmt.Sprintf("TabletToolV2Capability(%d)", v)
}

// # Physical button state
//
// Describes the physical state of a button that produced the button event.
type TabletToolV2ButtonState int32

const (
	TabletToolV2ButtonStateReleased TabletToolV2ButtonState = 0 // Button is not pressed
	TabletToolV2ButtonStatePressed  TabletToolV2ButtonState = 1 // Button is pressed
)

const strTabletToolV2ButtonState = "releasedpressed"

var idxTabletToolV2ButtonState = [...]uint8{0, 8, 15}

func (v TabletToolV2ButtonState) String() string {
	if v < 0 || v >= TabletToolV2ButtonState(len(idxTabletToolV2ButtonState)-1) {
		return fmt.Sprintf("TabletToolV2ButtonState(%d)", v)
	}
	return strTabletToolV2ButtonState[idxTabletToolV2ButtonState[v]:idxTabletToolV2ButtonState[v+1]]
}

type TabletToolV2Error int32

const (
	TabletToolV2ErrorRole TabletToolV2Error = 0 // Given wl_surface has another role
)

const strTabletToolV2Error = "role"

var idxTabletToolV2Error = [...]uint8{0, 4}

func (v TabletToolV2Error) String() string {
	if v < 0 || v >= TabletToolV2Error(len(idxTabletToolV2Error)-1) {
		return fmt.Sprintf("TabletToolV2Error(%d)", v)
	}
	return strTabletToolV2Error[idxTabletToolV2Error[v]:idxTabletToolV2Error[v+1]]
}

func dispatchTabletToolV2Type(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Type
	if F == nil {
		return fmt.Errorf("TabletToolV2.Type has nil callback")
	}

	toolType, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "type", uint32(toolType))
	}
	F(O.GetData(), TabletToolV2Type(toolType))
	return nil
}

func dispatchTabletToolV2HardwareSerial(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).HardwareSerial
	if F == nil {
		return fmt.Errorf("TabletToolV2.HardwareSerial has nil callback")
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

func dispatchTabletToolV2HardwareIdWacom(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).HardwareIdWacom
	if F == nil {
		return fmt.Errorf("TabletToolV2.HardwareIdWacom has nil callback")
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

func dispatchTabletToolV2Capability(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Capability
	if F == nil {
		return fmt.Errorf("TabletToolV2.Capability has nil callback")
	}

	capability, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "capability", uint32(capability))
	}
	F(O.GetData(), TabletToolV2Capability(capability))
	return nil
}

func dispatchTabletToolV2Done(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Done
	if F == nil {
		return fmt.Errorf("TabletToolV2.Done has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletToolV2Removed(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Removed
	if F == nil {
		return fmt.Errorf("TabletToolV2.Removed has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletToolV2ProximityIn(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).ProximityIn
	if F == nil {
		return fmt.Errorf("TabletToolV2.ProximityIn has nil callback")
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
	F(O.GetData(), serial, TabletV2(tablet), wl.Surface(surface))
	return nil
}

func dispatchTabletToolV2ProximityOut(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).ProximityOut
	if F == nil {
		return fmt.Errorf("TabletToolV2.ProximityOut has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletToolV2Down(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Down
	if F == nil {
		return fmt.Errorf("TabletToolV2.Down has nil callback")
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

func dispatchTabletToolV2Up(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Up
	if F == nil {
		return fmt.Errorf("TabletToolV2.Up has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletToolV2Motion(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Motion
	if F == nil {
		return fmt.Errorf("TabletToolV2.Motion has nil callback")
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

func dispatchTabletToolV2Pressure(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Pressure
	if F == nil {
		return fmt.Errorf("TabletToolV2.Pressure has nil callback")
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

func dispatchTabletToolV2Distance(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Distance
	if F == nil {
		return fmt.Errorf("TabletToolV2.Distance has nil callback")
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

func dispatchTabletToolV2Tilt(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Tilt
	if F == nil {
		return fmt.Errorf("TabletToolV2.Tilt has nil callback")
	}

	tiltX, err := M.ReadFixed()
	if err != nil {
		return err
	}
	tiltY, err := M.ReadFixed()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "tilt", tiltX, tiltY)
	}
	F(O.GetData(), tiltX, tiltY)
	return nil
}

func dispatchTabletToolV2Rotation(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Rotation
	if F == nil {
		return fmt.Errorf("TabletToolV2.Rotation has nil callback")
	}

	degrees, err := M.ReadFixed()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "rotation", degrees)
	}
	F(O.GetData(), degrees)
	return nil
}

func dispatchTabletToolV2Slider(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Slider
	if F == nil {
		return fmt.Errorf("TabletToolV2.Slider has nil callback")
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

func dispatchTabletToolV2Wheel(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Wheel
	if F == nil {
		return fmt.Errorf("TabletToolV2.Wheel has nil callback")
	}

	degrees, err := M.ReadFixed()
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

func dispatchTabletToolV2Button(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Button
	if F == nil {
		return fmt.Errorf("TabletToolV2.Button has nil callback")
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
	F(O.GetData(), serial, button, TabletToolV2ButtonState(state))
	return nil
}

func dispatchTabletToolV2Frame(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletToolV2Listener).Frame
	if F == nil {
		return fmt.Errorf("TabletToolV2.Frame has nil callback")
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
// This request gives the surface the role of a wp_tablet_tool cursor. A
// surface may only ever be used as the cursor surface for one
// wp_tablet_tool. If the surface already has another role or has
// previously been used as cursor surface for a different tool, a
// protocol error is raised.
func (S *TabletToolV2) SetCursor(serial uint32, surface wl.Surface, hotspotX int32, hotspotY int32) {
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
func (S *TabletToolV2) Destroy() {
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
type TabletV2 wl.Object

type TabletV2Listener struct {
	// # Tablet device name
	//
	//	A descriptive name for the tablet device.
	//
	// If the device has no descriptive name, this event is not sent.
	//
	// This event is sent in the initial burst of events before the
	//
	//	wp_tablet.done event.
	Name func(data any, name string)

	// # Tablet device USB vendor/product id
	//
	// The USB vendor and product IDs for the tablet device.
	//
	// If the device has no USB vendor/product ID, this event is not sent.
	// This can happen for virtual devices or non-USB devices, for instance.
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
var TabletV2Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTabletV2Name, dispatchTabletV2Id, dispatchTabletV2Path, dispatchTabletV2Done, dispatchTabletV2Removed},
	NumFd:    []int{0, 0, 0, 0, 0},
	Name:     "zwp_tablet_v2",
}

// SetListener sets the event listener for the TabletV2. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TabletV2) SetListener(listener TabletV2Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchTabletV2Name(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletV2Listener).Name
	if F == nil {
		return fmt.Errorf("TabletV2.Name has nil callback")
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

func dispatchTabletV2Id(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletV2Listener).Id
	if F == nil {
		return fmt.Errorf("TabletV2.Id has nil callback")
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

func dispatchTabletV2Path(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletV2Listener).Path
	if F == nil {
		return fmt.Errorf("TabletV2.Path has nil callback")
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

func dispatchTabletV2Done(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletV2Listener).Done
	if F == nil {
		return fmt.Errorf("TabletV2.Done has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletV2Removed(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletV2Listener).Removed
	if F == nil {
		return fmt.Errorf("TabletV2.Removed has nil callback")
	}

	F(O.GetData())
	return nil
}

// # Destroy the tablet object
//
// This destroys the client's resource for this tablet object.
func (S *TabletV2) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Pad ring
//
// A circular interaction area, such as the touch ring on the Wacom Intuos
// Pro series tablets.
//
// Events on a ring are logically grouped by the wl_tablet_pad_ring.frame
// event.
type TabletPadRingV2 wl.Object

type TabletPadRingV2Listener struct {
	// # Ring event source
	//
	// Source information for ring events.
	//
	// This event does not occur on its own. It is sent before a
	// wp_tablet_pad_ring.frame event and carries the source information
	// for all events within that frame.
	//
	// The source specifies how this event was generated. If the source is
	// wp_tablet_pad_ring.source.finger, a wp_tablet_pad_ring.stop event
	// will be sent when the user lifts the finger off the device.
	//
	// This event is optional. If the source is unknown for an interaction,
	// no event is sent.
	Source func(data any, source TabletPadRingV2Source)

	// # Angle changed
	//
	// Sent whenever the angle on a ring changes.
	//
	// The angle is provided in degrees clockwise from the logical
	// north of the ring in the pad's current rotation.
	Angle func(data any, degrees float64)

	// # Interaction stopped
	//
	// Stop notification for ring events.
	//
	// For some wp_tablet_pad_ring.source types, a wp_tablet_pad_ring.stop
	// event is sent to notify a client that the interaction with the ring
	// has terminated. This enables the client to implement kinetic scrolling.
	// See the wp_tablet_pad_ring.source documentation for information on
	// when this event may be generated.
	//
	// Any wp_tablet_pad_ring.angle events with the same source after this
	// event should be considered as the start of a new interaction.
	Stop func(data any)

	// # End of a ring event sequence
	//
	// Indicates the end of a set of ring events that logically belong
	// together. A client is expected to accumulate the data in all events
	// within the frame before proceeding.
	//
	// All wp_tablet_pad_ring events before a wp_tablet_pad_ring.frame event belong
	// logically together. For example, on termination of a finger interaction
	// on a ring the compositor will send a wp_tablet_pad_ring.source event,
	// a wp_tablet_pad_ring.stop event and a wp_tablet_pad_ring.frame event.
	//
	// A wp_tablet_pad_ring.frame event is sent for every logical event
	// group, even if the group only contains a single wp_tablet_pad_ring
	// event. Specifically, a client may get a sequence: angle, frame,
	// angle, frame, etc.
	Frame func(data any, time uint32)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var TabletPadRingV2Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTabletPadRingV2Source, dispatchTabletPadRingV2Angle, dispatchTabletPadRingV2Stop, dispatchTabletPadRingV2Frame},
	NumFd:    []int{0, 0, 0, 0},
	Name:     "zwp_tablet_pad_ring_v2",
}

// SetListener sets the event listener for the TabletPadRingV2. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TabletPadRingV2) SetListener(listener TabletPadRingV2Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

// # Ring axis source
//
// Describes the source types for ring events. This indicates to the
// client how a ring event was physically generated; a client may
// adjust the user interface accordingly. For example, events
// from a "finger" source may trigger kinetic scrolling.
type TabletPadRingV2Source int32

const (
	TabletPadRingV2SourceFinger TabletPadRingV2Source = 1 // Finger
)

const strTabletPadRingV2Source = "finger"

var mapTabletPadRingV2Source = map[TabletPadRingV2Source]string{1: strTabletPadRingV2Source[0:6]}

func (v TabletPadRingV2Source) String() string {
	if str, ok := mapTabletPadRingV2Source[v]; ok {
		return str
	}
	return fmt.Sprintf("TabletPadRingV2Source(%d)", v)
}

func dispatchTabletPadRingV2Source(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadRingV2Listener).Source
	if F == nil {
		return fmt.Errorf("TabletPadRingV2.Source has nil callback")
	}

	source, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "source", uint32(source))
	}
	F(O.GetData(), TabletPadRingV2Source(source))
	return nil
}

func dispatchTabletPadRingV2Angle(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadRingV2Listener).Angle
	if F == nil {
		return fmt.Errorf("TabletPadRingV2.Angle has nil callback")
	}

	degrees, err := M.ReadFixed()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "angle", degrees)
	}
	F(O.GetData(), degrees)
	return nil
}

func dispatchTabletPadRingV2Stop(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadRingV2Listener).Stop
	if F == nil {
		return fmt.Errorf("TabletPadRingV2.Stop has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletPadRingV2Frame(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadRingV2Listener).Frame
	if F == nil {
		return fmt.Errorf("TabletPadRingV2.Frame has nil callback")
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

// # Set compositor feedback
//
// Request that the compositor use the provided feedback string
// associated with this ring. This request should be issued immediately
// after a wp_tablet_pad_group.mode_switch event from the corresponding
// group is received, or whenever the ring is mapped to a different
// action. See wp_tablet_pad_group.mode_switch for more details.
//
// Clients are encouraged to provide context-aware descriptions for
// the actions associated with the ring; compositors may use this
// information to offer visual feedback about the button layout
// (eg. on-screen displays).
//
// The provided string 'description' is a UTF-8 encoded string to be
// associated with this ring, and is considered user-visible; general
// internationalization rules apply.
//
// The serial argument will be that of the last
// wp_tablet_pad_group.mode_switch event received for the group of this
// ring. Requests providing other serials than the most recent one will be
// ignored.
func (S *TabletPadRingV2) SetFeedback(description string, serial uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(description, false)
	M.WriteUint(serial)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_feedback", description, serial)
	}
}

// # Destroy the ring object
//
// This destroys the client's resource for this ring object.
func (S *TabletPadRingV2) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Pad strip
//
// A linear interaction area, such as the strips found in Wacom Cintiq
// models.
//
// Events on a strip are logically grouped by the wl_tablet_pad_strip.frame
// event.
type TabletPadStripV2 wl.Object

type TabletPadStripV2Listener struct {
	// # Strip event source
	//
	// Source information for strip events.
	//
	// This event does not occur on its own. It is sent before a
	// wp_tablet_pad_strip.frame event and carries the source information
	// for all events within that frame.
	//
	// The source specifies how this event was generated. If the source is
	// wp_tablet_pad_strip.source.finger, a wp_tablet_pad_strip.stop event
	// will be sent when the user lifts their finger off the device.
	//
	// This event is optional. If the source is unknown for an interaction,
	// no event is sent.
	Source func(data any, source TabletPadStripV2Source)

	// # Position changed
	//
	// Sent whenever the position on a strip changes.
	//
	// The position is normalized to a range of [0, 65535], the 0-value
	// represents the top-most and/or left-most position of the strip in
	// the pad's current rotation.
	Position func(data any, position uint32)

	// # Interaction stopped
	//
	// Stop notification for strip events.
	//
	// For some wp_tablet_pad_strip.source types, a wp_tablet_pad_strip.stop
	// event is sent to notify a client that the interaction with the strip
	// has terminated. This enables the client to implement kinetic
	// scrolling. See the wp_tablet_pad_strip.source documentation for
	// information on when this event may be generated.
	//
	// Any wp_tablet_pad_strip.position events with the same source after this
	// event should be considered as the start of a new interaction.
	Stop func(data any)

	// # End of a strip event sequence
	//
	// Indicates the end of a set of events that represent one logical
	// hardware strip event. A client is expected to accumulate the data
	// in all events within the frame before proceeding.
	//
	// All wp_tablet_pad_strip events before a wp_tablet_pad_strip.frame event belong
	// logically together. For example, on termination of a finger interaction
	// on a strip the compositor will send a wp_tablet_pad_strip.source event,
	// a wp_tablet_pad_strip.stop event and a wp_tablet_pad_strip.frame
	// event.
	//
	// A wp_tablet_pad_strip.frame event is sent for every logical event
	// group, even if the group only contains a single wp_tablet_pad_strip
	// event. Specifically, a client may get a sequence: position, frame,
	// position, frame, etc.
	Frame func(data any, time uint32)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var TabletPadStripV2Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTabletPadStripV2Source, dispatchTabletPadStripV2Position, dispatchTabletPadStripV2Stop, dispatchTabletPadStripV2Frame},
	NumFd:    []int{0, 0, 0, 0},
	Name:     "zwp_tablet_pad_strip_v2",
}

// SetListener sets the event listener for the TabletPadStripV2. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TabletPadStripV2) SetListener(listener TabletPadStripV2Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

// # Strip axis source
//
// Describes the source types for strip events. This indicates to the
// client how a strip event was physically generated; a client may
// adjust the user interface accordingly. For example, events
// from a "finger" source may trigger kinetic scrolling.
type TabletPadStripV2Source int32

const (
	TabletPadStripV2SourceFinger TabletPadStripV2Source = 1 // Finger
)

const strTabletPadStripV2Source = "finger"

var mapTabletPadStripV2Source = map[TabletPadStripV2Source]string{1: strTabletPadStripV2Source[0:6]}

func (v TabletPadStripV2Source) String() string {
	if str, ok := mapTabletPadStripV2Source[v]; ok {
		return str
	}
	return fmt.Sprintf("TabletPadStripV2Source(%d)", v)
}

func dispatchTabletPadStripV2Source(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadStripV2Listener).Source
	if F == nil {
		return fmt.Errorf("TabletPadStripV2.Source has nil callback")
	}

	source, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "source", uint32(source))
	}
	F(O.GetData(), TabletPadStripV2Source(source))
	return nil
}

func dispatchTabletPadStripV2Position(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadStripV2Listener).Position
	if F == nil {
		return fmt.Errorf("TabletPadStripV2.Position has nil callback")
	}

	position, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "position", position)
	}
	F(O.GetData(), position)
	return nil
}

func dispatchTabletPadStripV2Stop(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadStripV2Listener).Stop
	if F == nil {
		return fmt.Errorf("TabletPadStripV2.Stop has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletPadStripV2Frame(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadStripV2Listener).Frame
	if F == nil {
		return fmt.Errorf("TabletPadStripV2.Frame has nil callback")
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

// # Set compositor feedback
//
// Requests the compositor to use the provided feedback string
// associated with this strip. This request should be issued immediately
// after a wp_tablet_pad_group.mode_switch event from the corresponding
// group is received, or whenever the strip is mapped to a different
// action. See wp_tablet_pad_group.mode_switch for more details.
//
// Clients are encouraged to provide context-aware descriptions for
// the actions associated with the strip, and compositors may use this
// information to offer visual feedback about the button layout
// (eg. on-screen displays).
//
// The provided string 'description' is a UTF-8 encoded string to be
// associated with this ring, and is considered user-visible; general
// internationalization rules apply.
//
// The serial argument will be that of the last
// wp_tablet_pad_group.mode_switch event received for the group of this
// strip. Requests providing other serials than the most recent one will be
// ignored.
func (S *TabletPadStripV2) SetFeedback(description string, serial uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(description, false)
	M.WriteUint(serial)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_feedback", description, serial)
	}
}

// # Destroy the strip object
//
// This destroys the client's resource for this strip object.
func (S *TabletPadStripV2) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # A set of buttons, rings and strips
//
// A pad group describes a distinct (sub)set of buttons, rings and strips
// present in the tablet. The criteria of this grouping is usually positional,
// eg. if a tablet has buttons on the left and right side, 2 groups will be
// presented. The physical arrangement of groups is undisclosed and may
// change on the fly.
//
// Pad groups will announce their features during pad initialization. Between
// the corresponding wp_tablet_pad.group event and wp_tablet_pad_group.done, the
// pad group will announce the buttons, rings and strips contained in it,
// plus the number of supported modes.
//
// Modes are a mechanism to allow multiple groups of actions for every element
// in the pad group. The number of groups and available modes in each is
// persistent across device plugs. The current mode is user-switchable, it
// will be announced through the wp_tablet_pad_group.mode_switch event both
// whenever it is switched, and after wp_tablet_pad.enter.
//
// The current mode logically applies to all elements in the pad group,
// although it is at clients' discretion whether to actually perform different
// actions, and/or issue the respective .set_feedback requests to notify the
// compositor. See the wp_tablet_pad_group.mode_switch event for more details.
type TabletPadGroupV2 wl.Object

type TabletPadGroupV2Listener struct {
	// # Buttons announced
	//
	// Sent on wp_tablet_pad_group initialization to announce the available
	// buttons in the group. Button indices start at 0, a button may only be
	// in one group at a time.
	//
	// This event is first sent in the initial burst of events before the
	// wp_tablet_pad_group.done event.
	//
	// Some buttons are reserved by the compositor. These buttons may not be
	// assigned to any wp_tablet_pad_group. Compositors may broadcast this
	// event in the case of changes to the mapping of these reserved buttons.
	// If the compositor happens to reserve all buttons in a group, this event
	// will be sent with an empty array.
	Buttons func(data any, buttons []byte)

	// # Ring announced
	//
	// Sent on wp_tablet_pad_group initialization to announce available rings.
	// One event is sent for each ring available on this pad group.
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet_pad_group.done event.
	Ring func(data any, ring TabletPadRingV2)

	// # Strip announced
	//
	// Sent on wp_tablet_pad initialization to announce available strips.
	// One event is sent for each strip available on this pad group.
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet_pad_group.done event.
	Strip func(data any, strip TabletPadStripV2)

	// # Mode-switch ability announced
	//
	// Sent on wp_tablet_pad_group initialization to announce that the pad
	// group may switch between modes. A client may use a mode to store a
	// specific configuration for buttons, rings and strips and use the
	// wl_tablet_pad_group.mode_switch event to toggle between these
	// configurations. Mode indices start at 0.
	//
	// Switching modes is compositor-dependent. See the
	// wp_tablet_pad_group.mode_switch event for more details.
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet_pad_group.done event. This event is only sent when more than
	// more than one mode is available.
	Modes func(data any, modes uint32)

	// # Tablet group description events sequence complete
	//
	// This event is sent immediately to signal the end of the initial
	// burst of descriptive events. A client may consider the static
	// description of the tablet to be complete and finalize initialization
	// of the tablet group.
	Done func(data any)

	// # Mode switch event
	//
	// Notification that the mode was switched.
	//
	// A mode applies to all buttons, rings and strips in a group
	// simultaneously, but a client is not required to assign different actions
	// for each mode. For example, a client may have mode-specific button
	// mappings but map the ring to vertical scrolling in all modes. Mode
	// indices start at 0.
	//
	// Switching modes is compositor-dependent. The compositor may provide
	// visual cues to the user about the mode, e.g. by toggling LEDs on
	// the tablet device. Mode-switching may be software-controlled or
	// controlled by one or more physical buttons. For example, on a Wacom
	// Intuos Pro, the button inside the ring may be assigned to switch
	// between modes.
	//
	// The compositor will also send this event after wp_tablet_pad.enter on
	// each group in order to notify of the current mode. Groups that only
	// feature one mode will use mode=0 when emitting this event.
	//
	// If a button action in the new mode differs from the action in the
	// previous mode, the client should immediately issue a
	// wp_tablet_pad.set_feedback request for each changed button.
	//
	// If a ring or strip action in the new mode differs from the action
	// in the previous mode, the client should immediately issue a
	// wp_tablet_ring.set_feedback or wp_tablet_strip.set_feedback request
	// for each changed ring or strip.
	ModeSwitch func(data any, time uint32, serial uint32, mode uint32)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var TabletPadGroupV2Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTabletPadGroupV2Buttons, dispatchTabletPadGroupV2Ring, dispatchTabletPadGroupV2Strip, dispatchTabletPadGroupV2Modes, dispatchTabletPadGroupV2Done, dispatchTabletPadGroupV2ModeSwitch},
	NumFd:    []int{0, 0, 0, 0, 0, 0},
	Name:     "zwp_tablet_pad_group_v2",
}

// SetListener sets the event listener for the TabletPadGroupV2. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TabletPadGroupV2) SetListener(listener TabletPadGroupV2Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchTabletPadGroupV2Buttons(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadGroupV2Listener).Buttons
	if F == nil {
		return fmt.Errorf("TabletPadGroupV2.Buttons has nil callback")
	}

	buttons, err := M.ReadArray()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "buttons", buttons)
	}
	F(O.GetData(), buttons)
	return nil
}

func dispatchTabletPadGroupV2Ring(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadGroupV2Listener).Ring
	if F == nil {
		return fmt.Errorf("TabletPadGroupV2.Ring has nil callback")
	}

	ring, err := M.ReadNewId(O, &TabletPadRingV2Interface)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "ring", wl.NewId(ring))
	}
	F(O.GetData(), TabletPadRingV2(ring))
	return nil
}

func dispatchTabletPadGroupV2Strip(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadGroupV2Listener).Strip
	if F == nil {
		return fmt.Errorf("TabletPadGroupV2.Strip has nil callback")
	}

	strip, err := M.ReadNewId(O, &TabletPadStripV2Interface)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "strip", wl.NewId(strip))
	}
	F(O.GetData(), TabletPadStripV2(strip))
	return nil
}

func dispatchTabletPadGroupV2Modes(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadGroupV2Listener).Modes
	if F == nil {
		return fmt.Errorf("TabletPadGroupV2.Modes has nil callback")
	}

	modes, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "modes", modes)
	}
	F(O.GetData(), modes)
	return nil
}

func dispatchTabletPadGroupV2Done(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadGroupV2Listener).Done
	if F == nil {
		return fmt.Errorf("TabletPadGroupV2.Done has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletPadGroupV2ModeSwitch(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadGroupV2Listener).ModeSwitch
	if F == nil {
		return fmt.Errorf("TabletPadGroupV2.ModeSwitch has nil callback")
	}

	time, err := M.ReadUint()
	if err != nil {
		return err
	}
	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	mode, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "mode_switch", time, serial, mode)
	}
	F(O.GetData(), time, serial, mode)
	return nil
}

// # Destroy the pad object
//
// Destroy the wp_tablet_pad_group object. Objects created from this object
// are unaffected and should be destroyed separately.
func (S *TabletPadGroupV2) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # A set of buttons, rings and strips
//
// A pad device is a set of buttons, rings and strips
// usually physically present on the tablet device itself. Some
// exceptions exist where the pad device is physically detached, e.g. the
// Wacom ExpressKey Remote.
//
// Pad devices have no axes that control the cursor and are generally
// auxiliary devices to the tool devices used on the tablet surface.
//
// A pad device has a number of static characteristics, e.g. the number
// of rings. These capabilities are sent in an event sequence after the
// wp_tablet_seat.pad_added event before any actual events from this pad.
// This initial event sequence is terminated by a wp_tablet_pad.done
// event.
//
// All pad features (buttons, rings and strips) are logically divided into
// groups and all pads have at least one group. The available groups are
// notified through the wp_tablet_pad.group event; the compositor will
// emit one event per group before emitting wp_tablet_pad.done.
//
// Groups may have multiple modes. Modes allow clients to map multiple
// actions to a single pad feature. Only one mode can be active per group,
// although different groups may have different active modes.
type TabletPadV2 wl.Object

type TabletPadV2Listener struct {
	// # Group announced
	//
	// Sent on wp_tablet_pad initialization to announce available groups.
	// One event is sent for each pad group available.
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet_pad.done event. At least one group will be announced.
	Group func(data any, padGroup TabletPadGroupV2)

	// # Path to the device
	//
	// A system-specific device path that indicates which device is behind
	// this wp_tablet_pad. This information may be used to gather additional
	// information about the device, e.g. through libwacom.
	//
	// The format of the path is unspecified, it may be a device node, a
	// sysfs path, or some other identifier. It is up to the client to
	// identify the string provided.
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet_pad.done event.
	Path func(data any, path string)

	// # Buttons announced
	//
	// Sent on wp_tablet_pad initialization to announce the available
	// buttons.
	//
	// This event is sent in the initial burst of events before the
	// wp_tablet_pad.done event. This event is only sent when at least one
	// button is available.
	Buttons func(data any, buttons uint32)

	// # Pad description event sequence complete
	//
	// This event signals the end of the initial burst of descriptive
	// events. A client may consider the static description of the pad to
	// be complete and finalize initialization of the pad.
	Done func(data any)

	// # Physical button state
	//
	// Sent whenever the physical state of a button changes.
	Button func(data any, time uint32, button uint32, state TabletPadV2ButtonState)

	// # Enter event
	//
	// Notification that this pad is focused on the specified surface.
	Enter func(data any, serial uint32, tablet TabletV2, surface wl.Surface)

	// # Leave event
	//
	// Notification that this pad is no longer focused on the specified
	// surface.
	Leave func(data any, serial uint32, surface wl.Surface)

	// # Pad removed event
	//
	// Sent when the pad has been removed from the system. When a tablet
	// is removed its pad(s) will be removed too.
	//
	// When this event is received, the client must destroy all rings, strips
	// and groups that were offered by this pad, and issue wp_tablet_pad.destroy
	// the pad itself.
	Removed func(data any)

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var TabletPadV2Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchTabletPadV2Group, dispatchTabletPadV2Path, dispatchTabletPadV2Buttons, dispatchTabletPadV2Done, dispatchTabletPadV2Button, dispatchTabletPadV2Enter, dispatchTabletPadV2Leave, dispatchTabletPadV2Removed},
	NumFd:    []int{0, 0, 0, 0, 0, 0, 0, 0},
	Name:     "zwp_tablet_pad_v2",
}

// SetListener sets the event listener for the TabletPadV2. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *TabletPadV2) SetListener(listener TabletPadV2Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

// # Physical button state
//
// Describes the physical state of a button that caused the button
// event.
type TabletPadV2ButtonState int32

const (
	TabletPadV2ButtonStateReleased TabletPadV2ButtonState = 0 // The button is not pressed
	TabletPadV2ButtonStatePressed  TabletPadV2ButtonState = 1 // The button is pressed
)

const strTabletPadV2ButtonState = "releasedpressed"

var idxTabletPadV2ButtonState = [...]uint8{0, 8, 15}

func (v TabletPadV2ButtonState) String() string {
	if v < 0 || v >= TabletPadV2ButtonState(len(idxTabletPadV2ButtonState)-1) {
		return fmt.Sprintf("TabletPadV2ButtonState(%d)", v)
	}
	return strTabletPadV2ButtonState[idxTabletPadV2ButtonState[v]:idxTabletPadV2ButtonState[v+1]]
}

func dispatchTabletPadV2Group(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadV2Listener).Group
	if F == nil {
		return fmt.Errorf("TabletPadV2.Group has nil callback")
	}

	padGroup, err := M.ReadNewId(O, &TabletPadGroupV2Interface)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "group", wl.NewId(padGroup))
	}
	F(O.GetData(), TabletPadGroupV2(padGroup))
	return nil
}

func dispatchTabletPadV2Path(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadV2Listener).Path
	if F == nil {
		return fmt.Errorf("TabletPadV2.Path has nil callback")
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

func dispatchTabletPadV2Buttons(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadV2Listener).Buttons
	if F == nil {
		return fmt.Errorf("TabletPadV2.Buttons has nil callback")
	}

	buttons, err := M.ReadUint()
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "buttons", buttons)
	}
	F(O.GetData(), buttons)
	return nil
}

func dispatchTabletPadV2Done(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadV2Listener).Done
	if F == nil {
		return fmt.Errorf("TabletPadV2.Done has nil callback")
	}

	F(O.GetData())
	return nil
}

func dispatchTabletPadV2Button(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadV2Listener).Button
	if F == nil {
		return fmt.Errorf("TabletPadV2.Button has nil callback")
	}

	time, err := M.ReadUint()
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
		M.DebugEvent(O.GetDisplay(), "button", time, button, uint32(state))
	}
	F(O.GetData(), time, button, TabletPadV2ButtonState(state))
	return nil
}

func dispatchTabletPadV2Enter(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadV2Listener).Enter
	if F == nil {
		return fmt.Errorf("TabletPadV2.Enter has nil callback")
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
		M.DebugEvent(O.GetDisplay(), "enter", serial, wl.Object(tablet), wl.Object(surface))
	}
	F(O.GetData(), serial, TabletV2(tablet), wl.Surface(surface))
	return nil
}

func dispatchTabletPadV2Leave(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadV2Listener).Leave
	if F == nil {
		return fmt.Errorf("TabletPadV2.Leave has nil callback")
	}

	serial, err := M.ReadUint()
	if err != nil {
		return err
	}
	surface, err := M.ReadObject(O.GetDisplay(), false)
	if err != nil {
		return err
	}

	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), "leave", serial, wl.Object(surface))
	}
	F(O.GetData(), serial, wl.Surface(surface))
	return nil
}

func dispatchTabletPadV2Removed(O wl.Object, M wl.Message) error {
	F := O.GetListener().(TabletPadV2Listener).Removed
	if F == nil {
		return fmt.Errorf("TabletPadV2.Removed has nil callback")
	}

	F(O.GetData())
	return nil
}

// # Set compositor feedback
//
// Requests the compositor to use the provided feedback string
// associated with this button. This request should be issued immediately
// after a wp_tablet_pad_group.mode_switch event from the corresponding
// group is received, or whenever a button is mapped to a different
// action. See wp_tablet_pad_group.mode_switch for more details.
//
// Clients are encouraged to provide context-aware descriptions for
// the actions associated with each button, and compositors may use
// this information to offer visual feedback on the button layout
// (e.g. on-screen displays).
//
// Button indices start at 0. Setting the feedback string on a button
// that is reserved by the compositor (i.e. not belonging to any
// wp_tablet_pad_group) does not generate an error but the compositor
// is free to ignore the request.
//
// The provided string 'description' is a UTF-8 encoded string to be
// associated with this ring, and is considered user-visible; general
// internationalization rules apply.
//
// The serial argument will be that of the last
// wp_tablet_pad_group.mode_switch event received for the group of this
// button. Requests providing other serials than the most recent one will
// be ignored.
func (S *TabletPadV2) SetFeedback(button uint32, description string, serial uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(button)
	M.WriteString(description, false)
	M.WriteUint(serial)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_feedback", button, description, serial)
	}
}

// # Destroy the pad object
//
// Destroy the wp_tablet_pad object. Objects created from this object
// are unaffected and should be destroyed separately.
func (S *TabletPadV2) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
