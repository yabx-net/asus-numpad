# asus-numpad

Linux userspace daemon that turns an ASUS touchpad NumberPad into a real
numeric keypad. One static Go binary: evdev, uinput, and i2c. No Python.

The kernel does not expose NumberPad as a keypad. This daemon reads the
touchpad, injects keys, and drives the backlight over i2c address `0x15`.

## Hardware

The i2c protocol is shared by many ASUS NumberPad laptops. **This tree
implements the m433ia overlay** (5×4 grid with `%` and `=`).

Developed on **ASUE140D `04F3:31B9`** (same HID id as layout `up5401ea`).
Other ASUS/ELAN pads may light up, but icon zones and the key grid only
match if the printed overlay is the same.

## Gestures

| Gesture | Where | Action |
| --- | --- | --- |
| Hold ~0.5 s | Top-right (NumLock icon) | Toggle numpad on/off |
| Short tap | Top-left, pointer mode | `KEY_CALC` |
| Short tap | Top-left, numpad mode | Backlight `0x41` → `0x44` → `0x48` |
| Press a cell | Grid, numpad mode only | Layout key |

A short tap on NumLock is ignored. A swipe from the calculator corner does
not launch the calculator.

Backlight: `0x01` turns the pad on, `0x00` turns it off. Brightness on this
firmware is `0x41`–`0x48`, not the old Python values `0x1f` / `0x18`.
Mode and LED change only after a successful i2c write.

`KEY_NUMLOCK` is not sent to the system, so the keyboard LED does not drift
out of sync with the touchpad.

After turning the numpad off, libinput may swallow the next cursor motion.
One extra tap usually restores the pointer.

## Layout (m433ia)

```
7  8  9  /  Backspace
4  5  6  *  Backspace
1  2  3  -  %
0  .  Enter +  =
```

## Conflict with the Python driver

Stop `asus_touchpad_numpad.service` if it is installed. Both grab the
touchpad exclusively:

```bash
sudo systemctl stop asus_touchpad_numpad.service
sudo systemctl disable asus_touchpad_numpad.service
```

## Requirements

- Linux, Go 1.22+
- `uinput` and `i2c-dev` modules
- Access to `/dev/input/event*`, `/dev/uinput`, `/dev/i2c-*` (typically root)

## Build

```bash
go test ./...
make
```

## Run

```bash
sudo ./asus-numpad -v
```

Ctrl+C turns the backlight off and releases the grab.

Flags:

| Flag | Default | |
| --- | --- | --- |
| `-layout` | `m433ia` | Overlay name |
| `-hold` | `500ms` | NumLock hold time |
| `-v` | off | Verbose log |
| `-devices` | `/proc/bus/input/devices` | Device list |

If `calculator` appears in the log but no app opens, bind `XF86Calculator`
in the desktop session.

## systemd

```bash
sudo make install
sudo systemctl enable --now asus-numpad.service
```

```bash
sudo make uninstall
```
