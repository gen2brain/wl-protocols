// Copyright © 2021 Simon Ser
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

// # Client security context manager
//
// This interface allows a client to register a new Wayland connection to
// the compositor and attach a security context to it.
//
// This is intended to be used by sandboxes. Sandbox engines attach a
// security context to all connections coming from inside the sandbox. The
// compositor can then restrict the features that the sandboxed connections
// can use.
//
// Compositors should forbid nesting multiple security contexts by not
// exposing wp_security_context_manager_v1 global to clients with a security
// context attached, or by sending the nested protocol error. Nested
// security contexts are dangerous because they can potentially allow
// privilege escalation of a sandboxed client.
//
// Warning! The protocol described in this file is currently in the testing
// phase. Backward compatible changes may be added together with the
// corresponding interface version bump. Backward incompatible changes can
// only be done by creating a new major version of the extension.
type SecurityContextManagerV1 wl.Object

// Note: Do not modify this variable.
var SecurityContextManagerV1Interface = wl.Interface{
	ErrorStr: errorStrSecurityContextManagerV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_security_context_manager_v1",
}

func errorStrSecurityContextManagerV1(code uint32) string {
	return SecurityContextManagerV1Error(code).String()
}

type SecurityContextManagerV1Error int32

const (
	SecurityContextManagerV1ErrorInvalidListenFd SecurityContextManagerV1Error = 1 // Listening socket FD is invalid
	SecurityContextManagerV1ErrorNested          SecurityContextManagerV1Error = 2 // Nested security contexts are forbidden
)

const strSecurityContextManagerV1Error = "invalid_listen_fdnested"

var mapSecurityContextManagerV1Error = map[SecurityContextManagerV1Error]string{1: strSecurityContextManagerV1Error[0:17], 2: strSecurityContextManagerV1Error[17:23]}

func (v SecurityContextManagerV1Error) String() string {
	if str, ok := mapSecurityContextManagerV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("SecurityContextManagerV1Error(%d)", v)
}

// # Destroy the manager object
//
// Destroy the manager. This doesn't destroy objects created with the
// manager.
func (S *SecurityContextManagerV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Create a new security context
//
// Creates a new security context with a socket listening FD.
//
// The compositor will accept new client connections on listen_fd.
// listen_fd must be ready to accept new connections when this request is
// sent by the client. In other words, the client must call bind(2) and
// listen(2) before sending the FD.
//
// close_fd is a FD that will signal hangup when the compositor should stop
// accepting new connections on listen_fd.
//
// The compositor must continue to accept connections on listen_fd when
// the Wayland client which created the security context disconnects.
//
// After sending this request, closing listen_fd and close_fd remains the
// only valid operation on them.
func (S *SecurityContextManagerV1) CreateListener(listenFd int, closeFd int) SecurityContextV1 {
	O := (*wl.Object)(S)
	M := wl.NewMessage(2)
	R := M.WriteNewIdStatic(*O, &SecurityContextV1Interface)
	M.WriteFd(listenFd)
	M.WriteFd(closeFd)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "create_listener", wl.NewId(R), listenFd, closeFd)
	}
	return SecurityContextV1(R)
}

// # Client security context
//
// The security context allows a client to register a new client and attach
// security context metadata to the connections.
//
// When both are set, the combination of the application ID and the sandbox
// engine must uniquely identify an application. The same application ID
// will be used across instances (e.g. if the application is restarted, or
// if the application is started multiple times).
//
// When both are set, the combination of the instance ID and the sandbox
// engine must uniquely identify a running instance of an application.
type SecurityContextV1 wl.Object

// Note: Do not modify this variable.
var SecurityContextV1Interface = wl.Interface{
	ErrorStr: errorStrSecurityContextV1,
	Dispatch: nil,
	NumFd:    nil,
	Name:     "wp_security_context_v1",
}

func errorStrSecurityContextV1(code uint32) string {
	return SecurityContextV1Error(code).String()
}

type SecurityContextV1Error int32

const (
	SecurityContextV1ErrorAlreadyUsed     SecurityContextV1Error = 1 // Security context has already been committed
	SecurityContextV1ErrorAlreadySet      SecurityContextV1Error = 2 // Metadata has already been set
	SecurityContextV1ErrorInvalidMetadata SecurityContextV1Error = 3 // Metadata is invalid
)

const strSecurityContextV1Error = "already_usedalready_setinvalid_metadata"

var mapSecurityContextV1Error = map[SecurityContextV1Error]string{1: strSecurityContextV1Error[0:12], 2: strSecurityContextV1Error[12:23], 3: strSecurityContextV1Error[23:39]}

func (v SecurityContextV1Error) String() string {
	if str, ok := mapSecurityContextV1Error[v]; ok {
		return str
	}
	return fmt.Sprintf("SecurityContextV1Error(%d)", v)
}

// # Destroy the security context object
//
// Destroy the security context object.
func (S *SecurityContextV1) Destroy() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 0)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "destroy")
	}
	O.Destroy()
}

// # Set the sandbox engine
//
// Attach a unique sandbox engine name to the security context. The name
// should follow the reverse-DNS style (e.g. "org.flatpak").
//
// A list of well-known engines is maintained at:
// https://gitlab.freedesktop.org/wayland/wayland-protocols/-/blob/main/staging/security-context/engines.md
//
// It is a protocol error to call this request twice. The already_set
// error is sent in this case.
func (S *SecurityContextV1) SetSandboxEngine(name string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(name, false)
	M.WriteHeader(O.GetId(), 1)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_sandbox_engine", name)
	}
}

// # Set the application ID
//
// Attach an application ID to the security context.
//
// The application ID is an opaque, sandbox-specific identifier for an
// application. See the well-known engines document for more details:
// https://gitlab.freedesktop.org/wayland/wayland-protocols/-/blob/main/staging/security-context/engines.md
//
// The compositor may use the application ID to group clients belonging to
// the same security context application.
//
// Whether this request is optional or not depends on the sandbox engine used.
//
// It is a protocol error to call this request twice. The already_set
// error is sent in this case.
func (S *SecurityContextV1) SetAppId(appId string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(appId, false)
	M.WriteHeader(O.GetId(), 2)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_app_id", appId)
	}
}

// # Set the instance ID
//
// Attach an instance ID to the security context.
//
// The instance ID is an opaque, sandbox-specific identifier for a running
// instance of an application. See the well-known engines document for
// more details:
// https://gitlab.freedesktop.org/wayland/wayland-protocols/-/blob/main/staging/security-context/engines.md
//
// Whether this request is optional or not depends on the sandbox engine used.
//
// It is a protocol error to call this request twice. The already_set
// error is sent in this case.
func (S *SecurityContextV1) SetInstanceId(instanceId string) {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteString(instanceId, false)
	M.WriteHeader(O.GetId(), 3)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "set_instance_id", instanceId)
	}
}

// # Register the security context
//
// Atomically register the new client and attach the security context
// metadata.
//
// If the provided metadata is inconsistent or does not match with out of
// band metadata (see
// https://gitlab.freedesktop.org/wayland/wayland-protocols/-/blob/main/staging/security-context/engines.md),
// the invalid_metadata error may be sent eventually.
//
// It's a protocol error to send any request other than "destroy" after
// this request. In this case, the already_used error is sent.
func (S *SecurityContextV1) Commit() {
	O := (*wl.Object)(S)
	M := wl.NewMessage(0)
	M.WriteHeader(O.GetId(), 4)
	O.Enqueue(M)

	if O.Debug() {
		M.DebugRequest(O.GetDisplay(), "commit")
	}
}
