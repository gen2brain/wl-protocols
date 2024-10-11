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

import "codeberg.org/tesselslate/wl"

// # Interface for exporting surfaces
//
// A global interface used for exporting surfaces that can later be imported
// using xdg_importer.
type ExporterV1 wl.Object

// Note: Do not modify this variable.
var ExporterV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zxdg_exporter_v1",
}

// # Destroy the xdg_exporter object
//
// Notify the compositor that the xdg_exporter object will no longer be
// used.
func (S *ExporterV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Export a surface
//
// The export request exports the passed surface so that it can later be
// imported via xdg_importer. When called, a new xdg_exported object will
// be created and xdg_exported.handle will be sent immediately. See the
// corresponding interface and event for details.
//
// A surface may be exported multiple times, and each exported handle may
// be used to create an xdg_imported multiple times. Only xdg_surface
// surfaces may be exported.
func (S *ExporterV1) Export(surface wl.Surface) ExportedV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ExportedV1Interface)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "export", wl.NewId(R), wl.Object(surface))
	}
	return ExportedV1(R)
}

// # Interface for importing surfaces
//
// A global interface used for importing surfaces exported by xdg_exporter.
// With this interface, a client can create a reference to a surface of
// another client.
type ImporterV1 wl.Object

// Note: Do not modify this variable.
var ImporterV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "zxdg_importer_v1",
}

// # Destroy the xdg_importer object
//
// Notify the compositor that the xdg_importer object will no longer be
// used.
func (S *ImporterV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Import a surface
//
// The import request imports a surface from any client given a handle
// retrieved by exporting said surface using xdg_exporter.export. When
// called, a new xdg_imported object will be created. This new object
// represents the imported surface, and the importing client can
// manipulate its relationship using it. See xdg_imported for details.
func (S *ImporterV1) Import(handle string) ImportedV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	R := M.WriteNewIdStatic(*O, &ImportedV1Interface)
	M.WriteString(handle, false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "import", wl.NewId(R), handle)
	}
	return ImportedV1(R)
}

// # An exported surface handle
//
// An xdg_exported object represents an exported reference to a surface. The
// exported surface may be referenced as long as the xdg_exported object not
// destroyed. Destroying the xdg_exported invalidates any relationship the
// importer may have established using xdg_imported.
type ExportedV1 wl.Object

type ExportedV1Listener struct {
	// # The exported surface handle
	//
	// The handle event contains the unique handle of this exported surface
	// reference. It may be shared with any client, which then can use it to
	// import the surface by calling xdg_importer.import. A handle may be
	// used to import the surface multiple times.
	Handle func(data any, self ExportedV1, handle string) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ExportedV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchExportedV1Handle},
	NumFd:    []int{0},
	Name:     "zxdg_exported_v1",
}

// SetListener sets the event listener for the ExportedV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ExportedV1) SetListener(listener ExportedV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchExportedV1Handle(O wl.Object, M wl.Message) error {
	handle, err := M.ReadString(false)
	if err != nil {
		return err
	}

	L, K := O.GetListener().(ExportedV1Listener)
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
		R = F(O.GetData(), ExportedV1(O), handle)
	}
	return R
}

// # Unexport the exported surface
//
// Revoke the previously exported surface. This invalidates any
// relationship the importer may have set up using the xdg_imported created
// given the handle sent via xdg_exported.handle.
func (S *ExportedV1) Destroy() {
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
type ImportedV1 wl.Object

type ImportedV1Listener struct {
	// # The imported surface handle has been destroyed
	//
	// The imported surface handle has been destroyed and any relationship set
	// up has been invalidated. This may happen for various reasons, for
	// example if the exported surface or the exported surface handle has been
	// destroyed, if the handle used for importing was invalid.
	Destroyed func(data any, self ImportedV1) error

	// Unexported. Forbids unkeyed struct initialization.
	_ struct{}
}

// Note: Do not modify this variable.
var ImportedV1Interface = wl.Interface{
	ErrorStr: nil,
	Dispatch: []func(wl.Object, wl.Message) error{dispatchImportedV1Destroyed},
	NumFd:    []int{0},
	Name:     "zxdg_imported_v1",
}

// SetListener sets the event listener for the ImportedV1. Overwriting an existing
// listener is illegal and will result in a panic.
func (o *ImportedV1) SetListener(listener ImportedV1Listener, data any) {
	(*wl.Object)(o).SetListener(listener, data)
}

func dispatchImportedV1Destroyed(O wl.Object, M wl.Message) error {

	L, K := O.GetListener().(ImportedV1Listener)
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
		R = F(O.GetData(), ImportedV1(O))
	}
	return R
}

// # Destroy the xdg_imported object
//
// Notify the compositor that it will no longer use the xdg_imported
// object. Any relationship that may have been set up will at this point
// be invalidated.
func (S *ImportedV1) Destroy() {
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
// The passed surface must be a toplevel xdg_surface. Calling this function
// sets up a surface to surface relation with the same stacking and positioning
// semantics as xdg_surface.set_parent.
func (S *ImportedV1) SetParentOf(surface wl.Surface) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteObject(wl.Object(surface), false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_parent_of", wl.Object(surface))
	}
}
