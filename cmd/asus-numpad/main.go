package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"asus_driver/internal/discover"
	"asus_driver/internal/evdev"
	"asus_driver/internal/i2cled"
	"asus_driver/internal/layout"
	"asus_driver/internal/numpad"
	"asus_driver/internal/virtkbd"
)

func main() {
	var (
		layoutName = flag.String("layout", "m433ia", "numpad overlay")
		hold       = flag.Duration("hold", 500*time.Millisecond, "NumLock icon hold to toggle")
		verbose    = flag.Bool("v", false, "debug logs")
		devices    = flag.String("devices", "/proc/bus/input/devices", "input devices file")
	)
	flag.Parse()

	level := slog.LevelInfo
	if *verbose {
		level = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})))

	l, ok := layout.ByName(*layoutName)
	if !ok {
		slog.Error("unknown layout", "name", *layoutName)
		os.Exit(2)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, l, *hold, *devices); err != nil {
		slog.Error("exit", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, l layout.Layout, hold time.Duration, devicesPath string) error {
	found, err := discover.FindRetry(devicesPath, 20, 250*time.Millisecond)
	if err != nil {
		return err
	}
	slog.Info("touchpad", "event", found.EventPath, "i2c", found.I2CBus)

	tp, err := evdev.Open(found.EventPath)
	if err != nil {
		return err
	}
	defer tp.Close()

	minX, maxX, err := tp.AbsRange(evdev.ABS_X)
	if err != nil {
		return err
	}
	minY, maxY, err := tp.AbsRange(evdev.ABS_Y)
	if err != nil {
		return err
	}
	slog.Info("abs", "minX", minX, "maxX", maxX, "minY", minY, "maxY", maxY)

	led, err := i2cled.Open(found.I2CBus)
	if err != nil {
		return err
	}
	defer led.Close()
	if err := led.Off(); err != nil {
		slog.Warn("initial led off failed", "err", err)
	}

	kbd, err := virtkbd.Open("ASUS NumberPad", l.AllCodes())
	if err != nil {
		return err
	}
	defer kbd.Close()

	cfg := numpad.DefaultConfig(l)
	cfg.Hold = hold
	pad := numpad.New(cfg, minX, maxX, minY, maxY)

	d := &driver{
		pad:    pad,
		tp:     tp,
		led:    led,
		kbd:    kbd,
		levels: i2cled.DefaultLevels,
		bri:    len(i2cled.DefaultLevels) - 1, // high
	}
	defer d.shutdown()

	evCh := make(chan evdev.Event, 64)
	errCh := make(chan error, 1)
	go func() {
		for {
			ev, err := tp.Read()
			if err != nil {
				errCh <- err
				return
			}
			select {
			case evCh <- ev:
			case <-ctx.Done():
				return
			}
		}
	}()

	tick := time.NewTicker(20 * time.Millisecond)
	defer tick.Stop()

	slog.Info("ready", "layout", l.Name, "hold", hold)
	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-errCh:
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("evdev: %w", err)
		case ev := <-evCh:
			if err := d.handle(ev); err != nil {
				slog.Warn("event", "err", err)
			}
		case now := <-tick.C:
			if err := d.apply(pad.Tick(now)); err != nil {
				slog.Warn("tick", "err", err)
			}
		}
	}
}

type driver struct {
	pad           *numpad.Pad
	tp            *evdev.Device
	led           *i2cled.LED
	kbd           *virtkbd.Keyboard
	levels        []byte
	bri           int
	pendingUngrab bool
}

func (d *driver) handle(ev evdev.Event) error {
	switch ev.Type {
	case evdev.EV_ABS:
		switch ev.Code {
		case evdev.ABS_MT_POSITION_X, evdev.ABS_X:
			return d.apply(d.pad.MoveX(ev.Value))
		case evdev.ABS_MT_POSITION_Y, evdev.ABS_Y:
			return d.apply(d.pad.MoveY(ev.Value))
		}
		return nil
	case evdev.EV_KEY:
		if ev.Code != evdev.BTN_TOOL_FINGER {
			return nil
		}
		down := ev.Value != 0
		err := d.apply(d.pad.Finger(down, time.Now()))
		if !down {
			if uerr := d.releasePending(); err == nil {
				err = uerr
			}
		}
		return err
	default:
		return nil
	}
}

func (d *driver) apply(actions []numpad.Action) error {
	for _, a := range actions {
		if err := d.applyOne(a); err != nil {
			return err
		}
	}
	return nil
}

func (d *driver) applyOne(a numpad.Action) error {
	switch a.Kind {
	case numpad.EnterOn:
		if err := d.led.On(); err != nil {
			return fmt.Errorf("led on: %w", err)
		}
		if err := d.led.Set(d.levels[d.bri]); err != nil {
			_ = d.led.Off()
			return fmt.Errorf("led brightness: %w", err)
		}
		if err := d.tp.Grab(); err != nil {
			_ = d.led.Off()
			return fmt.Errorf("grab: %w", err)
		}
		d.pad.SetMode(numpad.On)
		slog.Info("numpad on", "brightness", fmt.Sprintf("0x%02x", d.levels[d.bri]))
	case numpad.EnterOff:
		if err := d.led.Off(); err != nil {
			return fmt.Errorf("led off: %w", err)
		}
		d.pad.SetMode(numpad.Off)
		d.pendingUngrab = true
		slog.Info("numpad off")
	case numpad.Brightness:
		next := (d.bri + 1) % len(d.levels)
		if err := d.led.Set(d.levels[next]); err != nil {
			return fmt.Errorf("brightness: %w", err)
		}
		d.bri = next
		slog.Info("brightness", "level", fmt.Sprintf("0x%02x", d.levels[d.bri]))
	case numpad.Calc:
		if err := d.kbd.Tap(layout.KeyCalc); err != nil {
			return fmt.Errorf("calc: %w", err)
		}
		slog.Info("calculator")
	case numpad.KeyDown:
		if err := d.kbd.Chord(a.Shift, a.Code, true); err != nil {
			return fmt.Errorf("keydown %d: %w", a.Code, err)
		}
	case numpad.KeyUp:
		if err := d.kbd.Chord(a.Shift, a.Code, false); err != nil {
			return fmt.Errorf("keyup %d: %w", a.Code, err)
		}
	}
	return nil
}

func (d *driver) releasePending() error {
	if !d.pendingUngrab {
		return nil
	}
	d.pendingUngrab = false
	if err := d.tp.Ungrab(); err != nil {
		return fmt.Errorf("ungrab: %w", err)
	}
	slog.Info("touchpad released")
	return nil
}

func (d *driver) shutdown() {
	_ = d.led.Off()
	d.pendingUngrab = false
	_ = d.tp.Ungrab()
	slog.Info("shutdown")
}
