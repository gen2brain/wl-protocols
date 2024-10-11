// Copyright © 2015-2016 Red Hat Inc.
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

package zxdg

import (
	"fmt"

	"codeberg.org/tesselslate/wl"
)

// # Interface for exporting surfaces
//
// A global interface used for exporting surfaces that can later be imported
// using xdg_importer.
type ExporterV2 wl.Object

// Note: Do not modify this variable.
var ExporterV2Interface = wl.Interface{
	ErrorStr: errorStrExporterV2,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zxdg_exporter_v2",
}

func errorStrExporterV2(code uint32) string {
	return ExporterV2Error(code).String()
}

// # Error values
//
// These errors can be emitted in response to invalid xdg_exporter
// requests.
type ExporterV2Error int32

const (
	ExporterV2ErrorInvalidSurface ExporterV2Error = 0 // Surface is not an xdg_toplevel
)

const strExporterV2Error = "invalid_surface"

var idxExporterV2Error = [...]uint8{0, 15}

func (v ExporterV2Error) String() string {
	if v < 0 || v >= ExporterV2Error(len(idxExporterV2Error)-1) {
		return fmt.Sprintf("ExporterV2Error(%d)", v)
	}
	return strExporterV2Error[idxExporterV2Error[v]:idxExporterV2Error[v+1]]
}

// # Destroy the xdg_exporter object
//
// Notify the compositor that the xdg_exporter object will no longer be
// used.
func (S *ExporterV2) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Export a toplevel surface
//
// The export_toplevel request exports the passed surface so that it can later be
// imported via xdg_importer. When called, a new xdg_exported object will
// be created and xdg_exported.handle will be sent immediately. See the
// corresponding interface and event for details.
//
// A surface may be exported multiple times, and each exported handle may
// be used to create an xdg_imported multiple times. Only xdg_toplevel
//
//	equivalent surfaces may be exported, otherwise an invalid_surface
//	protocol error is sent.
func (S *ExporterV2) ExportToplevel(surface wl.Surface) ExportedV2 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ExportedV2Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "export_toplevel", wl.NewId(R), wl.Object(surface))
	}
	return ExportedV2(R)
}

// # Interface for importing surfaces
//
// A global interface used for importing surfaces exported by xdg_exporter.
// With this interface, a client can create a reference to a surface of
// another client.
type ImporterV2 wl.Object

// Note: Do not modify this variable.
var ImporterV2Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zxdg_importer_v2",
}

// # Destroy the xdg_importer object
//
// Notify the compositor that the xdg_importer object will no longer be
// used.
func (S *ImporterV2) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Import a toplevel surface
//
// The import_toplevel request imports a surface from any client given a handle
// retrieved by exporting said surface using xdg_exporter.export_toplevel.
// When called, a new xdg_imported object will be created. This new object
// represents the imported surface, and the importing client can
// manipulate its relationship using it. See xdg_imported for details.
func (S *ImporterV2) ImportToplevel(handle string) ImportedV2 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImportedV2Interface)
	M.WriteString(handle, false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "import_toplevel", wl.NewId(R), handle)
	}
	return ImportedV2(R)
}

// # An exported surface handle
//
// An xdg_exported object represents an exported reference to a surface. The
// exported surface may be referenced as long as the xdg_exported object not
// destroyed. Destroying the xdg_exported invalidates any relationship the
// importer may have established using xdg_imported.
type ExportedV2 wl.Object

type ExportedV2Listener struct {
	// # The exported surface handle
	//
	// The handle event contains the unique handle of this exported surface
	// reference. It may be shared with any client, which then can use it to
	// import the surface by calling xdg_importer.import_toplevel. A handle
	// may be used to import the surface multiple times.
	Handle func(data any, self ExportedV2, handle string) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ExportedV2Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchExportedV2Handle},
	NumFd:    []int{0},
	Name:     "zxdg_exported_v2",
}

// SetListener sets the event listener for the ExportedV2. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ExportedV2) SetListener(listener ExportedV2Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchExportedV2Handle(O wl.Object, M wl.Message) error {
	handle, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ExportedV2Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "handle", handle)
		return nil
	}

	F := L.Handle
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "handle", handle)
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ExportedV2(O), handle)
	}
	return R
}

// # Unexport the exported surface
//
// Revoke the previously exported surface. This invalidates any
// relationship the importer may have set up using the xdg_imported created
// given the handle sent via xdg_exported.handle.
func (S *ExportedV2) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # An imported surface handle
//
// An xdg_imported object represents an imported reference to surface exported
// by some client. A client can use this interface to manipulate
// relationships between its own surfaces and the imported surface.
type ImportedV2 wl.Object

type ImportedV2Listener struct {
	// # The imported surface handle has been destroyed
	//
	// The imported surface handle has been destroyed and any relationship set
	// up has been invalidated. This may happen for various reasons, for
	// example if the exported surface or the exported surface handle has been
	// destroyed, if the handle used for importing was invalid.
	Destroyed func(data any, self ImportedV2) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ImportedV2Interface = wl.Interface{
	ErrorStr: errorStrImportedV2,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchImportedV2Destroyed},
	NumFd:    []int{0},
	Name:     "zxdg_imported_v2",
}

func errorStrImportedV2(code uint32) string {
	return ImportedV2Error(code).String()
}

// SetListener sets the event listener for the ImportedV2. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ImportedV2) SetListener(listener ImportedV2Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

// # Error values
//
// These errors can be emitted in response to invalid xdg_imported
// requests.
type ImportedV2Error int32

const (
	ImportedV2ErrorInvalidSurface ImportedV2Error = 0 // Surface is not an xdg_toplevel
)

const strImportedV2Error = "invalid_surface"

var idxImportedV2Error = [...]uint8{0, 15}

func (v ImportedV2Error) String() string {
	if v < 0 || v >= ImportedV2Error(len(idxImportedV2Error)-1) {
		return fmt.Sprintf("ImportedV2Error(%d)", v)
	}
	return strImportedV2Error[idxImportedV2Error[v]:idxImportedV2Error[v+1]]
}

func dispatchImportedV2Destroyed(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(ImportedV2Listener)
	if !K && O.Debug() {
		M.DebugEvent(O.GetDisplay(), true, "destroyed")
		return nil
	}

	F := L.Destroyed
	if O.Debug() {
		M.DebugEvent(O.GetDisplay(), F == nil, "destroyed")
	}

	var R error
	if F != nil {
		R = F(O.GetData(), ImportedV2(O))
	}
	return R
}

// # Destroy the xdg_imported object
//
// Notify the compositor that it will no longer use the xdg_imported
// object. Any relationship that may have been set up will at this point
// be invalidated.
func (S *ImportedV2) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set as the parent of some surface
//
// Set the imported surface as the parent of some surface of the client.
// The passed surface must be an xdg_toplevel equivalent, otherwise an
// invalid_surface protocol error is sent. Calling this function sets up
// a surface to surface relation with the same stacking and positioning
// semantics as xdg_toplevel.set_parent.
func (S *ImportedV2) SetParentOf(surface wl.Surface) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_parent_of", wl.Object(surface))
	}
}
