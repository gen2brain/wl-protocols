// Copyright 2022 Simon Ser
// Copyright 2022 Red Hat, Inc.
// Copyright 2022 Collabora, Ltd.
// Copyright 2022-2025 Red Hat, Inc.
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

// # Color representation manager singleton
//
// A singleton global interface used for getting color representation
// extensions for wl_surface. The extension interfaces allow setting the
// color representation of surfaces.
//
// Compositors should never remove this global.
type ColorRepresentationManagerV1 wl.Object

type ColorRepresentationManagerV1Listener struct {
	// # Supported alpha modes
	//
	// When this object is created, it shall immediately send this event once
	// for each alpha mode the compositor supports.
	//
	// For the definition of the supported values, see the
	// wp_color_representation_surface_v1::alpha_mode enum.
	SupportedAlphaMode func(data any, self ColorRepresentationManagerV1, alphaMode ColorRepresentationSurfaceV1AlphaMode) error

	// # Supported matrix coefficients and ranges
	//
	// When this object is created, it shall immediately send this event once
	// for each matrix coefficient and color range combination the compositor
	// supports.
	//
	// For the definition of the supported values, see the
	// wp_color_representation_surface_v1::coefficients and
	// wp_color_representation_surface_v1::range enums.
	SupportedCoefficientsAndRanges func(data any, self ColorRepresentationManagerV1, coefficients ColorRepresentationSurfaceV1Coefficients, _range ColorRepresentationSurfaceV1Range) error

	// # All features have been sent
	//
	// This event is sent when all supported features have been sent.
	Done func(data any, self ColorRepresentationManagerV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ColorRepresentationManagerV1Interface = wl.Interface{
	ErrorStr: errorStrColorRepresentationManagerV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchColorRepresentationManagerV1SupportedAlphaMode, dispatchColorRepresentationManagerV1SupportedCoefficientsAndRanges, dispatchColorRepresentationManagerV1Done},
	NumFd:    []int{0, 0, 0},
	Name:     "wp_color_representation_manager_v1",
}

func errorStrColorRepresentationManagerV1(code uint32) string {
	return ColorRepresentationManagerV1Error(code).String()
}

// SetListener sets the event listener for the ColorRepresentationManagerV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ColorRepresentationManagerV1) SetListener(listener ColorRepresentationManagerV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

// Protocol errors
type ColorRepresentationManagerV1Error int32

const (
	ColorRepresentationManagerV1ErrorSurfaceExists ColorRepresentationManagerV1Error = 1 // Color representation surface exists already
)

const strColorRepresentationManagerV1Error = "surface_exists"

var mapColorRepresentationManagerV1Error = map[ColorRepresentationManagerV1Error]string{1: strColorRepresentationManagerV1Error[0:14]}

func (v ColorRepresentationManagerV1Error) String() string {
	if str, ok := mapColorRepresentationManagerV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("ColorRepresentationManagerV1Error(%d)", v)
}

func dispatchColorRepresentationManagerV1SupportedAlphaMode(O wl.Object, M wl.Message) error {
	alphaMode, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ColorRepresentationManagerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "supported_alpha_mode", uint32(alphaMode))
		return nil
	}

	F := L.SupportedAlphaMode
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "supported_alpha_mode", uint32(alphaMode))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ColorRepresentationManagerV1(O), ColorRepresentationSurfaceV1AlphaMode(alphaMode))
	}
	return R
}

func dispatchColorRepresentationManagerV1SupportedCoefficientsAndRanges(O wl.Object, M wl.Message) error {
	coefficients, err := M.ReadUint()
	if err != nil {
		return err
	}
	_range, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ColorRepresentationManagerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "supported_coefficients_and_ranges", uint32(coefficients), uint32(_range))
		return nil
	}

	F := L.SupportedCoefficientsAndRanges
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "supported_coefficients_and_ranges", uint32(coefficients), uint32(_range))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ColorRepresentationManagerV1(O), ColorRepresentationSurfaceV1Coefficients(coefficients), ColorRepresentationSurfaceV1Range(_range))
	}
	return R
}

func dispatchColorRepresentationManagerV1Done(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(ColorRepresentationManagerV1Listener)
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
		R = F(O.GetData(), ColorRepresentationManagerV1(O))
	}
	return R
}

// # Destroy the manager
//
// Destroy the wp_color_representation_manager_v1 object. This does not
// affect any other objects in any way.
func (S *ColorRepresentationManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create a color representation interface for a wl_surface
//
// If a wp_color_representation_surface_v1 object already exists for the
// given wl_surface, the protocol error surface_exists is raised.
//
// This creates a new color wp_color_representation_surface_v1 object for
// the given wl_surface.
//
// See the wp_color_representation_surface_v1 interface for more details.
func (S *ColorRepresentationManagerV1) GetSurface(surface wl.Surface) ColorRepresentationSurfaceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ColorRepresentationSurfaceV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_surface", wl.NewId(R), wl.Object(surface))
	}
	return ColorRepresentationSurfaceV1(R)
}

// # Color representation extension to a surface
//
// A wp_color_representation_surface_v1 allows the client to set the color
// representation metadata of a surface.
//
// By default, a surface does not have any color representation metadata set.
// The reconstruction of R, G, B signals on such surfaces is compositor
// implementation defined. The alpha mode is assumed to be
// premultiplied_electrical when the alpha mode is unset.
//
// If the wl_surface associated with the wp_color_representation_surface_v1
// is destroyed, the wp_color_representation_surface_v1 object becomes inert.
type ColorRepresentationSurfaceV1 wl.Object

// Note: Do not modify this variable.
var ColorRepresentationSurfaceV1Interface = wl.Interface{
	ErrorStr: errorStrColorRepresentationSurfaceV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_color_representation_surface_v1",
}

func errorStrColorRepresentationSurfaceV1(code uint32) string {
	return ColorRepresentationSurfaceV1Error(code).String()
}

// Protocol errors
type ColorRepresentationSurfaceV1Error int32

const (
	ColorRepresentationSurfaceV1ErrorAlphaMode      ColorRepresentationSurfaceV1Error = 1 // Unsupported alpha mode
	ColorRepresentationSurfaceV1ErrorCoefficients   ColorRepresentationSurfaceV1Error = 2 // Unsupported coefficients
	ColorRepresentationSurfaceV1ErrorPixelFormat    ColorRepresentationSurfaceV1Error = 3 // The pixel format and a set value are incompatible
	ColorRepresentationSurfaceV1ErrorInert          ColorRepresentationSurfaceV1Error = 4 // Forbidden request on inert object
	ColorRepresentationSurfaceV1ErrorChromaLocation ColorRepresentationSurfaceV1Error = 5 // Invalid chroma location
)

const strColorRepresentationSurfaceV1Error = "alpha_modecoefficientspixel_formatinertchroma_location"

var mapColorRepresentationSurfaceV1Error = map[ColorRepresentationSurfaceV1Error]string{1: strColorRepresentationSurfaceV1Error[0:10], 2: strColorRepresentationSurfaceV1Error[10:22], 3: strColorRepresentationSurfaceV1Error[22:34], 4: strColorRepresentationSurfaceV1Error[34:39], 5: strColorRepresentationSurfaceV1Error[39:54]}

func (v ColorRepresentationSurfaceV1Error) String() string {
	if str, ok := mapColorRepresentationSurfaceV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("ColorRepresentationSurfaceV1Error(%d)", v)
}

// # Alpha mode
//
// Specifies how the alpha channel affects the color channels.
type ColorRepresentationSurfaceV1AlphaMode int32

const (
	// # Premultiplied alpha in electrical values
	//
	// Electrical color channel values (after transfer function encoding)
	// are already multiplied with the alpha channel value.
	ColorRepresentationSurfaceV1AlphaModePremultipliedElectrical ColorRepresentationSurfaceV1AlphaMode = 0
	// # Premultiplied alpha in optical values
	//
	// Optical color channel values (before transfer function encoding)
	// are already multiplied with the alpha channel value.
	ColorRepresentationSurfaceV1AlphaModePremultipliedOptical ColorRepresentationSurfaceV1AlphaMode = 1
	// # Straight alpha
	//
	// Alpha channel has not been pre-multiplied into color channels.
	ColorRepresentationSurfaceV1AlphaModeStraight ColorRepresentationSurfaceV1AlphaMode = 2
)

const strColorRepresentationSurfaceV1AlphaMode = "premultiplied_electricalpremultiplied_opticalstraight"

var idxColorRepresentationSurfaceV1AlphaMode = [...]uint8{0, 24, 45, 53}

func (v ColorRepresentationSurfaceV1AlphaMode) String() string {
	if v < 0 || v >= ColorRepresentationSurfaceV1AlphaMode(len(idxColorRepresentationSurfaceV1AlphaMode)-1) {
		return fmt.Sprintf("ColorRepresentationSurfaceV1AlphaMode(%d)", v)
	}
	return strColorRepresentationSurfaceV1AlphaMode[idxColorRepresentationSurfaceV1AlphaMode[v]:idxColorRepresentationSurfaceV1AlphaMode[v+1]]
}

// # Named coefficients
//
// Named matrix coefficients used to encode well-known sets of
// coefficients. H.273 is the authority, when it comes to the exact values
// of coefficients and authoritative specifications, where an equivalent
// code point exists.
//
// A value of 0 is invalid and will never be present in the list of enums.
//
// Descriptions do list the specifications for convenience.
type ColorRepresentationSurfaceV1Coefficients int32

const (
	// # The identity matrix
	//
	// Coefficients as defined by
	// - IEC 61966-2-1 sRGB
	// - SMPTE ST 428-1 (2019)
	//
	// Equivalent to H.273 MatrixCoefficients code point 0.
	// Compatible with pixel formats of the RGB family.
	ColorRepresentationSurfaceV1CoefficientsIdentity ColorRepresentationSurfaceV1Coefficients = 1
	// # BT.709 matrix coefficients
	//
	// Coefficients as defined by
	//   - Rec. ITU-R BT.709-6
	//   - Rec. ITU-R BT.1361-0 conventional colour gamut system (historical)
	//   - Rec. ITU-R BT.1361-0 conventional colour gamut system and extended
	//     colour gamut system (historical)
	//   - IEC 61966-2-4 xvYCC709
	//   - SMPTE RP 177 (1993) Annex B
	//
	// Equivalent to H.273 MatrixCoefficients code point 1.
	// Compatible with pixel formats of the YCbCr family.
	ColorRepresentationSurfaceV1CoefficientsBt709 ColorRepresentationSurfaceV1Coefficients = 2
	// # FCC matrix coefficients
	//
	// Coefficients as defined by
	//   - United States Federal Communications Commission (2003) Title 47
	//     Code of Federal Regulations 73.682 (a) (20)
	//
	// Equivalent to H.273 MatrixCoefficients code point 4.
	// Compatible with pixel formats of the YCbCr family.
	ColorRepresentationSurfaceV1CoefficientsFcc ColorRepresentationSurfaceV1Coefficients = 3
	// # BT.601-7 matrix coefficients
	//
	// Coefficients as defined by
	// - Rec. ITU-R BT.470-6 System B, G (historical)
	// - Rec. ITU-R BT.601-7 625
	// - Rec. ITU-R BT.601-7 525
	// - Rec. ITU-R BT.1358-0 625 (historical)
	// - Rec. ITU-R BT.1358-1 525 or 625 (historical)
	// - Rec. ITU-R BT.1700-0 625 PAL and 625 SECAM
	// - Rec. ITU-R BT.1700-0 NTSC
	// - IEC 61966-2-1 sYCC
	// - IEC 61966-2-4 xvYCC601
	// - SMPTE ST 170 (2004)
	//
	// Equivalent to H.273 MatrixCoefficients code point 5, 6.
	// Compatible with pixel formats of the YCbCr family.
	ColorRepresentationSurfaceV1CoefficientsBt601 ColorRepresentationSurfaceV1Coefficients = 4
	// # SMPTE ST 240 matrix coefficients
	//
	// Coefficients as defined by
	// - SMPTE ST 240 (1999)
	//
	// Equivalent to H.273 MatrixCoefficients code point 7.
	// Compatible with pixel formats of the YCbCr family.
	ColorRepresentationSurfaceV1CoefficientsSmpte240 ColorRepresentationSurfaceV1Coefficients = 5
	// # BT.2020 and BT.2100 YCbCr matrix coefficients
	//
	// Coefficients as defined by
	// - Rec. ITU-R BT.2020-2 (non-constant luminance)
	// - Rec. ITU-R BT.2100-2 Y′CbCr
	//
	// Equivalent to H.273 MatrixCoefficients code point 9.
	// Compatible with pixel formats of the YCbCr family.
	ColorRepresentationSurfaceV1CoefficientsBt2020 ColorRepresentationSurfaceV1Coefficients = 6
	// # BT.2020 matrix coefficients for constant luminance
	//
	// Coefficients as defined by
	// - Rec. ITU-R BT.2020-2 (constant luminance)
	//
	// Equivalent to H.273 MatrixCoefficients code point 10.
	// Compatible with pixel formats of the YCbCr family.
	ColorRepresentationSurfaceV1CoefficientsBt2020Cl ColorRepresentationSurfaceV1Coefficients = 7
	// # BT.2100 ICtCp matrix coefficients
	//
	// Coefficients as defined by
	// - Rec. ITU-R BT.2100-2 ICTCP
	//
	// Equivalent to H.273 MatrixCoefficients code point 14.
	// Compatible with pixel formats of the YCbCr family.
	ColorRepresentationSurfaceV1CoefficientsIctcp ColorRepresentationSurfaceV1Coefficients = 8
)

const strColorRepresentationSurfaceV1Coefficients = "identitybt709fccbt601smpte240bt2020bt2020_clictcp"

var mapColorRepresentationSurfaceV1Coefficients = map[ColorRepresentationSurfaceV1Coefficients]string{1: strColorRepresentationSurfaceV1Coefficients[0:8], 2: strColorRepresentationSurfaceV1Coefficients[8:13], 3: strColorRepresentationSurfaceV1Coefficients[13:16], 4: strColorRepresentationSurfaceV1Coefficients[16:21], 5: strColorRepresentationSurfaceV1Coefficients[21:29], 6: strColorRepresentationSurfaceV1Coefficients[29:35], 7: strColorRepresentationSurfaceV1Coefficients[35:44], 8: strColorRepresentationSurfaceV1Coefficients[44:49]}

func (v ColorRepresentationSurfaceV1Coefficients) String() string {
	if str, ok := mapColorRepresentationSurfaceV1Coefficients[v]; ok {
		return str
	}
	return fmt.Sprintf("ColorRepresentationSurfaceV1Coefficients(%d)", v)
}

// # Color range values
//
// Possible color range values.
//
// A value of 0 is invalid and will never be present in the list of enums.
type ColorRepresentationSurfaceV1Range int32

const (
	ColorRepresentationSurfaceV1RangeFull    ColorRepresentationSurfaceV1Range = 1 // Full color range
	ColorRepresentationSurfaceV1RangeLimited ColorRepresentationSurfaceV1Range = 2 // Limited color range
)

const strColorRepresentationSurfaceV1Range = "fulllimited"

var mapColorRepresentationSurfaceV1Range = map[ColorRepresentationSurfaceV1Range]string{1: strColorRepresentationSurfaceV1Range[0:4], 2: strColorRepresentationSurfaceV1Range[4:11]}

func (v ColorRepresentationSurfaceV1Range) String() string {
	if str, ok := mapColorRepresentationSurfaceV1Range[v]; ok {
		return str
	}
	return fmt.Sprintf("ColorRepresentationSurfaceV1Range(%d)", v)
}

// # Chroma sample location for 4:2:0 YCbCr
//
// Chroma sample location as defined by H.273 Chroma420SampleLocType.
//
// A value of 0 is invalid and will never be present in the list of enums.
//
// The descriptions list the matching Vulkan VkChromaLocation combinations
// for convenience.
type ColorRepresentationSurfaceV1ChromaLocation int32

const (
	// # Horizontal offset of 0, vertical offset of 0.5
	//
	// Corresponding to VkChromaLocations:
	// - xChromaOffset: VK_CHROMA_LOCATION_COSITED_EVEN
	// - yChromaOffset: VK_CHROMA_LOCATION_MIDPOINT
	//
	// Equivalent to H.273 Chroma420SampleLocType 0.
	ColorRepresentationSurfaceV1ChromaLocationType0 ColorRepresentationSurfaceV1ChromaLocation = 1
	// # Horizontal offset of 0.5, vertical offset of 0.5
	//
	// Corresponding to VkChromaLocations:
	// - xChromaOffset: VK_CHROMA_LOCATION_MIDPOINT
	// - yChromaOffset: VK_CHROMA_LOCATION_MIDPOINT
	//
	// Equivalent to H.273 Chroma420SampleLocType 1.
	ColorRepresentationSurfaceV1ChromaLocationType1 ColorRepresentationSurfaceV1ChromaLocation = 2
	// # Horizontal offset of 0, vertical offset of 0
	//
	// Corresponding to VkChromaLocations:
	// - xChromaOffset: VK_CHROMA_LOCATION_COSITED_EVEN
	// - yChromaOffset: VK_CHROMA_LOCATION_COSITED_EVEN
	//
	// Equivalent to H.273 Chroma420SampleLocType 2.
	ColorRepresentationSurfaceV1ChromaLocationType2 ColorRepresentationSurfaceV1ChromaLocation = 3
	// # Horizontal offset of 0.5, vertical offset of 0
	//
	// Corresponding to VkChromaLocations:
	// - xChromaOffset: VK_CHROMA_LOCATION_MIDPOINT
	// - yChromaOffset: VK_CHROMA_LOCATION_COSITED_EVEN
	//
	// Equivalent to H.273 Chroma420SampleLocType 3.
	ColorRepresentationSurfaceV1ChromaLocationType3 ColorRepresentationSurfaceV1ChromaLocation = 4
	// # Horizontal offset of 0, vertical offset of 1
	//
	// Equivalent to H.273 Chroma420SampleLocType 4.
	ColorRepresentationSurfaceV1ChromaLocationType4 ColorRepresentationSurfaceV1ChromaLocation = 5
	// # Horizontal offset of 0.5, vertical offset of 1
	//
	// Equivalent to H.273 Chroma420SampleLocType 5.
	ColorRepresentationSurfaceV1ChromaLocationType5 ColorRepresentationSurfaceV1ChromaLocation = 6
)

const strColorRepresentationSurfaceV1ChromaLocation = "type_0type_1type_2type_3type_4type_5"

var mapColorRepresentationSurfaceV1ChromaLocation = map[ColorRepresentationSurfaceV1ChromaLocation]string{1: strColorRepresentationSurfaceV1ChromaLocation[0:6], 2: strColorRepresentationSurfaceV1ChromaLocation[6:12], 3: strColorRepresentationSurfaceV1ChromaLocation[12:18], 4: strColorRepresentationSurfaceV1ChromaLocation[18:24], 5: strColorRepresentationSurfaceV1ChromaLocation[24:30], 6: strColorRepresentationSurfaceV1ChromaLocation[30:36]}

func (v ColorRepresentationSurfaceV1ChromaLocation) String() string {
	if str, ok := mapColorRepresentationSurfaceV1ChromaLocation[v]; ok {
		return str
	}
	return fmt.Sprintf("ColorRepresentationSurfaceV1ChromaLocation(%d)", v)
}

// # Destroy the color representation
//
// Destroy the wp_color_representation_surface_v1 object.
//
// Destroying this object unsets all the color representation metadata from
// the surface. See the wp_color_representation_surface_v1 interface
// description for how a compositor handles a surface without color
// representation metadata. Unsetting is double-buffered state, see
// wl_surface.commit.
func (S *ColorRepresentationSurfaceV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set the surface alpha mode
//
// If this protocol object is inert, the protocol error inert is raised.
//
// Assuming an alpha channel exists, it is always linear. The alpha mode
// determines whether and how the color channels include pre-multiplied
// alpha. Using straight alpha might have performance benefits.
//
// Only alpha modes advertised by the compositor are allowed to be used as
// argument for this request. The "alpha_mode" protocol error is raised
// otherwise.
//
// Alpha mode is double buffered, see wl_surface.commit.
func (S *ColorRepresentationSurfaceV1) SetAlphaMode(alphaMode ColorRepresentationSurfaceV1AlphaMode) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(uint32(alphaMode))
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_alpha_mode", uint32(alphaMode))
	}
}

// # Set the matrix coefficients and range
//
// If this protocol object is inert, the protocol error inert is raised.
//
// Set the matrix coefficients and video range which defines the formula
// and the related constants used to derive red, green and blue signals.
// Usually coefficients correspond to MatrixCoefficients code points in
// H.273.
//
// Only combinations advertised by the compositor are allowed to be used as
// argument for this request. The "coefficients" protocol error is raised
// otherwise.
//
// A call to wl_surface.commit verifies that the pixel format and the
// coefficients-range combination in the committed surface contents are
// compatible, if contents exist. The "pixel_format" protocol error is
// raised otherwise.
//
// A pixel format is compatible with the coefficients-range combination if
// the related equations and conventions as defined in H.273 can produce
// the color channels (RGB or YCbCr) of the pixel format.
//
// For the definition of the supported combination, see the
// wp_color_representation_surface_v1::coefficients and
// wp_color_representation_surface_v1::range enums.
//
// The coefficients-range combination is double-buffered, see
// wl_surface.commit.
func (S *ColorRepresentationSurfaceV1) SetCoefficientsAndRange(coefficients ColorRepresentationSurfaceV1Coefficients, _range ColorRepresentationSurfaceV1Range) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(uint32(coefficients))
	M.WriteUint(uint32(_range))
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_coefficients_and_range", uint32(coefficients), uint32(_range))
	}
}

// # Set the chroma location
//
// If this protocol object is inert, the protocol error inert is raised.
//
// Set the chroma location type which defines the position of downsampled
// chroma samples, corresponding to Chroma420SampleLocType code points in
// H.273.
//
// An invalid chroma location enum value raises the "chroma_location"
// protocol error.
//
// A call to wl_surface.commit verifies that the pixel format and chroma
// location type in the committed surface contents are compatible, if
// contents exist. The "pixel_format" protocol error is raised otherwise.
//
// For the definition of the supported chroma location types, see the
// wp_color_representation_surface_v1::chroma_location enum.
//
// The chroma location type is double-buffered, see wl_surface.commit.
func (S *ColorRepresentationSurfaceV1) SetChromaLocation(chromaLocation ColorRepresentationSurfaceV1ChromaLocation) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(uint32(chromaLocation))
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_chroma_location", uint32(chromaLocation))
	}
}
