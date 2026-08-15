package virtkbd

import (
	"encoding/binary"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

const (
	uiDevCreate  = 0x5501
	uiDevDestroy = 0x5502
	uiSetEvBit   = 0x40045564
	uiSetKeyBit  = 0x40045565
	evKey        = 1
	evSyn        = 0
	synReport    = 0
	absCnt       = 64
	eventSize    = 24
)

type Keyboard struct {
	f *os.File
}

func Open(name string, keys []int) (*Keyboard, error) {
	f, err := os.OpenFile("/dev/uinput", os.O_WRONLY, 0)
	if err != nil {
		return nil, err
	}
	k := &Keyboard{f: f}
	if err := k.setup(name, keys); err != nil {
		f.Close()
		return nil, err
	}
	return k, nil
}

func (k *Keyboard) setup(name string, keys []int) error {
	if err := ioctlInt(k.f.Fd(), uiSetEvBit, evKey); err != nil {
		return fmt.Errorf("UI_SET_EVBIT: %w", err)
	}
	seen := map[int]struct{}{}
	for _, code := range keys {
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		if err := ioctlInt(k.f.Fd(), uiSetKeyBit, code); err != nil {
			return fmt.Errorf("UI_SET_KEYBIT %d: %w", code, err)
		}
	}
	buf := make([]byte, 80+8+4+absCnt*4*4)
	copy(buf[0:80], name)
	binary.LittleEndian.PutUint16(buf[80:], 0x03) // BUS_USB
	binary.LittleEndian.PutUint16(buf[82:], 0x0b05)
	binary.LittleEndian.PutUint16(buf[84:], 0x0001)
	binary.LittleEndian.PutUint16(buf[86:], 1)
	if _, err := k.f.Write(buf); err != nil {
		return fmt.Errorf("uinput_user_dev: %w", err)
	}
	if err := ioctl(k.f.Fd(), uiDevCreate, 0); err != nil {
		return fmt.Errorf("UI_DEV_CREATE: %w", err)
	}
	return nil
}

func (k *Keyboard) Close() error {
	if k == nil || k.f == nil {
		return nil
	}
	_ = ioctl(k.f.Fd(), uiDevDestroy, 0)
	err := k.f.Close()
	k.f = nil
	return err
}

func (k *Keyboard) Key(code int, down bool) error {
	var v int32
	if down {
		v = 1
	}
	if err := k.write(evKey, uint16(code), v); err != nil {
		return err
	}
	return k.write(evSyn, synReport, 0)
}

func (k *Keyboard) Chord(shift bool, code int, down bool) error {
	if down {
		if shift {
			if err := k.write(evKey, 42, 1); err != nil {
				return err
			}
		}
		return k.Key(code, true)
	}
	if err := k.Key(code, false); err != nil {
		return err
	}
	if shift {
		if err := k.write(evKey, 42, 0); err != nil {
			return err
		}
		return k.write(evSyn, synReport, 0)
	}
	return nil
}

func (k *Keyboard) Tap(code int) error {
	if err := k.Key(code, true); err != nil {
		return err
	}
	return k.Key(code, false)
}

func (k *Keyboard) write(typ, code uint16, value int32) error {
	var buf [eventSize]byte
	binary.LittleEndian.PutUint16(buf[16:18], typ)
	binary.LittleEndian.PutUint16(buf[18:20], code)
	binary.LittleEndian.PutUint32(buf[20:24], uint32(value))
	n, err := unix.Write(int(k.f.Fd()), buf[:])
	if err != nil {
		return err
	}
	if n != eventSize {
		return fmt.Errorf("short uinput write: %d", n)
	}
	return nil
}

func ioctl(fd, req, arg uintptr) error {
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, fd, req, arg)
	if errno != 0 {
		return errno
	}
	return nil
}

func ioctlInt(fd uintptr, req int, arg int) error {
	return ioctl(fd, uintptr(req), uintptr(arg))
}
