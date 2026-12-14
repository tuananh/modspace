# Linux compatibility audit

Status: **audit only, no fixes implemented**

modspace targets Linux desktops broadly, but several parts currently assume a
particular display server, session manager, desktop utility set, or build
environment. The core windowing stack is delegated to MyGo and is mostly
portable. The assumptions are concentrated in system actions, screenshot
helpers, Wayland focus handling, and packaging.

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

### Screen locking

Relevant: [lock.go](../lock.go)

The lock path is now desktop-aware:

- Full desktops use `loginctl lock-session`, then verify `LockedHint` for up to
  one second.
- A detected `xss-lock`, `swayidle` or `hypridle` also uses that verified
  logind path.
- A full desktop or a detected handler is not overlaid with a foreign generic
  locker.
- Hyprland uses `hyprlock`; Sway uses `swaylock`; other Wayland sessions try
  `waylock`/`swaylock`.
- X11 tries `xsecurelock`, `i3lock`, `slock`, and `xscreensaver-command` only
  when the screensaver daemon is running.
- Direct lockers are checked to see that they do not exit immediately.
- `loginctl` is the final fallback and is always verified.

An unconfirmed lock is reported as an error rather than a false success.
Systems without logind, or full desktops that do not update `LockedHint`, may
still report uncertainty and should be covered by the compatibility matrix.

### Global shortcuts

Relevant: [app.go](../app.go), [settings.go](../settings.go), [main.go](../main.go)

Shortcut registration failures are no longer silent:

- The failure reason is stored and shown in **Preferences → General**.
- Preferences offers **Copy Command** and **Try Again**.
- The row explains how to bind `modspace --toggle` in the desktop.
- The tray menu marks the shortcut as unavailable where a tray exists.
- A one-time palette notice points to Preferences on first open after failure.
- Wayland portal registration is attempted once per launch, not once per
  fallback candidate, so users do not receive a stack of permission dialogs.
- `modspace --toggle` lets compositors handle the shortcut themselves.

Compositor examples:

```i3
bindsym $mod+space exec --no-startup-id modspace --toggle
```

```sway
bindsym $mod+space exec modspace --toggle
```

```hypr
bind = SUPER, Space, exec, modspace --toggle
```

GNOME and KDE users can create a custom keyboard shortcut that runs
`modspace --toggle`.

Some desktops still do not provide the GlobalShortcuts portal. That is a
desktop limitation, not a registration bug, and the fallback is explicit.
### Power and session actions follow the detected stack

Relevant: [power.go](../power.go), [app.go](../app.go), [settings.go](../settings.go)

modspace detects the stack a machine runs instead of assuming systemd: the
init from `/proc/1/comm` and the runtime markers (`/run/systemd/system`,
`/run/openrc`, `/run/runit` or `/etc/runit`, `/run/s6`, `/run/dinit`), a
login manager from whether `loginctl list-sessions` answers (systemd-logind
or elogind), and the desktop from the session environment. The detection is
logged at startup (`power: systemd · systemd-logind · i3`) and shown in
Preferences → Debug with the method each action uses first, e.g.
`Shut Down: systemd-logind via loginctl` or `Log Out: i3 via i3-msg`, and
`not available` where nothing is installed.

The commands tried, in order, are the login manager (`loginctl`), the
detected init's own tool (`systemctl`, `openrc-shutdown --poweroff|--reboot
now`, runit's `shutdown -P|-r now` or `zzz`), then the generic init commands
of non-systemd systems (`shutdown`, `poweroff`, `reboot`) and `pm-suspend`.
Commands of stacks that were not detected are not tried, and a confirmation
naming an action also names the method it will use.

A command that is missing is skipped, one that exits with failure in its
first moments is reported and the next is tried, and one still running after
that is taken as under way (poweroff and suspend block while the machine goes
down or sleeps). Errors name the detected stack and the failure.

Logout uses the desktop's own command (i3, Sway, Hyprland, GNOME and Budgie,
KDE Plasma, XFCE, Cinnamon, MATE, LXQt), then the login manager's
`terminate-session` for this user's seat-bearing session, found from
`XDG_SESSION_ID` or `loginctl list-sessions`. It never runs
`terminate-user`, which would end every process the user has, and it does not
guess when the session id is unknown.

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

### GPU is the default, with a CPU retry for a failing start

Relevant: [renderer.go](../renderer.go), [renderer_supervisor.go](../renderer_supervisor.go)

GPU rendering is the default. With it selected, modspace runs under a small
supervisor: the app is started as a child and reports its first frame on a
pipe. A child that exits with an error, or draws nothing for 20 seconds,
before that is taken as a GPU failure and started again with the CPU
renderer. The choice is saved as the CPU renderer, and the next palette open
says it fell back and where to change it.

NVIDIA proprietary, older Mesa, hybrid graphics, or a broken GSK renderer no
longer leave a blank palette without a way out. MyGo already draws in
software when a GPU renderer fails at runtime, and mygo picks Cairo when there
is no GPU device at all; the supervisor covers the rest, a renderer that
cannot start or a driver that keeps the first frame from arriving.

A user-chosen `GSK_RENDERER`, `GDK_DISABLE` or `GDK_DEBUG`, and `MYGO_GPU=0`,
turn the supervisor off: that renderer choice is the user's. `MYGO_GPU=1` is
still supervised, and a fallback sets `MYGO_GPU=0` for the retry.

This is not a vendor-specific code path, but “GPU by default” is still an
assumption about the graphics stack.

### Terminal and desktop-settings lists

Relevant: [app.go](../app.go), [terminal.go](../terminal.go), [catalog.go](../catalog.go)

The terminal chooser tries `$TERMINAL` first, split on whitespace so it may
carry arguments, and falls back to the list modspace knows when it does not
name something that can start:

```text
x-terminal-emulator, ghostty, foot, alacritty, kitty, wezterm,
gnome-terminal, konsole, xfce4-terminal, qterminal, lxterminal,
terminator, tilix, urxvt, st, xterm, guake, yakuake
```

`guake` and `yakuake` toggle their drop-down, so they come last.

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
2. Try compositor-specific lockers before `loginctl`; add `hyprlock`.
3. Make global-shortcut failure visible and document compositor binding.
4. Use the XDG Pictures directory and add KDE/XFCE screenshot tools.
5. Handle non-systemd power/suspend paths or explain them clearly. (Detection and init fallbacks done; see power.go)
6. Add automatic CPU renderer fallback or a startup diagnostic. (CPU retry done; see renderer_supervisor.go)
7. Expand terminal/system-settings discovery and `$TERMINAL`.
8. Decide whether to support Linux architectures beyond amd64/arm64.
9. Document GTK 4.14/CGO packaging and add packaging tests.
