package discover

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"
)

var (
	i2cRe   = regexp.MustCompile(`i2c-(\d+)`)
	eventRe = regexp.MustCompile(`event(\d+)`)
)

type Device struct {
	EventPath string // /dev/input/eventN
	I2CBus    int
}

func Find(path string) (Device, error) {
	f, err := os.Open(path)
	if err != nil {
		return Device{}, err
	}
	defer f.Close()
	return Parse(f)
}

func FindRetry(path string, tries int, wait time.Duration) (Device, error) {
	var last error
	for i := 0; i < tries; i++ {
		d, err := Find(path)
		if err == nil {
			return d, nil
		}
		last = err
		time.Sleep(wait)
	}
	if last == nil {
		last = fmt.Errorf("touchpad not found")
	}
	return Device{}, last
}

func Parse(r io.Reader) (Device, error) {
	var (
		inPad  bool
		event  string
		i2cBus = -1
	)
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			if event != "" && i2cBus >= 0 {
				break
			}
			inPad = false
			continue
		}
		if strings.HasPrefix(line, "N: Name=") {
			if isTouchpad(line) {
				inPad = true
				event = ""
				i2cBus = -1
			} else {
				inPad = false
			}
			continue
		}
		if !inPad {
			continue
		}
		if strings.HasPrefix(line, "S: ") {
			if m := i2cRe.FindStringSubmatch(line); len(m) > 1 {
				fmt.Sscanf(m[1], "%d", &i2cBus)
			}
		}
		if strings.HasPrefix(line, "H: ") {
			if m := eventRe.FindStringSubmatch(line); len(m) > 1 {
				event = m[1]
			}
		}
		if event != "" && i2cBus >= 0 {
			break
		}
	}
	if err := sc.Err(); err != nil {
		return Device{}, err
	}
	if event == "" || i2cBus < 0 {
		return Device{}, fmt.Errorf("ASUE/ELAN touchpad with i2c id not found")
	}
	return Device{
		EventPath: "/dev/input/event" + event,
		I2CBus:    i2cBus,
	}, nil
}

func isTouchpad(nameLine string) bool {
	return strings.Contains(nameLine, "Touchpad") &&
		(strings.Contains(nameLine, "ASUE") || strings.Contains(nameLine, "ELAN"))
}
