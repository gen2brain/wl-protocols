package main

import _ "codeberg.org/tesselslate/wl"

//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/linux_dmabuf.go internal/stable/linux-dmabuf/linux-dmabuf-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/presentation_time.go internal/stable/presentation-time/presentation-time.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/tablet_v2.go internal/stable/tablet/tablet-v2.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/viewporter.go internal/stable/viewporter/viewporter.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace xdg -out xdg/shell.go internal/stable/xdg-shell/xdg-shell.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/alpha_modifier.go internal/staging/alpha-modifier/alpha-modifier-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/commit_timing.go internal/staging/commit-timing/commit-timing-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/content_type.go internal/staging/content-type/content-type-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/cursor_shape.go internal/staging/cursor-shape/cursor-shape-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/drm_lease.go internal/staging/drm-lease/drm-lease-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace ext -out ext/foreign_toplevel_list.go internal/staging/ext-foreign-toplevel-list/ext-foreign-toplevel-list-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace ext -out ext/idle_notify.go internal/staging/ext-idle-notify/ext-idle-notify-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace ext -out ext/image_capture_source.go internal/staging/ext-image-capture-source/ext-image-capture-source-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace ext -out ext/image_copy_capture.go internal/staging/ext-image-copy-capture/ext-image-copy-capture-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace ext -out ext/session_lock.go internal/staging/ext-session-lock/ext-session-lock-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace ext -out ext/transient_seat.go internal/staging/ext-transient-seat/ext-transient-seat-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/fifo.go internal/staging/fifo/fifo-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/fractional_scale.go internal/staging/fractional-scale/fractional-scale-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/linux_drm_syncobj.go internal/staging/linux-drm-syncobj/linux-drm-syncobj-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/security_context.go internal/staging/security-context/security-context-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/single_pixel_buffer.go internal/staging/single-pixel-buffer/single-pixel-buffer-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace wp -out wp/tearing_control.go internal/staging/tearing-control/tearing-control-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace xdg -out xdg/activation.go internal/staging/xdg-activation/xdg-activation-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace xdg -out xdg/dialog.go internal/staging/xdg-dialog/xdg-dialog-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace xdg -out xdg/system_bell.go internal/staging/xdg-system-bell/xdg-system-bell-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace xdg -out xdg/toplevel_drag.go internal/staging/xdg-toplevel-drag/xdg-toplevel-drag-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace xdg -out xdg/toplevel_icon.go internal/staging/xdg-toplevel-icon/xdg-toplevel-icon-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/fullscreen_shell_v1.go internal/unstable/fullscreen-shell/fullscreen-shell-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/idle_inhibit_v1.go internal/unstable/idle-inhibit/idle-inhibit-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/input_method_v1.go internal/unstable/input-method/input-method-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/input_timestamps_v1.go internal/unstable/input-timestamps/input-timestamps-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/keyboard_shortcuts_inhibit_v1.go internal/unstable/keyboard-shortcuts-inhibit/keyboard-shortcuts-inhibit-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/linux_explicit_synchronization_v1.go internal/unstable/linux-explicit-synchronization/linux-explicit-synchronization-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/pointer_constraints_v1.go internal/unstable/pointer-constraints/pointer-constraints-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/pointer_gestures_v1.go internal/unstable/pointer-gestures/pointer-gestures-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/primary_selection_v1.go internal/unstable/primary-selection/primary-selection-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/relative_pointer_v1.go internal/unstable/relative-pointer/relative-pointer-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/tablet_v1.go internal/unstable/tablet/tablet-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/text_input_v1.go internal/unstable/text-input/text-input-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zwp -out zwp/text_input_v3.go internal/unstable/text-input/text-input-unstable-v3.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zxdg -out zxdg/decoration_v1.go internal/unstable/xdg-decoration/xdg-decoration-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zxdg -out zxdg/foreign_v1.go internal/unstable/xdg-foreign/xdg-foreign-unstable-v1.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zxdg -out zxdg/foreign_v2.go internal/unstable/xdg-foreign/xdg-foreign-unstable-v2.xml
//go:generate go run codeberg.org/tesselslate/wl/cmd/scanner -namespace zxdg -out zxdg/output_v1.go internal/unstable/xdg-output/xdg-output-unstable-v1.xml
