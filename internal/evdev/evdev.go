package evdev

import (
	"encoding/binary"
	"fmt"
	"os"
	"unsafe"

	"golang.org/x/sys/unix"
)

const (
	EV_SYN = 0
	EV_KEY = 1
	EV_ABS = 3

	ABS_X             = 0x00
	ABS_Y             = 0x01
	ABS_MT_POSITION_X = 0x35
	ABS_MT_POSITION_Y = 0x36
	BTN_TOOL_FINGER   = 0x145
	SYN_REPORT        = 0

	eventSize = 24
)

// EVIOCGRAB is _IOW('E', 0x90, int).
const eviocgrab = 0x40044590

type Event struct {
	Type  uint16
	Code  uint16
	Value int32
}

type absInfo struct {
	Value, Minimum, Maximum, Fuzz, Flat, Resolution int32
}

type Device struct {
	f *os.File
}

func Open(path string) (*Device, error) {
	f, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	return &Device{f: f}, nil
}

func (d *Device) Close() error {
	if d == nil || d.f == nil {
		return nil
	}
	_ = d.Ungrab()
	err := d.f.Close()
	d.f = nil
	return err
}

func (d *Device) AbsRange(axis uint16) (min, max int32, err error) {
	var info absInfo
	req := evIOCGABS(uint32(axis))
	if err := ioctl(d.f.Fd(), req, uintptr(unsafe.Pointer(&info))); err != nil {
		return 0, 0, fmt.Errorf("EVIOCGABS(%d): %w", axis, err)
	}
	return info.Minimum, info.Maximum, nil
}

// Grab/Ungrab pass 1/0 as the ioctl argument itself. evdev treats a
// non-NULL pointer as "grab again", which returns EBUSY if we already hold it.
func (d *Device) Grab() error {
	if err := ioctl(d.f.Fd(), eviocgrab, 1); err != nil {
		return fmt.Errorf("EVIOCGRAB: %w", err)
	}
	return nil
}

func (d *Device) Ungrab() error {
	if d == nil || d.f == nil {
		return nil
	}
	err := ioctl(d.f.Fd(), eviocgrab, 0)
	if err == unix.EINVAL {
		return nil
	}
	if err != nil {
		return fmt.Errorf("EVIOCGRAB 0: %w", err)
	}
	return nil
}

func (d *Device) Read() (Event, error) {
	var buf [eventSize]byte
	n, err := unix.Read(int(d.f.Fd()), buf[:])
	if err != nil {
		return Event{}, err
	}
	if n < eventSize {
		return Event{}, fmt.Errorf("short input_event read: %d", n)
	}
	return Event{
		Type:  binary.LittleEndian.Uint16(buf[16:18]),
		Code:  binary.LittleEndian.Uint16(buf[18:20]),
		Value: int32(binary.LittleEndian.Uint32(buf[20:24])),
	}, nil
}

func evIOCGABS(axis uint32) uintptr {
	const sizeofAbsInfo = 24
	return uintptr(2<<30 | sizeofAbsInfo<<16 | 'E'<<8 | (0x40 + axis))
}

func ioctl(fd, req, arg uintptr) error {
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, fd, req, arg)
	if errno != 0 {
		return errno
	}
	return nil
}
