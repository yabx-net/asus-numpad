package i2cled

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

const (
	addr          = 0x15
	i2cSlave      = 0x0703
	i2cSlaveForce = 0x0706
	onValue       = 0x01
	offValue      = 0x00
)

// Brightness steps for ASUE140D / 04F3:31B9 (up5401ea). 0x01 only turns
// the pad on; 0x1f/0x18 from the old Python script are ignored by this firmware.
var DefaultLevels = []byte{0x41, 0x44, 0x48}

type LED struct {
	f *os.File
}

func Open(bus int) (*LED, error) {
	path := fmt.Sprintf("/dev/i2c-%d", bus)
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return nil, err
	}
	if err := ioctlInt(f.Fd(), i2cSlaveForce, addr); err != nil {
		if err2 := ioctlInt(f.Fd(), i2cSlave, addr); err2 != nil {
			f.Close()
			return nil, fmt.Errorf("I2C_SLAVE 0x15 on %s: force=%v slave=%v", path, err, err2)
		}
	}
	return &LED{f: f}, nil
}

func (l *LED) Close() error {
	if l == nil || l.f == nil {
		return nil
	}
	err := l.f.Close()
	l.f = nil
	return err
}

func (l *LED) Set(level byte) error {
	pkt := []byte{0x05, 0x00, 0x3d, 0x03, 0x06, 0x00, 0x07, 0x00, 0x0d, 0x14, 0x03, level, 0xad}
	n, err := l.f.Write(pkt)
	if err != nil {
		return fmt.Errorf("i2c write 0x%02x: %w", level, err)
	}
	if n != len(pkt) {
		return fmt.Errorf("i2c short write: %d", n)
	}
	return nil
}

func (l *LED) Off() error { return l.Set(offValue) }

func (l *LED) On() error { return l.Set(onValue) }

func ioctlInt(fd uintptr, req, arg int) error {
	_, _, errno := unix.Syscall(unix.SYS_IOCTL, fd, uintptr(req), uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}
