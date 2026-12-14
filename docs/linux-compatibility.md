# Linux compatibility

modspace targets Linux desktops broadly, but a few parts still assume a
particular display server, desktop utility set, or build environment. The
core windowing stack is delegated to MyGo and is mostly portable. The
remaining assumptions are concentrated in Wayland focus handling, screenshot
helpers, desktop-settings discovery, and packaging.

## What already travels well

- Applications are discovered and launched through XDG `.desktop` entries.
  GTK and Qt applications use the same path.
- Config, cache, data, and theme paths use XDG directories.
- X11 and Wayland windowing, clipboard, notifications, tray, and global
  shortcuts are delegated to MyGo.
- MyGo attempts the XDG GlobalShortcuts portal on Wayland.
- Global actions use `exec.LookPath`; no user-facing action hardcodes
  `/usr/bin/...`.
- CPU rendering is available as a fallback to GPU rendering.
- There is no NVIDIA- or AMD-specific code; both vendors use the same
  MyGo/GTK/Mesa/GSK path.
- X11 helpers degrade to no-ops when `WAYLAND_DISPLAY` is set.
- `WM_CLASS` and the app id are `modspace` whatever the executable is
  called, matching the desktop entry's `StartupWMClass` and window rules.

## High-risk assumptions

### Wayland click-outside dismissal

Relevant: [app.go](../app.go), [shape_other.go](../shape_other.go)

The blur handler asks whether the pointer is inside the palette and whether a
button is held:

```text
inside := pointerInWindow(l.panel)
dragging := windowDragHeld()
switch blurActionFor(inside, pointerButtonDown(), dragging) { ... }
```

On Wayland both pointer queries return false. The resulting action is
`blurKeep`, so clicking another window may leave the palette open instead of
dismissing it. It can also keep taking focus back shortly after opening.

This is the clearest Wayland functional bug.

### Screenshot helper coverage

Relevant: [app.go](../app.go)

Screenshots always go to:

```text
~/Pictures/modspace
```

They ignore the XDG Pictures directory (`xdg-user-dir PICTURES`), so localized
desktops can place images in `~/Images` or another folder.

The tool list only includes:

```text
grim
import
gnome-screenshot
```

Missing common tools:

```text
spectacle              KDE
xfce4-screenshooter    XFCE
cinnamon-screenshot    Cinnamon
mate-screenshot        MATE
```

On KDE Wayland, `grim` may not be installed and Spectacle is not tried. On
Wayland, falling through to ImageMagick's X11 `import` can also fail or capture
the wrong display.

## Medium-risk assumptions

### Wayland positioning and rounded corners

Relevant: [app.go](../app.go), [shape_x11.go](../shape_x11.go)

The palette is positioned with `SetContentBounds` near the pointer display.
Wayland generally does not let clients position top-level windows, so this
depends on MyGo or the compositor. Multi-monitor placement may differ.

Rounded corners are explicitly X11-only. On Wayland the app returns early and
relies on the compositor. A frameless square window is possible on compositors
that do not round client surfaces.

### System settings discovery

Relevant: [app.go](../app.go)

System Settings covers GNOME, KDE, XFCE, Cinnamon, MATE and LXQt. It does not
cover Budgie, Deepin, UKUI or LXDE, though it gracefully falls back to opening
the config directory.

### Non-amd64/arm64 Linux

Relevant: [shape_x11.go](../shape_x11.go), [display_wait_linux.go](../display_wait_linux.go),
[icontheme_linux.go](../icontheme_linux.go), [x11clipboard_linux.go](../x11clipboard_linux.go)

Several Linux helpers are restricted to:

```text
linux && (amd64 || arm64)
```

On linux/386, armv7, riscv64, ppc64le, etc.:

- No X11 shape/pointer helpers
- No display readiness wait
- No native X11 PNG clipboard read
- No GTK icon-theme lookup

The rest of the app may build, but features degrade silently. The packaging
target also names `linux-amd64` specifically.

### GTK 4.14 and CGO

Relevant: [README.md](../README.md), [Makefile](../Makefile)

The app requires GTK 4.14 or newer through MyGo and a CGO build for QuickJS.

That means:

- Older distro releases cannot run it
- Building needs a C compiler and GTK development files
- The result is not a self-contained static binary
- Cross-distro packaging is still amd64-oriented
- Flatpak/Snap packaging would need their own runtime work

This is a distribution assumption, not only a desktop-shell one.

## Lower-risk assumptions

- Color emoji fonts are assumed for weather icons and the emoji picker. Minimal
  systems may show missing-glyph boxes.
- The tray is optional. GNOME without a tray extension has none; failures are
  logged.
- Notifications fall back to logging.
- Screenshot filenames and folders are English-only.
- Weather time zones rely on the system tzdata.
- X11 helpers load `libX11.so.6` and `libgtk-4.so.1` via `dlopen`; mainstream
  distros have both, minimal systems may not.
- Tiling and panel behavior relies on MyGo's window hints. i3, Sway and
  Hyprland should be tested for floating, above, and focus behavior.
- Decimal/date formatting is not localized.

## Test matrix

| Dimension | Cases |
|---|---|
| X11 | i3, XFCE, GNOME Xorg, KDE X11 |
| Wayland | GNOME, KDE, Sway, Hyprland |
| GPU | Intel, AMD, NVIDIA; force CPU renderer |
| Distro | Ubuntu 24.04, Fedora, Arch, Debian 13, one non-systemd system |
| Session | systemd-logind, elogind/non-systemd |
| Display | single monitor, multi-monitor, HiDPI/fractional scaling |
| Runtime | minimal Wayland without X11 libs; no tray; no color emoji font |

## Hardening priorities

1. Dismiss correctly on Wayland, without breaking mod+drag.
2. Use the XDG Pictures directory and add Spectacle, xfce4-screenshooter,
   Cinnamon and MATE screenshot tools.
3. Expand System Settings discovery for Budgie, Deepin, UKUI and LXDE.
4. Decide whether to support Linux architectures beyond amd64/arm64.
5. Document GTK 4.14/CGO packaging and add packaging tests.
