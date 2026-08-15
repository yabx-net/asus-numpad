package numpad

import (
	"time"

	"asus_driver/internal/layout"
)

type Mode int

const (
	Off Mode = iota
	On
)

type Kind int

const (
	EnterOn Kind = iota + 1
	EnterOff
	Brightness
	Calc
	KeyDown
	KeyUp
)

type Action struct {
	Kind  Kind
	Code  int
	Shift bool
}

type Config struct {
	Layout      layout.Layout
	Hold        time.Duration
	MinTap      time.Duration
	MaxMoveFrac float64
}

func DefaultConfig(l layout.Layout) Config {
	return Config{
		Layout:      l,
		Hold:        500 * time.Millisecond,
		MinTap:      10 * time.Millisecond,
		MaxMoveFrac: 0.06,
	}
}

// Pad is a pure gesture/mode machine. It never talks to hardware.
// Mode changes are requested via EnterOn/EnterOff; the caller commits
// with SetMode only after i2c+grab succeed.
type Pad struct {
	cfg  Config
	minX int32
	maxX int32
	minY int32
	maxY int32
	mode Mode

	x, y           int32
	startX, startY int32
	haveX, haveY   bool
	sampleX        bool
	sampleY        bool
	startLocked    bool
	active         bool
	start          time.Time
	moved          bool
	holdFired      bool
	holdCancel     bool
	held           layout.Key
	holding        bool
}

func New(cfg Config, minX, maxX, minY, maxY int32) *Pad {
	return &Pad{cfg: cfg, minX: minX, maxX: maxX, minY: minY, maxY: maxY}
}

func (p *Pad) Mode() Mode { return p.mode }

func (p *Pad) SetMode(m Mode) {
	p.mode = m
}

func (p *Pad) MoveX(v int32) []Action {
	p.x = v
	p.haveX = true
	if p.active {
		p.sampleX = true
	}
	return p.afterMove()
}

func (p *Pad) MoveY(v int32) []Action {
	p.y = v
	p.haveY = true
	if p.active {
		p.sampleY = true
	}
	return p.afterMove()
}

func (p *Pad) afterMove() []Action {
	a := p.lockStart()
	p.noteMove()
	return a
}

func (p *Pad) Finger(down bool, now time.Time) []Action {
	if down {
		return p.fingerDown(now)
	}
	return p.fingerUp(now)
}

func (p *Pad) Tick(now time.Time) []Action {
	if !p.active || p.holdFired || p.holdCancel || p.moved || !p.havePos() {
		return nil
	}
	if now.Sub(p.start) < p.cfg.Hold {
		return nil
	}
	cx, cy := p.norm(p.x, p.y)
	sx, sy := cx, cy
	if p.startLocked {
		sx, sy = p.norm(p.startX, p.startY)
	}
	if !p.cfg.Layout.Numlock.Contains(sx, sy) || !p.cfg.Layout.Numlock.Contains(cx, cy) {
		return nil
	}
	p.holdFired = true
	if p.mode == Off {
		return []Action{{Kind: EnterOn}}
	}
	return []Action{{Kind: EnterOff}}
}

func (p *Pad) fingerDown(now time.Time) []Action {
	p.active = true
	p.start = now
	p.moved = false
	p.holdFired = false
	p.holdCancel = false
	p.holding = false
	p.held = layout.Key{}
	p.startLocked = false
	p.sampleX = false
	p.sampleY = false
	if p.havePos() {
		p.startX, p.startY = p.x, p.y
	}
	return nil
}

func (p *Pad) fingerUp(now time.Time) []Action {
	if !p.active {
		return nil
	}
	p.active = false
	defer p.resetTouch()

	if p.holdFired {
		return nil
	}
	if p.holding {
		a := Action{Kind: KeyUp, Code: p.held.Code, Shift: p.held.Shift}
		p.holding = false
		p.held = layout.Key{}
		return []Action{a}
	}
	if !p.havePos() || p.moved {
		return nil
	}
	dt := now.Sub(p.start)
	if dt < p.cfg.MinTap || dt >= p.cfg.Hold {
		return nil
	}
	ex, ey := p.norm(p.x, p.y)
	// Decide by where the tap ended. Requiring the (possibly stale) start
	// inside the tiny icon made calc/brightness almost impossible to hit.
	if p.cfg.Layout.Calc.Contains(ex, ey) {
		if p.mode == Off {
			return []Action{{Kind: Calc}}
		}
		return []Action{{Kind: Brightness}}
	}
	if p.mode == On {
		if key, ok := p.keyAt(ex, ey); ok {
			return []Action{
				{Kind: KeyDown, Code: key.Code, Shift: key.Shift},
				{Kind: KeyUp, Code: key.Code, Shift: key.Shift},
			}
		}
	}
	return nil
}

func (p *Pad) resetTouch() {
	p.holding = false
	p.held = layout.Key{}
	p.holdFired = false
	p.holdCancel = false
	p.moved = false
	p.startLocked = false
	p.sampleX = false
	p.sampleY = false
}

func (p *Pad) lockStart() []Action {
	if !p.active || p.startLocked || !p.sampleX || !p.sampleY {
		return nil
	}
	p.startX, p.startY = p.x, p.y
	p.startLocked = true
	if p.mode != On || p.holding || p.holdFired {
		return nil
	}
	nx, ny := p.norm(p.x, p.y)
	if p.cfg.Layout.Numlock.Contains(nx, ny) || p.cfg.Layout.Calc.Contains(nx, ny) {
		return nil
	}
	key, ok := p.keyAt(nx, ny)
	if !ok {
		return nil
	}
	p.holding = true
	p.held = key
	return []Action{{Kind: KeyDown, Code: key.Code, Shift: key.Shift}}
}

func (p *Pad) noteMove() {
	if !p.active || p.moved || !p.startLocked || !p.havePos() {
		return
	}
	dx := p.fracX(p.x) - p.fracX(p.startX)
	dy := p.fracY(p.y) - p.fracY(p.startY)
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if dx > p.cfg.MaxMoveFrac || dy > p.cfg.MaxMoveFrac {
		p.moved = true
		p.holdCancel = true
		return
	}
	nx, ny := p.norm(p.x, p.y)
	sx, sy := p.norm(p.startX, p.startY)
	if p.cfg.Layout.Numlock.Contains(sx, sy) && !p.cfg.Layout.Numlock.Contains(nx, ny) {
		p.holdCancel = true
	}
}

func (p *Pad) havePos() bool { return p.haveX && p.haveY }

func (p *Pad) keyAt(nx, ny float64) (layout.Key, bool) {
	spanX := p.maxX - p.minX + 1
	spanY := p.maxY - p.minY
	if spanX <= 0 || spanY <= 0 {
		return layout.Key{}, false
	}
	// Same mapping as the original script, but origin-shifted.
	x := p.x - p.minX
	y := p.y - p.minY
	col := int(float64(p.cfg.Layout.Cols) * float64(x) / float64(spanX))
	row := int(float64(p.cfg.Layout.Rows)*float64(y)/float64(spanY) - p.cfg.Layout.TopOffset)
	return p.cfg.Layout.At(row, col)
}

func (p *Pad) norm(x, y int32) (float64, float64) {
	return p.fracX(x), p.fracY(y)
}

func (p *Pad) fracX(x int32) float64 {
	span := p.maxX - p.minX
	if span <= 0 {
		return 0
	}
	return float64(x-p.minX) / float64(span)
}

func (p *Pad) fracY(y int32) float64 {
	span := p.maxY - p.minY
	if span <= 0 {
		return 0
	}
	return float64(y-p.minY) / float64(span)
}
