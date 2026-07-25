// Copyright 2019 Sebastian Wick
// Copyright 2019 Erwin Burema
// Copyright 2020 AMD
// Copyright 2020-2024 Collabora, Ltd.
// Copyright 2024 Xaver Hugl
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

// # Color manager singleton
//
// A singleton global interface used for getting color management extensions
// for wl_surface and wl_output objects, and for creating client defined
// image description objects. The extension interfaces allow
// getting the image description of outputs and setting the image
// description of surfaces.
//
// Compositors should never remove this global.
type ColorManagerV1 wl.Object

type ColorManagerV1Listener struct {
	// # Supported rendering intent
	//
	// When this object is created, it shall immediately send this event once
	// for each rendering intent the compositor supports.
	//
	// A compositor must not advertise intents that are deprecated in the
	// bound version of the interface.
	SupportedIntent func(data any, self ColorManagerV1, renderIntent ColorManagerV1RenderIntent) error

	// # Supported features
	//
	// When this object is created, it shall immediately send this event once
	// for each compositor supported feature listed in the enumeration.
	//
	// A compositor must not advertise features that are deprecated in the
	// bound version of the interface.
	SupportedFeature func(data any, self ColorManagerV1, feature ColorManagerV1Feature) error

	// # Supported named transfer characteristic
	//
	// When this object is created, it shall immediately send this event once
	// for each named transfer function the compositor supports with the
	// parametric image description creator.
	//
	// A compositor must not advertise transfer functions that are deprecated
	// in the bound version of the interface.
	SupportedTfNamed func(data any, self ColorManagerV1, tf ColorManagerV1TransferFunction) error

	// # Supported named primaries
	//
	// When this object is created, it shall immediately send this event once
	// for each named set of primaries the compositor supports with the
	// parametric image description creator.
	//
	// A compositor must not advertise names that are deprecated in the
	// bound version of the interface.
	SupportedPrimariesNamed func(data any, self ColorManagerV1, primaries ColorManagerV1Primaries) error

	// # All features have been sent
	//
	// This event is sent when all supported rendering intents, features,
	// transfer functions and named primaries have been sent.
	Done func(data any, self ColorManagerV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ColorManagerV1Interface = wl.Interface{
	ErrorStr: errorStrColorManagerV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchColorManagerV1SupportedIntent, dispatchColorManagerV1SupportedFeature, dispatchColorManagerV1SupportedTfNamed, dispatchColorManagerV1SupportedPrimariesNamed, dispatchColorManagerV1Done},
	NumFd:    []int{0, 0, 0, 0, 0},
	Name:     "wp_color_manager_v1",
}

func errorStrColorManagerV1(code uint32) string {
	return ColorManagerV1Error(code).String()
}

// SetListener sets the event listener for the ColorManagerV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ColorManagerV1) SetListener(listener ColorManagerV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

type ColorManagerV1Error int32

const (
	ColorManagerV1ErrorUnsupportedFeature ColorManagerV1Error = 0 // Request not supported
	ColorManagerV1ErrorSurfaceExists      ColorManagerV1Error = 1 // Color management surface exists already
)

const strColorManagerV1Error = "unsupported_featuresurface_exists"

var idxColorManagerV1Error = [...]uint8{0, 19, 33}

func (v ColorManagerV1Error) String() string {
	if v < 0 || v >= ColorManagerV1Error(len(idxColorManagerV1Error)-1) {
		return fmt.Sprintf("ColorManagerV1Error(%d)", v)
	}
	return strColorManagerV1Error[idxColorManagerV1Error[v]:idxColorManagerV1Error[v+1]]
}

// # Rendering intents
//
// See the ICC.1:2022 specification from the International Color Consortium
// for more details about rendering intents.
//
// The principles of ICC defined rendering intents apply with all types of
// image descriptions, not only those with ICC file profiles.
//
// Compositors must support the perceptual rendering intent. Other
// rendering intents are optional.
type ColorManagerV1RenderIntent int32

const (
	ColorManagerV1RenderIntentPerceptual  ColorManagerV1RenderIntent = 0 // Perceptual
	ColorManagerV1RenderIntentRelative    ColorManagerV1RenderIntent = 1 // Media-relative colorimetric
	ColorManagerV1RenderIntentSaturation  ColorManagerV1RenderIntent = 2 // Saturation
	ColorManagerV1RenderIntentAbsolute    ColorManagerV1RenderIntent = 3 // ICC-absolute colorimetric
	ColorManagerV1RenderIntentRelativeBpc ColorManagerV1RenderIntent = 4 // Media-relative colorimetric + black point compensation
	// # ICC-absolute colorimetric without adaptation
	//
	// This rendering intent is a modified absolute rendering intent that
	// assumes the viewer is not adapted to the display white point, so no
	// chromatic adaptation between surface and display is done.
	// This can be useful for color proofing applications.
	ColorManagerV1RenderIntentAbsoluteNoAdaptation ColorManagerV1RenderIntent = 5
)

const strColorManagerV1RenderIntent = "perceptualrelativesaturationabsoluterelative_bpcabsolute_no_adaptation"

var idxColorManagerV1RenderIntent = [...]uint8{0, 10, 18, 28, 36, 48, 70}

func (v ColorManagerV1RenderIntent) String() string {
	if v < 0 || v >= ColorManagerV1RenderIntent(len(idxColorManagerV1RenderIntent)-1) {
		return fmt.Sprintf("ColorManagerV1RenderIntent(%d)", v)
	}
	return strColorManagerV1RenderIntent[idxColorManagerV1RenderIntent[v]:idxColorManagerV1RenderIntent[v+1]]
}

// Compositor supported features
type ColorManagerV1Feature int32

const (
	ColorManagerV1FeatureIccV2V4       ColorManagerV1Feature = 0 // create_icc_creator request
	ColorManagerV1FeatureParametric    ColorManagerV1Feature = 1 // create_parametric_creator request
	ColorManagerV1FeatureSetPrimaries  ColorManagerV1Feature = 2 // Parametric set_primaries request
	ColorManagerV1FeatureSetTfPower    ColorManagerV1Feature = 3 // Parametric set_tf_power request
	ColorManagerV1FeatureSetLuminances ColorManagerV1Feature = 4 // Parametric set_luminances request
	// # Parametric set_mastering_display_primaries request
	//
	// The compositor supports set_mastering_display_primaries request with a
	// target color volume fully contained inside the primary color volume.
	ColorManagerV1FeatureSetMasteringDisplayPrimaries ColorManagerV1Feature = 5
	// # Parametric target exceeds primary color volume
	//
	// The compositor additionally supports target color volumes that
	// extend outside of the primary color volume.
	//
	// This can only be advertised if feature set_mastering_display_primaries
	// is supported as well.
	ColorManagerV1FeatureExtendedTargetVolume ColorManagerV1Feature = 6
	ColorManagerV1FeatureWindowsScrgb         ColorManagerV1Feature = 7 // create_windows_scrgb request
	ColorManagerV1FeatureWindowsBt2100        ColorManagerV1Feature = 8 // create_windows_bt2100 request
)

const strColorManagerV1Feature = "icc_v2_v4parametricset_primariesset_tf_powerset_luminancesset_mastering_display_primariesextended_target_volumewindows_scrgbwindows_bt2100"

var idxColorManagerV1Feature = [...]uint8{0, 9, 19, 32, 44, 58, 89, 111, 124, 138}

func (v ColorManagerV1Feature) String() string {
	if v < 0 || v >= ColorManagerV1Feature(len(idxColorManagerV1Feature)-1) {
		return fmt.Sprintf("ColorManagerV1Feature(%d)", v)
	}
	return strColorManagerV1Feature[idxColorManagerV1Feature[v]:idxColorManagerV1Feature[v+1]]
}

// # Named color primaries
//
// Named color primaries used to encode well-known sets of primaries.
//
// A value of 0 is invalid and will never be present in the list of enums.
type ColorManagerV1Primaries int32

const (
	// # Color primaries for the sRGB color space as defined by the BT.709 standard
	//
	// Color primaries as defined by
	//   - Rec. ITU-R BT.709-6
	//   - Rec. ITU-R BT.1361-0 conventional colour gamut system and extended
	//     colour gamut system (historical)
	//   - IEC 61966-2-1 sRGB or sYCC
	//   - IEC 61966-2-4
	//   - Society of Motion Picture and Television Engineers (SMPTE) RP 177
	//     (1993) Annex B
	ColorManagerV1PrimariesSrgb ColorManagerV1Primaries = 1
	// # Color primaries for PAL-M as defined by the BT.470 standard
	//
	// Color primaries as defined by
	//   - Rec. ITU-R BT.470-6 System M (historical)
	//   - United States National Television System Committee 1953
	//     Recommendation for transmission standards for color television
	//   - United States Federal Communications Commission (2003) Title 47 Code
	//     of Federal Regulations 73.682 (a)(20)
	ColorManagerV1PrimariesPalM ColorManagerV1Primaries = 2
	// # Color primaries for PAL as defined by the BT.601 standard
	//
	// Color primaries as defined by
	// - Rec. ITU-R BT.470-6 System B, G (historical)
	// - Rec. ITU-R BT.601-7 625
	// - Rec. ITU-R BT.1358-0 625 (historical)
	// - Rec. ITU-R BT.1700-0 625 PAL and 625 SECAM
	ColorManagerV1PrimariesPal ColorManagerV1Primaries = 3
	// # Color primaries for NTSC as defined by the BT.601 standard
	//
	// Color primaries as defined by
	// - Rec. ITU-R BT.601-7 525
	// - Rec. ITU-R BT.1358-1 525 or 625 (historical)
	// - Rec. ITU-R BT.1700-0 NTSC
	// - SMPTE 170M (2004)
	// - SMPTE 240M (1999) (historical)
	ColorManagerV1PrimariesNtsc ColorManagerV1Primaries = 4
	// # Generic film with colour filters using Illuminant C
	//
	// Color primaries as defined by Recommendation ITU-T H.273
	// "Coding-independent code points for video signal type identification"
	// for "generic film".
	ColorManagerV1PrimariesGenericFilm ColorManagerV1Primaries = 5
	// # Color primaries as defined by the BT.2020 and BT.2100 standard
	//
	// Color primaries as defined by
	// - Rec. ITU-R BT.2020-2
	// - Rec. ITU-R BT.2100-0
	ColorManagerV1PrimariesBt2020 ColorManagerV1Primaries = 6
	// # Color primaries of the full CIE 1931 XYZ color space
	//
	// Color primaries as defined as the maximum of the CIE 1931 XYZ color
	// space by
	// - SMPTE ST 428-1
	// - (CIE 1931 XYZ as in ISO 11664-1)
	ColorManagerV1PrimariesCie1931Xyz ColorManagerV1Primaries = 7
	// # Color primaries of the DCI P3 color space as defined by the SMPTE RP 431 standard
	//
	// Color primaries as defined by Digital Cinema System and published in
	// SMPTE RP 431-2 (2011).
	ColorManagerV1PrimariesDciP3 ColorManagerV1Primaries = 8
	// # Color primaries of Display P3 variant of the DCI-P3 color space as defined by the SMPTE EG 432 standard
	//
	// Color primaries as defined by Digital Cinema System and published in
	// SMPTE EG 432-1 (2010).
	ColorManagerV1PrimariesDisplayP3 ColorManagerV1Primaries = 9
	// # Color primaries of the Adobe RGB color space as defined by the ISO 12640 standard
	//
	// Color primaries as defined by Adobe as "Adobe RGB" and later published
	// by ISO 12640-4 (2011).
	ColorManagerV1PrimariesAdobeRgb ColorManagerV1Primaries = 10
)

const strColorManagerV1Primaries = "srgbpal_mpalntscgeneric_filmbt2020cie1931_xyzdci_p3display_p3adobe_rgb"

var mapColorManagerV1Primaries = map[ColorManagerV1Primaries]string{1: strColorManagerV1Primaries[0:4], 10: strColorManagerV1Primaries[61:70], 2: strColorManagerV1Primaries[4:9], 3: strColorManagerV1Primaries[9:12], 4: strColorManagerV1Primaries[12:16], 5: strColorManagerV1Primaries[16:28], 6: strColorManagerV1Primaries[28:34], 7: strColorManagerV1Primaries[34:45], 8: strColorManagerV1Primaries[45:51], 9: strColorManagerV1Primaries[51:61]}

func (v ColorManagerV1Primaries) String() string {
	if str, ok := mapColorManagerV1Primaries[v]; ok {
		return str
	}
	return fmt.Sprintf("ColorManagerV1Primaries(%d)", v)
}

// # Named transfer functions
//
// Named transfer functions used to represent well-known transfer
// characteristics of displays.
//
// A value of 0 is invalid and will never be present in the list of enums.
//
// See appendix.md for the formulae.
type ColorManagerV1TransferFunction int32

const (
	// # BT.1886 display transfer characteristic
	//
	// Rec. ITU-R BT.1886 is the display transfer characteristic assumed by
	// - Rec. ITU-R BT.601-7 525 and 625
	// - Rec. ITU-R BT.709-6
	// - Rec. ITU-R BT.2020-2
	//
	// This TF implies these default luminances from Rec. ITU-R BT.2035:
	// - primary color volume minimum: 0.01 cd/m²
	// - primary color volume maximum: 100 cd/m²
	// - reference white: 100 cd/m²
	ColorManagerV1TransferFunctionBt1886 ColorManagerV1TransferFunction = 1
	// # Assumed display gamma 2.2 transfer function
	//
	// Transfer characteristics as defined by
	//   - Rec. ITU-R BT.470-6 System M (historical)
	//   - United States National Television System Committee 1953
	//     Recommendation for transmission standards for color television
	//   - United States Federal Communications Commission (2003) Title 47 Code
	//     of Federal Regulations 73.682 (a) (20)
	//   - Rec. ITU-R BT.1700-0 625 PAL and 625 SECAM
	//   - IEC 61966-2-1 (reference display)
	ColorManagerV1TransferFunctionGamma22 ColorManagerV1TransferFunction = 2
	// # Assumed display gamma 2.8 transfer function
	//
	// Transfer characteristics as defined by
	// - Rec. ITU-R BT.470-6 System B, G (historical)
	ColorManagerV1TransferFunctionGamma28 ColorManagerV1TransferFunction = 3
	// # SMPTE ST 240 transfer function
	//
	// Transfer characteristics as defined by
	// - SMPTE ST 240 (1999)
	ColorManagerV1TransferFunctionSt240 ColorManagerV1TransferFunction = 4
	// # Extended linear transfer function
	//
	// Linear transfer function defined over all real numbers.
	// Normalised electrical values are equal the normalised optical values.
	ColorManagerV1TransferFunctionExtLinear ColorManagerV1TransferFunction = 5
	// # Logarithmic 100:1 transfer function
	//
	// Logarithmic transfer characteristic (100:1 range).
	ColorManagerV1TransferFunctionLog100 ColorManagerV1TransferFunction = 6
	// # Logarithmic (100*Sqrt(10) : 1) transfer function
	//
	// Logarithmic transfer characteristic (100 * Sqrt(10) : 1 range).
	ColorManagerV1TransferFunctionLog316 ColorManagerV1TransferFunction = 7
	// # IEC 61966-2-4 transfer function
	//
	// Transfer characteristics as defined by
	// - IEC 61966-2-4
	ColorManagerV1TransferFunctionXvycc ColorManagerV1TransferFunction = 8
	// # Deprecated (ambiguous sRGB transfer function)
	//
	// Transfer characteristics as defined by
	// - IEC 61966-2-1 sRGB
	//
	// As a rule of thumb, use gamma22 for video, motion picture and
	// computer graphics, or compound_power_2_4 for ICC calibrated print
	// workflows.
	//
	// Deprecated: This item was deprecated in version 2.
	ColorManagerV1TransferFunctionSrgb ColorManagerV1TransferFunction = 9
	// # Deprecated (Extended sRGB piece-wise transfer function)
	//
	// Transfer characteristics as defined by
	// - IEC 61966-2-1 sYCC
	//
	// Deprecated: This item was deprecated in version 2.
	ColorManagerV1TransferFunctionExtSrgb ColorManagerV1TransferFunction = 10
	// # Perceptual quantizer transfer function
	//
	// Transfer characteristics as defined by
	// - SMPTE ST 2084 (2014) for 10-, 12-, 14- and 16-bit systems
	// - Rec. ITU-R BT.2100-2 perceptual quantization (PQ) system
	//
	// This TF implies these default luminances
	// - primary color volume minimum: 0.005 cd/m²
	// - primary color volume maximum: 10000 cd/m²
	// - reference white: 203 cd/m²
	//
	// The difference between the primary color volume minimum and maximum
	// must be approximately 10000 cd/m² as that is the swing of the EOTF
	// defined by ST 2084 and BT.2100. The default value for the
	// reference white is a protocol addition: it is suggested by
	// Report ITU-R BT.2408-7 and is not part of ST 2084 or BT.2100.
	ColorManagerV1TransferFunctionSt2084Pq ColorManagerV1TransferFunction = 11
	// # SMPTE ST 428 transfer function
	//
	// Transfer characteristics as defined by
	// - SMPTE ST 428-1 (2019)
	ColorManagerV1TransferFunctionSt428 ColorManagerV1TransferFunction = 12
	// # Hybrid log-gamma transfer function
	//
	// Transfer characteristics as defined by
	// - ARIB STD-B67 (2015)
	// - Rec. ITU-R BT.2100-2 hybrid log-gamma (HLG) system
	//
	// This TF implies these default luminances
	// - primary color volume minimum: 0.005 cd/m²
	// - primary color volume maximum: 1000 cd/m²
	// - reference white: 203 cd/m²
	//
	// HLG is a relative display-referred signal with a specified
	// non-linear mapping to the display peak luminance (the HLG OOTF).
	// All absolute luminance values used here for HLG assume a 1000 cd/m²
	// peak display.
	//
	// The default value for the reference white is a protocol addition:
	// it is suggested by Report ITU-R BT.2408-7 and is not part of
	// ARIB STD-B67 or BT.2100.
	ColorManagerV1TransferFunctionHlg ColorManagerV1TransferFunction = 13
	// # IEC 61966-2-1 encoding function
	//
	// Encoding characteristics as defined by IEC 61966-2-1, for displays
	// that invert the encoding function.
	ColorManagerV1TransferFunctionCompoundPower24 ColorManagerV1TransferFunction = 14
)

const strColorManagerV1TransferFunction = "bt1886gamma22gamma28st240ext_linearlog_100log_316xvyccsrgbext_srgbst2084_pqst428hlgcompound_power_2_4"

var mapColorManagerV1TransferFunction = map[ColorManagerV1TransferFunction]string{1: strColorManagerV1TransferFunction[0:6], 10: strColorManagerV1TransferFunction[58:66], 11: strColorManagerV1TransferFunction[66:75], 12: strColorManagerV1TransferFunction[75:80], 13: strColorManagerV1TransferFunction[80:83], 14: strColorManagerV1TransferFunction[83:101], 2: strColorManagerV1TransferFunction[6:13], 3: strColorManagerV1TransferFunction[13:20], 4: strColorManagerV1TransferFunction[20:25], 5: strColorManagerV1TransferFunction[25:35], 6: strColorManagerV1TransferFunction[35:42], 7: strColorManagerV1TransferFunction[42:49], 8: strColorManagerV1TransferFunction[49:54], 9: strColorManagerV1TransferFunction[54:58]}

func (v ColorManagerV1TransferFunction) String() string {
	if str, ok := mapColorManagerV1TransferFunction[v]; ok {
		return str
	}
	return fmt.Sprintf("ColorManagerV1TransferFunction(%d)", v)
}

func dispatchColorManagerV1SupportedIntent(O wl.Object, M wl.Message) error {
	renderIntent, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ColorManagerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "supported_intent", uint32(renderIntent))
		return nil
	}

	F := L.SupportedIntent
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "supported_intent", uint32(renderIntent))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ColorManagerV1(O), ColorManagerV1RenderIntent(renderIntent))
	}
	return R
}

func dispatchColorManagerV1SupportedFeature(O wl.Object, M wl.Message) error {
	feature, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ColorManagerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "supported_feature", uint32(feature))
		return nil
	}

	F := L.SupportedFeature
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "supported_feature", uint32(feature))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ColorManagerV1(O), ColorManagerV1Feature(feature))
	}
	return R
}

func dispatchColorManagerV1SupportedTfNamed(O wl.Object, M wl.Message) error {
	tf, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ColorManagerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "supported_tf_named", uint32(tf))
		return nil
	}

	F := L.SupportedTfNamed
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "supported_tf_named", uint32(tf))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ColorManagerV1(O), ColorManagerV1TransferFunction(tf))
	}
	return R
}

func dispatchColorManagerV1SupportedPrimariesNamed(O wl.Object, M wl.Message) error {
	primaries, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ColorManagerV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "supported_primaries_named", uint32(primaries))
		return nil
	}

	F := L.SupportedPrimariesNamed
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "supported_primaries_named", uint32(primaries))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ColorManagerV1(O), ColorManagerV1Primaries(primaries))
	}
	return R
}

func dispatchColorManagerV1Done(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(ColorManagerV1Listener)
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
		R = F(O.GetData(), ColorManagerV1(O))
	}
	return R
}

// # Destroy the color manager
//
// Destroy the wp_color_manager_v1 object. This does not affect any other
// objects in any way.
func (S *ColorManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create a color management interface for a wl_output
//
// This creates a new wp_color_management_output_v1 object for the
// given wl_output.
//
// See the wp_color_management_output_v1 interface for more details.
func (S *ColorManagerV1) GetOutput(output wl.Output) ColorManagementOutputV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ColorManagementOutputV1Interface)
	M.WriteObject(wl.Object(output), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_output", wl.NewId(R), wl.Object(output))
	}
	return ColorManagementOutputV1(R)
}

// # Create a color management interface for a wl_surface
//
// If a wp_color_management_surface_v1 object already exists for the given
// wl_surface, the protocol error surface_exists is raised.
//
// This creates a new color wp_color_management_surface_v1 object for the
// given wl_surface.
//
// See the wp_color_management_surface_v1 interface for more details.
func (S *ColorManagerV1) GetSurface(surface wl.Surface) ColorManagementSurfaceV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ColorManagementSurfaceV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_surface", wl.NewId(R), wl.Object(surface))
	}
	return ColorManagementSurfaceV1(R)
}

// # Create a color management feedback interface
//
// This creates a new color wp_color_management_surface_feedback_v1 object
// for the given wl_surface.
//
// See the wp_color_management_surface_feedback_v1 interface for more
// details.
func (S *ColorManagerV1) GetSurfaceFeedback(surface wl.Surface) ColorManagementSurfaceFeedbackV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ColorManagementSurfaceFeedbackV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_surface_feedback", wl.NewId(R), wl.Object(surface))
	}
	return ColorManagementSurfaceFeedbackV1(R)
}

// # Make a new ICC-based image description creator object
//
// Makes a new ICC-based image description creator object with all
// properties initially unset. The client can then use the object's
// interface to define all the required properties for an image description
// and finally create a wp_image_description_v1 object.
//
// This request can be used when the compositor advertises
// wp_color_manager_v1.feature.icc_v2_v4.
// Otherwise this request raises the protocol error unsupported_feature.
func (S *ColorManagerV1) CreateIccCreator() ImageDescriptionCreatorIccV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageDescriptionCreatorIccV1Interface)
	M.WriteHeader(O.GetId(), 4)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_icc_creator", wl.NewId(R))
	}
	return ImageDescriptionCreatorIccV1(R)
}

// # Make a new parametric image description creator object
//
// Makes a new parametric image description creator object with all
// properties initially unset. The client can then use the object's
// interface to define all the required properties for an image description
// and finally create a wp_image_description_v1 object.
//
// This request can be used when the compositor advertises
// wp_color_manager_v1.feature.parametric.
// Otherwise this request raises the protocol error unsupported_feature.
func (S *ColorManagerV1) CreateParametricCreator() ImageDescriptionCreatorParamsV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageDescriptionCreatorParamsV1Interface)
	M.WriteHeader(O.GetId(), 5)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_parametric_creator", wl.NewId(R))
	}
	return ImageDescriptionCreatorParamsV1(R)
}

// # Create Windows-scRGB image description object
//
// This creates a pre-defined image description for the so-called
// Windows-scRGB stimulus encoding. This comes from the Windows 10 handling
// of its own definition of an scRGB color space for an HDR screen
// driven in BT.2100/PQ signalling mode.
//
// Windows-scRGB uses sRGB (BT.709) color primaries and white point.
// The transfer characteristic is extended linear.
//
// The nominal color channel value range is extended, meaning it includes
// negative and greater than 1.0 values. Negative values are used to
// escape the sRGB color gamut boundaries. To make use of the extended
// range, the client needs to use a pixel format that can represent those
// values, e.g. floating-point 16 bits per channel.
//
// Nominal color value R=G=B=0.0 corresponds to BT.2100/PQ system
// 0 cd/m², and R=G=B=1.0 corresponds to BT.2100/PQ system 80 cd/m².
// The maximum is R=G=B=125.0 corresponding to 10k cd/m².
//
// Windows-scRGB is displayed by Windows 10 by converting it to
// BT.2100/PQ, maintaining the CIE 1931 chromaticity and mapping the
// luminance as above. No adjustment is made to the signal to account
// for the viewing conditions.
//
// The reference white level of Windows-scRGB is unknown. If a
// reference white level must be assumed for compositor processing, it
// should be R=G=B=2.5375 corresponding to 203 cd/m² of Report ITU-R
// BT.2408-7.
//
// The target color volume of Windows-scRGB is unknown. The color gamut
// may be anything between sRGB and BT.2100.
//
// Note: EGL_EXT_gl_colorspace_scrgb_linear definition differs from
// Windows-scRGB by using R=G=B=1.0 as the reference white level, while
// Windows-scRGB reference white level is unknown or varies. However,
// it seems probable that Windows implements both
// EGL_EXT_gl_colorspace_scrgb_linear and Vulkan
// VK_COLOR_SPACE_EXTENDED_SRGB_LINEAR_EXT as Windows-scRGB.
//
// This request can be used when the compositor advertises
// wp_color_manager_v1.feature.windows_scrgb.
// Otherwise this request raises the protocol error unsupported_feature.
//
// The resulting image description object does not allow get_information
// request. The wp_image_description_v1.ready event shall be sent.
func (S *ColorManagerV1) CreateWindowsScrgb() ImageDescriptionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageDescriptionV1Interface)
	M.WriteHeader(O.GetId(), 6)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_windows_scrgb", wl.NewId(R))
	}
	return ImageDescriptionV1(R)
}

// # Create an image description from a reference
//
// This request retrieves the image description backing a reference.
//
// The get_information request can be used if and only if the request that
// creates the reference allows it.
func (S *ColorManagerV1) GetImageDescription(reference ImageDescriptionReferenceV1) ImageDescriptionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageDescriptionV1Interface)
	M.WriteObject(wl.Object(reference), false)
	M.WriteHeader(O.GetId(), 7)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_image_description", wl.NewId(R), wl.Object(reference))
	}
	return ImageDescriptionV1(R)
}

// # Create Windows-BT.2100 image description object
//
// This creates a pre-defined image description for the so-called
// Windows-BT.2100 stimulus encoding. This comes from the Windows 10
// handling of its own definition of a BT.2100 color space for an HDR
// screen driven in BT.2100/PQ signalling mode.
//
// Windows-BT.2100 uses BT.2020 color primaries and white point.
// The transfer characteristic is st2084_pq.
//
// Windows-BT.2100 is generally displayed by Windows 10 without any
// adjustments to the signal to account for viewing conditions.
//
// The reference white level of Windows-BT.2100 is unknown. If a
// reference white level must be assumed for compositor processing, it
// should be 203 cd/m² of Report ITU-R BT.2408-7.
//
// The target color volume of Windows-BT.2100 is unknown. The color gamut
// may be anything up to BT.2100.
//
// This request can be used when the compositor advertises
// wp_color_manager_v1.feature.windows_bt2100.
// Otherwise this request raises the protocol error unsupported_feature.
//
// The resulting image description object does not allow get_information
// request. The wp_image_description_v1.ready event shall be sent.
func (S *ColorManagerV1) CreateWindowsBt2100() ImageDescriptionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageDescriptionV1Interface)
	M.WriteHeader(O.GetId(), 8)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_windows_bt2100", wl.NewId(R))
	}
	return ImageDescriptionV1(R)
}

// # Output color properties
//
// A wp_color_management_output_v1 describes the color properties of an
// output.
//
// The wp_color_management_output_v1 is associated with the wl_output global
// underlying the wl_output object. Therefore the client destroying the
// wl_output object has no impact, but the compositor removing the output
// global makes the wp_color_management_output_v1 object inert.
type ColorManagementOutputV1 wl.Object

type ColorManagementOutputV1Listener struct {
	// # Image description changed
	//
	// This event is sent whenever the image description of the output changed,
	// followed by one wl_output.done event common to output events across all
	// extensions.
	//
	// If the client wants to use the updated image description, it needs to do
	// get_image_description again, because image description objects are
	// immutable.
	ImageDescriptionChanged func(data any, self ColorManagementOutputV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ColorManagementOutputV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchColorManagementOutputV1ImageDescriptionChanged},
	NumFd:    []int{0},
	Name:     "wp_color_management_output_v1",
}

// SetListener sets the event listener for the ColorManagementOutputV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ColorManagementOutputV1) SetListener(listener ColorManagementOutputV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchColorManagementOutputV1ImageDescriptionChanged(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(ColorManagementOutputV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "image_description_changed")
		return nil
	}

	F := L.ImageDescriptionChanged
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "image_description_changed")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ColorManagementOutputV1(O))
	}
	return R
}

// # Destroy the color management output
//
// Destroy the color wp_color_management_output_v1 object. This does not
// affect any remaining protocol objects.
func (S *ColorManagementOutputV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Get the image description of the output
//
// This creates a new wp_image_description_v1 object for the current image
// description of the output. There always is exactly one image description
// active for an output so the client should destroy the image description
// created by earlier invocations of this request. This request is usually
// sent as a reaction to the image_description_changed event or when
// creating a wp_color_management_output_v1 object.
//
// The image description of an output represents the color encoding the
// output expects. There might be performance and power advantages, as well
// as improved color reproduction, if a content update matches the image
// description of the output it is being shown on. If a content update is
// shown on any other output than the one it matches the image description
// of, then the color reproduction on those outputs might be considerably
// worse.
//
// The created wp_image_description_v1 object preserves the image
// description of the output from the time the object was created.
//
// The resulting image description object allows get_information request.
//
// If this protocol object is inert, the resulting image description object
// shall immediately deliver the wp_image_description_v1.failed event with
// the no_output cause.
//
// If the interface version is inadequate for the output's image
// description, meaning that the client does not support all the events
// needed to deliver the crucial information, the resulting image
// description object shall immediately deliver the
// wp_image_description_v1.failed event with the low_version cause.
//
// Otherwise the object shall immediately deliver the ready event.
func (S *ColorManagementOutputV1) GetImageDescription() ImageDescriptionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageDescriptionV1Interface)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_image_description", wl.NewId(R))
	}
	return ImageDescriptionV1(R)
}

// # Color management extension to a surface
//
// A wp_color_management_surface_v1 allows the client to set the color
// space and HDR properties of a surface.
//
// If the wl_surface associated with the wp_color_management_surface_v1 is
// destroyed, the wp_color_management_surface_v1 object becomes inert.
type ColorManagementSurfaceV1 wl.Object

// Note: Do not modify this variable.
var ColorManagementSurfaceV1Interface = wl.Interface{
	ErrorStr: errorStrColorManagementSurfaceV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_color_management_surface_v1",
}

func errorStrColorManagementSurfaceV1(code uint32) string {
	return ColorManagementSurfaceV1Error(code).String()
}

// Protocol errors
type ColorManagementSurfaceV1Error int32

const (
	ColorManagementSurfaceV1ErrorRenderIntent     ColorManagementSurfaceV1Error = 0 // Unsupported rendering intent
	ColorManagementSurfaceV1ErrorImageDescription ColorManagementSurfaceV1Error = 1 // Invalid image description
	ColorManagementSurfaceV1ErrorInert            ColorManagementSurfaceV1Error = 2 // Forbidden request on inert object
)

const strColorManagementSurfaceV1Error = "render_intentimage_descriptioninert"

var idxColorManagementSurfaceV1Error = [...]uint8{0, 13, 30, 35}

func (v ColorManagementSurfaceV1Error) String() string {
	if v < 0 || v >= ColorManagementSurfaceV1Error(len(idxColorManagementSurfaceV1Error)-1) {
		return fmt.Sprintf("ColorManagementSurfaceV1Error(%d)", v)
	}
	return strColorManagementSurfaceV1Error[idxColorManagementSurfaceV1Error[v]:idxColorManagementSurfaceV1Error[v+1]]
}

// # Destroy the color management interface for a surface
//
// Destroy the wp_color_management_surface_v1 object and do the same as
// unset_image_description.
func (S *ColorManagementSurfaceV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set the surface image description
//
// If this protocol object is inert, the protocol error inert is raised.
//
// Set the image description of the underlying surface. The image
// description and rendering intent are double-buffered state, see
// wl_surface.commit.
//
// It is the client's responsibility to understand the image description
// it sets on a surface, and to provide content that matches that image
// description. Compositors might convert images to match their own or any
// other image descriptions.
//
// Image descriptions which are not ready (see wp_image_description_v1)
// are forbidden in this request, and in such case the protocol error
// image_description is raised.
//
// All image descriptions which are ready (see wp_image_description_v1)
// are allowed and must always be accepted by the compositor.
//
// When an image description is set on a surface, it establishes an
// explicit link between surface pixel values and surface colorimetry.
// This link may be undefined for some pixel values, see the image
// description creator interfaces for the conditions. Non-finite
// floating-point values (NaN, Inf) always have an undefined colorimetry.
//
// A rendering intent provides the client's preference on how surface
// colorimetry should be mapped to each output. The render_intent value
// must be one advertised by the compositor with
// wp_color_manager_v1.render_intent event, otherwise the protocol error
// render_intent is raised.
//
// By default, a surface does not have an associated image description
// nor a rendering intent. The handling of color on such surfaces is
// compositor implementation defined. Compositors should handle such
// surfaces as sRGB, but may handle them differently if they have specific
// requirements.
//
// Setting the image description has copy semantics; after this request,
// the image description can be immediately destroyed without affecting
// the pending state of the surface.
func (S *ColorManagementSurfaceV1) SetImageDescription(imageDescription ImageDescriptionV1, renderIntent ColorManagerV1RenderIntent) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(imageDescription), false)
	M.WriteUint(uint32(renderIntent))
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_image_description", wl.Object(imageDescription), uint32(renderIntent))
	}
}

// # Remove the surface image description
//
// If this protocol object is inert, the protocol error inert is raised.
//
// This request removes any image description from the surface. See
// set_image_description for how a compositor handles a surface without
// an image description. This is double-buffered state, see
// wl_surface.commit.
func (S *ColorManagementSurfaceV1) UnsetImageDescription() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "unset_image_description")
	}
}

// # Color management extension to a surface
//
// A wp_color_management_surface_feedback_v1 allows the client to get the
// preferred image description of a surface.
//
// If the wl_surface associated with this object is destroyed, the
// wp_color_management_surface_feedback_v1 object becomes inert.
type ColorManagementSurfaceFeedbackV1 wl.Object

type ColorManagementSurfaceFeedbackV1Listener struct {
	// # The preferred image description changed (32-bit)
	//
	// Starting from interface version 2, 'preferred_changed2' is sent instead
	// of this event. See the 'preferred_changed2' event for the definition.
	//
	// Deprecated: This item was deprecated in version 2.
	PreferredChanged func(data any, self ColorManagementSurfaceFeedbackV1, identity uint32) error

	// # The preferred image description changed
	//
	// The preferred image description is the one which likely has the most
	// performance and/or quality benefits for the compositor if used by the
	// client for its wl_surface contents. This event is sent whenever the
	// compositor changes the wl_surface's preferred image description.
	//
	// This event sends the identity of the new preferred state as the argument,
	// so clients who are aware of the image description already can reuse it.
	// Otherwise, if the client client wants to know what the preferred image
	// description is, it shall use the get_preferred request.
	//
	// The preferred image description is not automatically used for anything.
	// It is only a hint, and clients may set any valid image description with
	// set_image_description, but there might be performance and color accuracy
	// improvements by providing the wl_surface contents in the preferred
	// image description. Therefore clients that can, should render according
	// to the preferred image description
	PreferredChanged2 func(data any, self ColorManagementSurfaceFeedbackV1, identityHi uint32, identityLo uint32) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ColorManagementSurfaceFeedbackV1Interface = wl.Interface{
	ErrorStr: errorStrColorManagementSurfaceFeedbackV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchColorManagementSurfaceFeedbackV1PreferredChanged, dispatchColorManagementSurfaceFeedbackV1PreferredChanged2},
	NumFd:    []int{0, 0},
	Name:     "wp_color_management_surface_feedback_v1",
}

func errorStrColorManagementSurfaceFeedbackV1(code uint32) string {
	return ColorManagementSurfaceFeedbackV1Error(code).String()
}

// SetListener sets the event listener for the ColorManagementSurfaceFeedbackV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ColorManagementSurfaceFeedbackV1) SetListener(listener ColorManagementSurfaceFeedbackV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

// Protocol errors
type ColorManagementSurfaceFeedbackV1Error int32

const (
	ColorManagementSurfaceFeedbackV1ErrorInert              ColorManagementSurfaceFeedbackV1Error = 0 // Forbidden request on inert object
	ColorManagementSurfaceFeedbackV1ErrorUnsupportedFeature ColorManagementSurfaceFeedbackV1Error = 1 // Attempted to use an unsupported feature
)

const strColorManagementSurfaceFeedbackV1Error = "inertunsupported_feature"

var idxColorManagementSurfaceFeedbackV1Error = [...]uint8{0, 5, 24}

func (v ColorManagementSurfaceFeedbackV1Error) String() string {
	if v < 0 || v >= ColorManagementSurfaceFeedbackV1Error(len(idxColorManagementSurfaceFeedbackV1Error)-1) {
		return fmt.Sprintf("ColorManagementSurfaceFeedbackV1Error(%d)", v)
	}
	return strColorManagementSurfaceFeedbackV1Error[idxColorManagementSurfaceFeedbackV1Error[v]:idxColorManagementSurfaceFeedbackV1Error[v+1]]
}

func dispatchColorManagementSurfaceFeedbackV1PreferredChanged(O wl.Object, M wl.Message) error {
	identity, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ColorManagementSurfaceFeedbackV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "preferred_changed", identity)
		return nil
	}

	F := L.PreferredChanged
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "preferred_changed", identity)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ColorManagementSurfaceFeedbackV1(O), identity)
	}
	return R
}

func dispatchColorManagementSurfaceFeedbackV1PreferredChanged2(O wl.Object, M wl.Message) error {
	identityHi, err := M.ReadUint()
	if err != nil {
		return err
	}
	identityLo, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ColorManagementSurfaceFeedbackV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "preferred_changed2", identityHi, identityLo)
		return nil
	}

	F := L.PreferredChanged2
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "preferred_changed2", identityHi, identityLo)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ColorManagementSurfaceFeedbackV1(O), identityHi, identityLo)
	}
	return R
}

// # Destroy the color management interface for a surface
//
// Destroy the wp_color_management_surface_feedback_v1 object.
func (S *ColorManagementSurfaceFeedbackV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Get the preferred image description
//
// If this protocol object is inert, the protocol error inert is raised.
//
// The preferred image description represents the compositor's preferred
// color encoding for this wl_surface at the current time. There might be
// performance and power advantages, as well as improved color
// reproduction, if the image description of a content update matches the
// preferred image description.
//
// This creates a new wp_image_description_v1 object for the currently
// preferred image description for the wl_surface. The client should
// stop using and destroy the image descriptions created by earlier
// invocations of this request for the associated wl_surface.
// This request is usually sent as a reaction to the preferred_changed
// event or when creating a wp_color_management_surface_feedback_v1 object
// if the client is capable of adapting to image descriptions.
//
// The created wp_image_description_v1 object preserves the preferred image
// description of the wl_surface from the time the object was created.
//
// The resulting image description object allows get_information request.
//
// If the image description is parametric, the client should set it on its
// wl_surface only if the image description is an exact match with the
// client content. Particularly if everything else matches, but the target
// color volume is greater than what the client needs, the client should
// create its own parameric image description with its exact parameters.
//
// If the interface version is inadequate for the preferred image
// description, meaning that the client does not support all the
// events needed to deliver the crucial information, the resulting image
// description object shall immediately deliver the
// wp_image_description_v1.failed event with the low_version cause,
// otherwise the object shall immediately deliver the ready event.
func (S *ColorManagementSurfaceFeedbackV1) GetPreferred() ImageDescriptionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageDescriptionV1Interface)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_preferred", wl.NewId(R))
	}
	return ImageDescriptionV1(R)
}

// # Get the preferred image description
//
// The same description as for get_preferred applies, except the returned
// image description is guaranteed to be parametric. This is meant for
// clients that can only deal with parametric image descriptions.
//
// If the compositor doesn't support parametric image descriptions, the
// unsupported_feature error is emitted.
func (S *ColorManagementSurfaceFeedbackV1) GetPreferredParametric() ImageDescriptionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageDescriptionV1Interface)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_preferred_parametric", wl.NewId(R))
	}
	return ImageDescriptionV1(R)
}

// # Holder of image description ICC information
//
// This type of object is used for collecting all the information required
// to create a wp_image_description_v1 object from an ICC file. A complete
// set of required parameters consists of these properties:
// - ICC file
//
// Each required property must be set exactly once if the client is to create
// an image description. The set requests verify that a property was not
// already set. The create request verifies that all required properties are
// set. There may be several alternative requests for setting each property,
// and in that case the client must choose one of them.
//
// Once all properties have been set, the create request must be used to
// create the image description object, destroying the creator in the
// process.
//
// The link between a pixel value (a device value in ICC) and its respective
// colorimetry is defined by the details of the particular ICC profile.
// Those details also determine when colorimetry becomes undefined.
type ImageDescriptionCreatorIccV1 wl.Object

// Note: Do not modify this variable.
var ImageDescriptionCreatorIccV1Interface = wl.Interface{
	ErrorStr: errorStrImageDescriptionCreatorIccV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_image_description_creator_icc_v1",
}

// Destroy renders the ImageDescriptionCreatorIccV1 inert and prepares to recycle its ID.
func (o *ImageDescriptionCreatorIccV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

func errorStrImageDescriptionCreatorIccV1(code uint32) string {
	return ImageDescriptionCreatorIccV1Error(code).String()
}

// Protocol errors
type ImageDescriptionCreatorIccV1Error int32

const (
	ImageDescriptionCreatorIccV1ErrorIncompleteSet ImageDescriptionCreatorIccV1Error = 0 // Incomplete parameter set
	ImageDescriptionCreatorIccV1ErrorAlreadySet    ImageDescriptionCreatorIccV1Error = 1 // Property already set
	ImageDescriptionCreatorIccV1ErrorBadFd         ImageDescriptionCreatorIccV1Error = 2 // Fd not seekable and readable
	ImageDescriptionCreatorIccV1ErrorBadSize       ImageDescriptionCreatorIccV1Error = 3 // No or too much data
	ImageDescriptionCreatorIccV1ErrorOutOfFile     ImageDescriptionCreatorIccV1Error = 4 // Offset + length exceeds file size
)

const strImageDescriptionCreatorIccV1Error = "incomplete_setalready_setbad_fdbad_sizeout_of_file"

var idxImageDescriptionCreatorIccV1Error = [...]uint8{0, 14, 25, 31, 39, 50}

func (v ImageDescriptionCreatorIccV1Error) String() string {
	if v < 0 || v >= ImageDescriptionCreatorIccV1Error(len(idxImageDescriptionCreatorIccV1Error)-1) {
		return fmt.Sprintf("ImageDescriptionCreatorIccV1Error(%d)", v)
	}
	return strImageDescriptionCreatorIccV1Error[idxImageDescriptionCreatorIccV1Error[v]:idxImageDescriptionCreatorIccV1Error[v+1]]
}

// # Create the image description object from ICC data
//
// Create an image description object based on the ICC information
// previously set on this object. A compositor must parse the ICC data in
// some undefined but finite amount of time.
//
// The completeness of the parameter set is verified. If the set is not
// complete, the protocol error incomplete_set is raised. For the
// definition of a complete set, see the description of this interface.
//
// If the particular combination of the information is not supported
// by the compositor, the resulting image description object shall
// immediately deliver the wp_image_description_v1.failed event with the
// 'unsupported' cause. If a valid image description was created from the
// information, the wp_image_description_v1.ready event will eventually
// be sent instead.
//
// This request destroys the wp_image_description_creator_icc_v1 object.
//
// The resulting image description object does not allow get_information
// request.
func (S *ImageDescriptionCreatorIccV1) Create() ImageDescriptionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageDescriptionV1Interface)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create", wl.NewId(R))
	}
	O.Destroy()
	return ImageDescriptionV1(R)
}

// # Set the ICC profile file
//
// Sets the ICC profile file to be used as the basis of the image
// description.
//
// The data shall be found through the given fd at the given offset, having
// the given length. The fd must be seekable and readable. Violating these
// requirements raises the bad_fd protocol error.
//
// If reading the data fails due to an error independent of the client, the
// compositor shall send the wp_image_description_v1.failed event on the
// created wp_image_description_v1 with the 'operating_system' cause.
//
// The maximum size of the ICC profile is 32 MB. If length is greater than
// that or zero, the protocol error bad_size is raised. If offset + length
// exceeds the file size, the protocol error out_of_file is raised.
//
// A compositor may read the file at any time starting from this request
// and only until whichever happens first:
//   - If create request was issued, the wp_image_description_v1 object
//     delivers either failed or ready event; or
//   - if create request was not issued, this
//     wp_image_description_creator_icc_v1 object is destroyed.
//
// A compositor shall not modify the contents of the file, and the fd may
// be sealed for writes and size changes. The client must ensure to its
// best ability that the data does not change while the compositor is
// reading it.
//
// The data must represent a valid ICC profile. The ICC profile version
// must be 2 or 4, it must be a 3 channel profile and the class must be
// Display or ColorSpace. Violating these requirements will not result in a
// protocol error, but will eventually send the
// wp_image_description_v1.failed event on the created
// wp_image_description_v1 with the 'unsupported' cause.
//
// See the International Color Consortium specification ICC.1:2022 for more
// details about ICC profiles.
//
// If ICC file has already been set on this object, the protocol error
// already_set is raised.
func (S *ImageDescriptionCreatorIccV1) SetIccFile(iccProfile int, offset uint32, length uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(1)
	M.WriteFd(iccProfile)
	M.WriteUint(offset)
	M.WriteUint(length)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_icc_file", iccProfile, offset, length)
	}
}

// # Holder of image description parameters
//
// This type of object is used for collecting all the parameters required
// to create a wp_image_description_v1 object. A complete set of required
// parameters consists of these properties:
// - transfer characteristic function (tf)
// - chromaticities of primaries and white point (primary color volume)
//
// The following properties are optional and have a well-defined default
// if not explicitly set:
// - primary color volume luminance range
// - reference white luminance level
// - mastering display primaries and white point (target color volume)
// - mastering luminance range
//
// The following properties are optional and will be ignored
// if not explicitly set:
// - maximum content light level
// - maximum frame-average light level
//
// Each required property must be set exactly once if the client is to create
// an image description. The set requests verify that a property was not
// already set. The create request verifies that all required properties are
// set. There may be several alternative requests for setting each property,
// and in that case the client must choose one of them.
//
// Once all properties have been set, the create request must be used to
// create the image description object, destroying the creator in the
// process.
//
// A viewer, who is viewing the display defined by the resulting image
// description (the viewing environment included), is assumed to be fully
// adapted to the primary color volume's white point.
//
// Any of the following conditions will cause the colorimetry of a pixel
// to become undefined:
// - Values outside of the defined range of the transfer characteristic.
// - Tristimulus that exceeds the target color volume.
// - If extended_target_volume is not supported: tristimulus that exceeds
// the primary color volume.
//
// The closest correspondence to an image description created through this
// interface is the Display class of profiles in ICC.
type ImageDescriptionCreatorParamsV1 wl.Object

// Note: Do not modify this variable.
var ImageDescriptionCreatorParamsV1Interface = wl.Interface{
	ErrorStr: errorStrImageDescriptionCreatorParamsV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_image_description_creator_params_v1",
}

// Destroy renders the ImageDescriptionCreatorParamsV1 inert and prepares to recycle its ID.
func (o *ImageDescriptionCreatorParamsV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

func errorStrImageDescriptionCreatorParamsV1(code uint32) string {
	return ImageDescriptionCreatorParamsV1Error(code).String()
}

// Protocol errors
type ImageDescriptionCreatorParamsV1Error int32

const (
	ImageDescriptionCreatorParamsV1ErrorIncompleteSet         ImageDescriptionCreatorParamsV1Error = 0 // Incomplete parameter set
	ImageDescriptionCreatorParamsV1ErrorAlreadySet            ImageDescriptionCreatorParamsV1Error = 1 // Property already set
	ImageDescriptionCreatorParamsV1ErrorUnsupportedFeature    ImageDescriptionCreatorParamsV1Error = 2 // Request not supported
	ImageDescriptionCreatorParamsV1ErrorInvalidTf             ImageDescriptionCreatorParamsV1Error = 3 // Invalid transfer characteristic
	ImageDescriptionCreatorParamsV1ErrorInvalidPrimariesNamed ImageDescriptionCreatorParamsV1Error = 4 // Invalid primaries named
	ImageDescriptionCreatorParamsV1ErrorInvalidLuminance      ImageDescriptionCreatorParamsV1Error = 5 // Invalid luminance value or range
)

const strImageDescriptionCreatorParamsV1Error = "incomplete_setalready_setunsupported_featureinvalid_tfinvalid_primaries_namedinvalid_luminance"

var idxImageDescriptionCreatorParamsV1Error = [...]uint8{0, 14, 25, 44, 54, 77, 94}

func (v ImageDescriptionCreatorParamsV1Error) String() string {
	if v < 0 || v >= ImageDescriptionCreatorParamsV1Error(len(idxImageDescriptionCreatorParamsV1Error)-1) {
		return fmt.Sprintf("ImageDescriptionCreatorParamsV1Error(%d)", v)
	}
	return strImageDescriptionCreatorParamsV1Error[idxImageDescriptionCreatorParamsV1Error[v]:idxImageDescriptionCreatorParamsV1Error[v+1]]
}

// # Create the image description object using params
//
// Create an image description object based on the parameters previously
// set on this object.
//
// The completeness of the parameter set is verified. If the set is not
// complete, the protocol error incomplete_set is raised. For the
// definition of a complete set, see the description of this interface.
//
// When both max_cll and max_fall are set, max_fall must be less or equal
// to max_cll otherwise the invalid_luminance protocol error is raised.
//
// In version 1, these following conditions also result in the
// invalid_luminance protocol error. Version 2 and later do not have this
// requirement.
// - When max_cll is set, it must be greater than min L and less or equal
//   to max L of the mastering luminance range.
// - When max_fall is set, it must be greater than min L and less or equal
//   to max L of the mastering luminance range.
//
// If the particular combination of the parameter set is not supported
// by the compositor, the resulting image description object shall
// immediately deliver the wp_image_description_v1.failed event with the
// 'unsupported' cause. If a valid image description was created from the
// parameter set, the wp_image_description_v1.ready event will eventually
// be sent instead.
//
// This request destroys the wp_image_description_creator_params_v1
// object.
//
// The resulting image description object does not allow get_information
// request.
func (S *ImageDescriptionCreatorParamsV1) Create() ImageDescriptionV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageDescriptionV1Interface)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create", wl.NewId(R))
	}
	O.Destroy()
	return ImageDescriptionV1(R)
}

// # Named transfer characteristic
//
// Sets the transfer characteristic using explicitly enumerated named
// functions.
//
// When the resulting image description is attached to an image, the
// content should be decoded according to the industry standard
// practices for the transfer characteristic.
//
// Only names advertised with wp_color_manager_v1 event supported_tf_named
// are allowed. Other values shall raise the protocol error invalid_tf.
//
// If transfer characteristic has already been set on this object, the
// protocol error already_set is raised.
func (S *ImageDescriptionCreatorParamsV1) SetTfNamed(tf ColorManagerV1TransferFunction) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(uint32(tf))
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_tf_named", uint32(tf))
	}
}

// # Transfer characteristic as a power curve
//
// Sets the color component transfer characteristic to a power curve with
// the given exponent. Negative values are handled by mirroring the
// positive half of the curve through the origin. The valid domain and
// range of the curve are all finite real numbers. This curve represents
// the conversion from electrical to optical color channel values.
//
// The curve exponent shall be multiplied by 10000 to get the argument eexp
// value to carry the precision of 4 decimals.
//
// The curve exponent must be at least 1.0 and at most 10.0. Otherwise the
// protocol error invalid_tf is raised.
//
// If transfer characteristic has already been set on this object, the
// protocol error already_set is raised.
//
// This request can be used when the compositor advertises
// wp_color_manager_v1.feature.set_tf_power. Otherwise this request raises
// the protocol error unsupported_feature.
func (S *ImageDescriptionCreatorParamsV1) SetTfPower(eexp uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(eexp)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_tf_power", eexp)
	}
}

// # Named primaries
//
// Sets the color primaries and white point using explicitly named sets.
// This describes the primary color volume which is the basis for color
// value encoding.
//
// Only names advertised with wp_color_manager_v1 event
// supported_primaries_named are allowed. Other values shall raise the
// protocol error invalid_primaries_named.
//
// If primaries have already been set on this object, the protocol error
// already_set is raised.
func (S *ImageDescriptionCreatorParamsV1) SetPrimariesNamed(primaries ColorManagerV1Primaries) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(uint32(primaries))
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_primaries_named", uint32(primaries))
	}
}

// # Primaries as chromaticity coordinates
//
// Sets the color primaries and white point using CIE 1931 xy chromaticity
// coordinates. This describes the primary color volume which is the basis
// for color value encoding.
//
// Each coordinate value is multiplied by 1 million to get the argument
// value to carry precision of 6 decimals.
//
// If primaries have already been set on this object, the protocol error
// already_set is raised.
//
// This request can be used if the compositor advertises
// wp_color_manager_v1.feature.set_primaries. Otherwise this request raises
// the protocol error unsupported_feature.
func (S *ImageDescriptionCreatorParamsV1) SetPrimaries(rX int32, rY int32, gX int32, gY int32, bX int32, bY int32, wX int32, wY int32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteInt(rX)
	M.WriteInt(rY)
	M.WriteInt(gX)
	M.WriteInt(gY)
	M.WriteInt(bX)
	M.WriteInt(bY)
	M.WriteInt(wX)
	M.WriteInt(wY)
	M.WriteHeader(O.GetId(), 4)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_primaries", rX, rY, gX, gY, bX, bY, wX, wY)
	}
}

// # Primary color volume luminance range and reference white
//
// Sets the primary color volume luminance range and the reference white
// luminance level. These values include the minimum display emission, but
// not external flare. The minimum display emission is assumed to have
// the chromaticity of the primary color volume white point.
//
// The default luminances from
// https://www.color.org/chardata/rgb/srgb.xalter are
// - primary color volume minimum: 0.2 cd/m²
// - primary color volume maximum: 80 cd/m²
// - reference white: 80 cd/m²
//
// Setting a named transfer characteristic can imply other default
// luminances.
//
// The default luminances get overwritten when this request is used.
// With transfer_function.st2084_pq the given 'max_lum' value is ignored,
// and 'max_lum' is taken as 'min_lum' + 10000 cd/m².
//
// 'min_lum' and 'max_lum' specify the minimum and maximum luminances of
// the primary color volume as reproduced by the targeted display.
//
// 'reference_lum' specifies the luminance of the reference white as
// reproduced by the targeted display, and reflects the targeted viewing
// environment.
//
// Compositors should make sure that all content is anchored, meaning that
// an input signal level of 'reference_lum' on one image description and
// another input signal level of 'reference_lum' on another image
// description should produce the same output level, even though the
// 'reference_lum' on both image representations can be different.
//
// 'reference_lum' may be higher than 'max_lum'. In that case reaching
// the reference white output level in image content requires the
// 'extended_target_volume' feature support.
//
// If 'max_lum' or 'reference_lum' are less than or equal to 'min_lum',
// the protocol error invalid_luminance is raised.
//
// The minimum luminance is multiplied by 10000 to get the argument
// 'min_lum' value and carries precision of 4 decimals. The maximum
// luminance and reference white luminance values are unscaled.
//
// If the primary color volume luminance range and the reference white
// luminance level have already been set on this object, the protocol error
// already_set is raised.
//
// This request can be used if the compositor advertises
// wp_color_manager_v1.feature.set_luminances. Otherwise this request
// raises the protocol error unsupported_feature.
func (S *ImageDescriptionCreatorParamsV1) SetLuminances(minLum uint32, maxLum uint32, referenceLum uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(minLum)
	M.WriteUint(maxLum)
	M.WriteUint(referenceLum)
	M.WriteHeader(O.GetId(), 5)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_luminances", minLum, maxLum, referenceLum)
	}
}

// # Mastering display primaries as chromaticity coordinates
//
// Provides the color primaries and white point of the mastering display
// using CIE 1931 xy chromaticity coordinates. This is compatible with the
// SMPTE ST 2086 definition of HDR static metadata.
//
// The mastering display primaries and mastering display luminances define
// the target color volume.
//
// If mastering display primaries are not explicitly set, the target color
// volume is assumed to have the same primaries as the primary color volume.
//
// The target color volume is defined by all tristimulus values between 0.0
// and 1.0 (inclusive) of the color space defined by the given mastering
// display primaries and white point. The colorimetry is identical between
// the container color space and the mastering display color space,
// including that no chromatic adaptation is applied even if the white
// points differ.
//
// The target color volume can exceed the primary color volume to allow for
// a greater color volume with an existing color space definition (for
// example scRGB). It can be smaller than the primary color volume to
// minimize gamut and tone mapping distances for big color spaces (HDR
// metadata).
//
// To make use of the entire target color volume a suitable pixel format
// has to be chosen (e.g. floating point to exceed the primary color
// volume, or abusing limited quantization range as with xvYCC).
//
// Each coordinate value is multiplied by 1 million to get the argument
// value to carry precision of 6 decimals.
//
// If mastering display primaries have already been set on this object, the
// protocol error already_set is raised.
//
// This request can be used if the compositor advertises
// wp_color_manager_v1.feature.set_mastering_display_primaries. Otherwise
// this request raises the protocol error unsupported_feature. The
// advertisement implies support only for target color volumes fully
// contained within the primary color volume.
//
// If a compositor additionally supports target color volume exceeding the
// primary color volume, it must advertise
// wp_color_manager_v1.feature.extended_target_volume. If a client uses
// target color volume exceeding the primary color volume and the
// compositor does not support it, the result is implementation defined.
// Compositors are recommended to detect this case and fail the image
// description gracefully, but it may as well result in color artifacts.
func (S *ImageDescriptionCreatorParamsV1) SetMasteringDisplayPrimaries(rX int32, rY int32, gX int32, gY int32, bX int32, bY int32, wX int32, wY int32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteInt(rX)
	M.WriteInt(rY)
	M.WriteInt(gX)
	M.WriteInt(gY)
	M.WriteInt(bX)
	M.WriteInt(bY)
	M.WriteInt(wX)
	M.WriteInt(wY)
	M.WriteHeader(O.GetId(), 6)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_mastering_display_primaries", rX, rY, gX, gY, bX, bY, wX, wY)
	}
}

// # Display mastering luminance range
//
// Sets the luminance range that was used during the content mastering
// process as the minimum and maximum absolute luminance L. These values
// include the minimum display emission and ambient flare luminances,
// assumed to be optically additive and have the chromaticity of the
// primary color volume white point. This should be
// compatible with the SMPTE ST 2086 definition of HDR static metadata.
//
// The mastering display primaries and mastering display luminances define
// the target color volume.
//
// If mastering luminances are not explicitly set, the target color volume
// is assumed to have the same min and max luminances as the primary color
// volume.
//
// If max L is less than or equal to min L, the protocol error
// invalid_luminance is raised.
//
// Min L value is multiplied by 10000 to get the argument min_lum value
// and carry precision of 4 decimals. Max L value is unscaled for max_lum.
//
// This request can be used if the compositor advertises
// wp_color_manager_v1.feature.set_mastering_display_primaries. Otherwise
// this request raises the protocol error unsupported_feature. The
// advertisement implies support only for target color volumes fully
// contained within the primary color volume.
//
// If a compositor additionally supports target color volume exceeding the
// primary color volume, it must advertise
// wp_color_manager_v1.feature.extended_target_volume. If a client uses
// target color volume exceeding the primary color volume and the
// compositor does not support it, the result is implementation defined.
// Compositors are recommended to detect this case and fail the image
// description gracefully, but it may as well result in color artifacts.
func (S *ImageDescriptionCreatorParamsV1) SetMasteringLuminance(minLum uint32, maxLum uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(minLum)
	M.WriteUint(maxLum)
	M.WriteHeader(O.GetId(), 7)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_mastering_luminance", minLum, maxLum)
	}
}

// # Maximum content light level
//
// Sets the maximum content light level (max_cll) as defined by CTA-861-H.
//
// max_cll is undefined by default.
func (S *ImageDescriptionCreatorParamsV1) SetMaxCll(maxCll uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(maxCll)
	M.WriteHeader(O.GetId(), 8)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_max_cll", maxCll)
	}
}

// # Maximum frame-average light level
//
// Sets the maximum frame-average light level (max_fall) as defined by
// CTA-861-H.
//
// max_fall is undefined by default.
func (S *ImageDescriptionCreatorParamsV1) SetMaxFall(maxFall uint32) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteUint(maxFall)
	M.WriteHeader(O.GetId(), 9)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_max_fall", maxFall)
	}
}

// # Colorimetric image description
//
// An image description carries information about the pixel color encoding
// and its intended display and viewing environment. The image description is
// attached to a wl_surface via
// wp_color_management_surface_v1.set_image_description. A compositor can use
// this information to decode pixel values into colorimetrically meaningful
// quantities, which allows the compositor to transform the surface contents
// to become suitable for various displays and viewing environments.
//
// Note, that the wp_image_description_v1 object is not ready to be used
// immediately after creation. The object eventually delivers either the
// 'ready' or the 'failed' event, specified in all requests creating it. The
// object is deemed "ready" after receiving the 'ready' event.
//
// An object which is not ready is illegal to use, it can only be destroyed.
// Any other request in this interface shall result in the 'not_ready'
// protocol error. Attempts to use an object which is not ready through other
// interfaces shall raise protocol errors defined there.
//
// Once created and regardless of how it was created, a
// wp_image_description_v1 object always refers to one fixed image
// description. It cannot change after creation.
type ImageDescriptionV1 wl.Object

type ImageDescriptionV1Listener struct {
	// # Graceful error on creating the image description
	//
	// If creating a wp_image_description_v1 object fails for a reason that is
	// not defined as a protocol error, this event is sent.
	//
	// The requests that create image description objects define whether and
	// when this can occur. Only such creation requests can trigger this event.
	// This event cannot be triggered after the image description was
	// successfully formed.
	//
	// Once this event has been sent, the wp_image_description_v1 object will
	// never become ready and it can only be destroyed.
	Failed func(data any, self ImageDescriptionV1, cause ImageDescriptionV1Cause, msg string) error

	// # The object is ready to be used (32-bit)
	//
	// Starting from interface version 2, the 'ready2' event is sent instead
	// of this event.
	//
	// For the definition of this event, see the 'ready2' event. The
	// difference to this event is as follows.
	//
	// The id number is valid only as long as the protocol object is alive. If
	// all protocol objects referring to the same image description record are
	// destroyed, the id number may be recycled for a different image
	// description record.
	//
	// Deprecated: This item was deprecated in version 2.
	Ready func(data any, self ImageDescriptionV1, identity uint32) error

	// # The object is ready to be used
	//
	// Once this event has been sent, the wp_image_description_v1 object is
	// deemed "ready". Ready objects can be used to send requests and can be
	// used through other interfaces.
	//
	// Every ready wp_image_description_v1 protocol object refers to an
	// underlying image description record in the compositor. Multiple protocol
	// objects may end up referring to the same record. Clients may identify
	// these "copies" by comparing their id numbers: if the numbers from two
	// protocol objects are identical, the protocol objects refer to the same
	// image description record. Two different image description records
	// cannot have the same id number simultaneously. The id number does not
	// change during the lifetime of the image description record.
	//
	// Image description id number is not a protocol object id. Zero is
	// reserved as an invalid id number. It shall not be possible for a client
	// to refer to an image description by its id number in protocol. The id
	// numbers might not be portable between Wayland connections. A compositor
	// shall not send an invalid id number.
	//
	// Compositors must not recycle image description id numbers.
	//
	// This identity allows clients to de-duplicate image description records
	// and avoid get_information request if they already have the image
	// description information.
	Ready2 func(data any, self ImageDescriptionV1, identityHi uint32, identityLo uint32) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ImageDescriptionV1Interface = wl.Interface{
	ErrorStr: errorStrImageDescriptionV1,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchImageDescriptionV1Failed, dispatchImageDescriptionV1Ready, dispatchImageDescriptionV1Ready2},
	NumFd:    []int{0, 0, 0},
	Name:     "wp_image_description_v1",
}

func errorStrImageDescriptionV1(code uint32) string {
	return ImageDescriptionV1Error(code).String()
}

// SetListener sets the event listener for the ImageDescriptionV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ImageDescriptionV1) SetListener(listener ImageDescriptionV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

// Protocol errors
type ImageDescriptionV1Error int32

const (
	ImageDescriptionV1ErrorNotReady      ImageDescriptionV1Error = 0 // Attempted to use an object which is not ready
	ImageDescriptionV1ErrorNoInformation ImageDescriptionV1Error = 1 // get_information not allowed
)

const strImageDescriptionV1Error = "not_readyno_information"

var idxImageDescriptionV1Error = [...]uint8{0, 9, 23}

func (v ImageDescriptionV1Error) String() string {
	if v < 0 || v >= ImageDescriptionV1Error(len(idxImageDescriptionV1Error)-1) {
		return fmt.Sprintf("ImageDescriptionV1Error(%d)", v)
	}
	return strImageDescriptionV1Error[idxImageDescriptionV1Error[v]:idxImageDescriptionV1Error[v+1]]
}

// Generic reason for failure
type ImageDescriptionV1Cause int32

const (
	ImageDescriptionV1CauseLowVersion      ImageDescriptionV1Cause = 0 // Interface version too low
	ImageDescriptionV1CauseUnsupported     ImageDescriptionV1Cause = 1 // Unsupported image description data
	ImageDescriptionV1CauseOperatingSystem ImageDescriptionV1Cause = 2 // Error independent of the client
	ImageDescriptionV1CauseNoOutput        ImageDescriptionV1Cause = 3 // The relevant output no longer exists
)

const strImageDescriptionV1Cause = "low_versionunsupportedoperating_systemno_output"

var idxImageDescriptionV1Cause = [...]uint8{0, 11, 22, 38, 47}

func (v ImageDescriptionV1Cause) String() string {
	if v < 0 || v >= ImageDescriptionV1Cause(len(idxImageDescriptionV1Cause)-1) {
		return fmt.Sprintf("ImageDescriptionV1Cause(%d)", v)
	}
	return strImageDescriptionV1Cause[idxImageDescriptionV1Cause[v]:idxImageDescriptionV1Cause[v+1]]
}

func dispatchImageDescriptionV1Failed(O wl.Object, M wl.Message) error {
	cause, err := M.ReadUint()
	if err != nil {
		return err
	}
	msg, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "failed", uint32(cause), msg)
		return nil
	}

	F := L.Failed
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "failed", uint32(cause), msg)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionV1(O), ImageDescriptionV1Cause(cause), msg)
	}
	return R
}

func dispatchImageDescriptionV1Ready(O wl.Object, M wl.Message) error {
	identity, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "ready", identity)
		return nil
	}

	F := L.Ready
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "ready", identity)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionV1(O), identity)
	}
	return R
}

func dispatchImageDescriptionV1Ready2(O wl.Object, M wl.Message) error {
	identityHi, err := M.ReadUint()
	if err != nil {
		return err
	}
	identityLo, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "ready2", identityHi, identityLo)
		return nil
	}

	F := L.Ready2
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "ready2", identityHi, identityLo)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionV1(O), identityHi, identityLo)
	}
	return R
}

// # Destroy the image description
//
// Destroy this object. It is safe to destroy an object which is not ready.
//
// Destroying a wp_image_description_v1 object has no side-effects, not
// even if a wp_color_management_surface_v1.set_image_description has not
// yet been followed by a wl_surface.commit.
func (S *ImageDescriptionV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Get information about the image description
//
// Creates a wp_image_description_info_v1 object which delivers the
// information that makes up the image description.
//
// Not all image description protocol objects allow get_information
// request. Whether it is allowed or not is defined by the request that
// created the object. If get_information is not allowed, the protocol
// error no_information is raised.
func (S *ImageDescriptionV1) GetInformation() ImageDescriptionInfoV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImageDescriptionInfoV1Interface)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "get_information", wl.NewId(R))
	}
	return ImageDescriptionInfoV1(R)
}

// # Colorimetric image description information
//
// Sends all matching events describing an image description object exactly
// once and finally sends the 'done' event.
//
// This means
// - if the image description is parametric, it must send
//   - primaries
//   - named_primaries, if applicable
//   - at least one of tf_power and tf_named, as applicable
//   - luminances
//   - target_primaries
//   - target_luminance
//
// - if the image description is parametric, it may send, if applicable,
//   - target_max_cll
//   - target_max_fall
//   - if the image description contains an ICC profile, it must send the
//     icc_file event
//
// Once a wp_image_description_info_v1 object has delivered a 'done' event it
// is automatically destroyed.
//
// Every wp_image_description_info_v1 created from the same
// wp_image_description_v1 shall always return the exact same data.
type ImageDescriptionInfoV1 wl.Object

type ImageDescriptionInfoV1Listener struct {
	// # End of information
	//
	// Signals the end of information events and destroys the object.
	Done func(data any, self ImageDescriptionInfoV1) error

	// # ICC profile matching the image description
	//
	// The icc argument provides a file descriptor to the client which may be
	// memory-mapped to provide the ICC profile matching the image description.
	// The fd is read-only, and if mapped then it must be mapped with
	// MAP_PRIVATE by the client.
	//
	// The ICC profile version and other details are determined by the
	// compositor. There is no provision for a client to ask for a specific
	// kind of a profile.
	IccFile func(data any, self ImageDescriptionInfoV1, icc int, iccSize uint32) error

	// # Primaries as chromaticity coordinates
	//
	// Delivers the primary color volume primaries and white point using CIE
	// 1931 xy chromaticity coordinates.
	//
	// Each coordinate value is multiplied by 1 million to get the argument
	// value to carry precision of 6 decimals.
	Primaries func(data any, self ImageDescriptionInfoV1, rX int32, rY int32, gX int32, gY int32, bX int32, bY int32, wX int32, wY int32) error

	// # Named primaries
	//
	// Delivers the primary color volume primaries and white point using an
	// explicitly enumerated named set.
	PrimariesNamed func(data any, self ImageDescriptionInfoV1, primaries ColorManagerV1Primaries) error

	// # Transfer characteristic as a power curve
	//
	// The color component transfer characteristic of this image description is
	// a pure power curve. This event provides the exponent of the power
	// function. This curve represents the conversion from electrical to
	// optical pixel or color values.
	//
	// The curve exponent has been multiplied by 10000 to get the argument eexp
	// value to carry the precision of 4 decimals.
	TfPower func(data any, self ImageDescriptionInfoV1, eexp uint32) error

	// # Named transfer characteristic
	//
	// Delivers the transfer characteristic using an explicitly enumerated
	// named function.
	TfNamed func(data any, self ImageDescriptionInfoV1, tf ColorManagerV1TransferFunction) error

	// # Primary color volume luminance range and reference white
	//
	// Delivers the primary color volume luminance range and the reference
	// white luminance level. These values include the minimum display emission
	// and ambient flare luminances, assumed to be optically additive and have
	// the chromaticity of the primary color volume white point.
	//
	// The minimum luminance is multiplied by 10000 to get the argument
	// 'min_lum' value and carries precision of 4 decimals. The maximum
	// luminance and reference white luminance values are unscaled.
	Luminances func(data any, self ImageDescriptionInfoV1, minLum uint32, maxLum uint32, referenceLum uint32) error

	// # Target primaries as chromaticity coordinates
	//
	// Provides the color primaries and white point of the target color volume
	// using CIE 1931 xy chromaticity coordinates. This is compatible with the
	// SMPTE ST 2086 definition of HDR static metadata for mastering displays.
	//
	// While primary color volume is about how color is encoded, the target
	// color volume is the actually displayable color volume.
	//
	// Each coordinate value is multiplied by 1 million to get the argument
	// value to carry precision of 6 decimals.
	TargetPrimaries func(data any, self ImageDescriptionInfoV1, rX int32, rY int32, gX int32, gY int32, bX int32, bY int32, wX int32, wY int32) error

	// # Target luminance range
	//
	// Provides the luminance range that the image description is targeting as
	// the minimum and maximum absolute luminance L. These values include the
	// minimum display emission and ambient flare luminances, assumed to be
	// optically additive and have the chromaticity of the primary color
	// volume white point. This should be compatible with the SMPTE ST 2086
	// definition of HDR static metadata.
	//
	// This luminance range is only theoretical and may not correspond to the
	// luminance of light emitted on an actual display.
	//
	// Min L value is multiplied by 10000 to get the argument min_lum value and
	// carry precision of 4 decimals. Max L value is unscaled for max_lum.
	TargetLuminance func(data any, self ImageDescriptionInfoV1, minLum uint32, maxLum uint32) error

	// # Target maximum content light level
	//
	// Provides the targeted max_cll of the image description. max_cll is
	// defined by CTA-861-H.
	//
	// This luminance is only theoretical and may not correspond to the
	// luminance of light emitted on an actual display.
	TargetMaxCll func(data any, self ImageDescriptionInfoV1, maxCll uint32) error

	// # Target maximum frame-average light level
	//
	// Provides the targeted max_fall of the image description. max_fall is
	// defined by CTA-861-H.
	//
	// This luminance is only theoretical and may not correspond to the
	// luminance of light emitted on an actual display.
	TargetMaxFall func(data any, self ImageDescriptionInfoV1, maxFall uint32) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ImageDescriptionInfoV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchImageDescriptionInfoV1Done, dispatchImageDescriptionInfoV1IccFile, dispatchImageDescriptionInfoV1Primaries, dispatchImageDescriptionInfoV1PrimariesNamed, dispatchImageDescriptionInfoV1TfPower, dispatchImageDescriptionInfoV1TfNamed, dispatchImageDescriptionInfoV1Luminances, dispatchImageDescriptionInfoV1TargetPrimaries, dispatchImageDescriptionInfoV1TargetLuminance, dispatchImageDescriptionInfoV1TargetMaxCll, dispatchImageDescriptionInfoV1TargetMaxFall},
	NumFd:    []int{0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0},
	Name:     "wp_image_description_info_v1",
}

// Destroy renders the ImageDescriptionInfoV1 inert and prepares to recycle its ID.
func (o *ImageDescriptionInfoV1) Destroy() {
	(*wl.Object)(o).Destroy()
}

// SetListener sets the event listener for the ImageDescriptionInfoV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ImageDescriptionInfoV1) SetListener(listener ImageDescriptionInfoV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchImageDescriptionInfoV1Done(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(ImageDescriptionInfoV1Listener)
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
		R = F(O.GetData(), ImageDescriptionInfoV1(O))
	}
	O.Destroy()

	return R
}

func dispatchImageDescriptionInfoV1IccFile(O wl.Object, M wl.Message) error {
	icc := M.ReadFd()
	iccSize, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionInfoV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "icc_file", icc, iccSize)
		return nil
	}

	F := L.IccFile
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "icc_file", icc, iccSize)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionInfoV1(O), icc, iccSize)
	}
	return R
}

func dispatchImageDescriptionInfoV1Primaries(O wl.Object, M wl.Message) error {
	rX, err := M.ReadInt()
	if err != nil {
		return err
	}
	rY, err := M.ReadInt()
	if err != nil {
		return err
	}
	gX, err := M.ReadInt()
	if err != nil {
		return err
	}
	gY, err := M.ReadInt()
	if err != nil {
		return err
	}
	bX, err := M.ReadInt()
	if err != nil {
		return err
	}
	bY, err := M.ReadInt()
	if err != nil {
		return err
	}
	wX, err := M.ReadInt()
	if err != nil {
		return err
	}
	wY, err := M.ReadInt()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionInfoV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "primaries", rX, rY, gX, gY, bX, bY, wX, wY)
		return nil
	}

	F := L.Primaries
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "primaries", rX, rY, gX, gY, bX, bY, wX, wY)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionInfoV1(O), rX, rY, gX, gY, bX, bY, wX, wY)
	}
	return R
}

func dispatchImageDescriptionInfoV1PrimariesNamed(O wl.Object, M wl.Message) error {
	primaries, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionInfoV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "primaries_named", uint32(primaries))
		return nil
	}

	F := L.PrimariesNamed
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "primaries_named", uint32(primaries))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionInfoV1(O), ColorManagerV1Primaries(primaries))
	}
	return R
}

func dispatchImageDescriptionInfoV1TfPower(O wl.Object, M wl.Message) error {
	eexp, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionInfoV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "tf_power", eexp)
		return nil
	}

	F := L.TfPower
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "tf_power", eexp)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionInfoV1(O), eexp)
	}
	return R
}

func dispatchImageDescriptionInfoV1TfNamed(O wl.Object, M wl.Message) error {
	tf, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionInfoV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "tf_named", uint32(tf))
		return nil
	}

	F := L.TfNamed
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "tf_named", uint32(tf))
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionInfoV1(O), ColorManagerV1TransferFunction(tf))
	}
	return R
}

func dispatchImageDescriptionInfoV1Luminances(O wl.Object, M wl.Message) error {
	minLum, err := M.ReadUint()
	if err != nil {
		return err
	}
	maxLum, err := M.ReadUint()
	if err != nil {
		return err
	}
	referenceLum, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionInfoV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "luminances", minLum, maxLum, referenceLum)
		return nil
	}

	F := L.Luminances
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "luminances", minLum, maxLum, referenceLum)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionInfoV1(O), minLum, maxLum, referenceLum)
	}
	return R
}

func dispatchImageDescriptionInfoV1TargetPrimaries(O wl.Object, M wl.Message) error {
	rX, err := M.ReadInt()
	if err != nil {
		return err
	}
	rY, err := M.ReadInt()
	if err != nil {
		return err
	}
	gX, err := M.ReadInt()
	if err != nil {
		return err
	}
	gY, err := M.ReadInt()
	if err != nil {
		return err
	}
	bX, err := M.ReadInt()
	if err != nil {
		return err
	}
	bY, err := M.ReadInt()
	if err != nil {
		return err
	}
	wX, err := M.ReadInt()
	if err != nil {
		return err
	}
	wY, err := M.ReadInt()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionInfoV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "target_primaries", rX, rY, gX, gY, bX, bY, wX, wY)
		return nil
	}

	F := L.TargetPrimaries
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "target_primaries", rX, rY, gX, gY, bX, bY, wX, wY)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionInfoV1(O), rX, rY, gX, gY, bX, bY, wX, wY)
	}
	return R
}

func dispatchImageDescriptionInfoV1TargetLuminance(O wl.Object, M wl.Message) error {
	minLum, err := M.ReadUint()
	if err != nil {
		return err
	}
	maxLum, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionInfoV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "target_luminance", minLum, maxLum)
		return nil
	}

	F := L.TargetLuminance
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "target_luminance", minLum, maxLum)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionInfoV1(O), minLum, maxLum)
	}
	return R
}

func dispatchImageDescriptionInfoV1TargetMaxCll(O wl.Object, M wl.Message) error {
	maxCll, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionInfoV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "target_max_cll", maxCll)
		return nil
	}

	F := L.TargetMaxCll
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "target_max_cll", maxCll)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionInfoV1(O), maxCll)
	}
	return R
}

func dispatchImageDescriptionInfoV1TargetMaxFall(O wl.Object, M wl.Message) error {
	maxFall, err := M.ReadUint()
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ImageDescriptionInfoV1Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "target_max_fall", maxFall)
		return nil
	}

	F := L.TargetMaxFall
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "target_max_fall", maxFall)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImageDescriptionInfoV1(O), maxFall)
	}
	return R
}

// # Reference to an image description
//
// This object is a reference to an image description. This interface is
// frozen at version 1 to allow other protocols to create
// wp_image_description_v1 objects.
//
// The wp_color_manager_v1.get_image_description request can be used to
// retrieve the underlying image description.
type ImageDescriptionReferenceV1 wl.Object

// Note: Do not modify this variable.
var ImageDescriptionReferenceV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_image_description_reference_v1",
}

// # Destroy the reference
//
// Destroy this object. This has no effect on the referenced image
// description.
func (S *ImageDescriptionReferenceV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}
