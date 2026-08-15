package numpad

import (
	"testing"
	"time"

	"asus_driver/internal/layout"
)

func newPad() *Pad {
	return New(DefaultConfig(layout.M433IA()), 0, 1000, 0, 1000)
}

func kinds(actions []Action) []Kind {
	out := make([]Kind, len(actions))
	for i, a := range actions {
		out[i] = a.Kind
	}
	return out
}

func TestCalcFiresOnShortTapUpNotDown(t *testing.T) {
	p := newPad()
	t0 := time.Unix(0, 0)
	p.MoveX(30)
	p.MoveY(40)
	if got := p.Finger(true, t0); len(got) != 0 {
		t.Fatalf("finger down must not launch calc, got %v", kinds(got))
	}
	got := p.Finger(false, t0.Add(80*time.Millisecond))
	if len(got) != 1 || got[0].Kind != Calc {
		t.Fatalf("short tap up: want Calc, got %v", kinds(got))
	}
}

func TestCalcIgnoredOnSwipe(t *testing.T) {
	p := newPad()
	t0 := time.Unix(0, 0)
	p.MoveX(30)
	p.MoveY(40)
	p.Finger(true, t0)
	p.MoveX(400)
	p.MoveY(400)
	got := p.Finger(false, t0.Add(80*time.Millisecond))
	if len(got) != 0 {
		t.Fatalf("swipe must not launch calc, got %v", kinds(got))
	}
}

func TestNumlockHoldOnOff(t *testing.T) {
	p := newPad()
	t0 := time.Unix(0, 0)
	p.MoveX(980)
	p.MoveY(40)
	if got := p.Finger(true, t0); len(got) != 0 {
		t.Fatalf("hold start: %v", kinds(got))
	}
	if got := p.Tick(t0.Add(400 * time.Millisecond)); len(got) != 0 {
		t.Fatalf("too early: %v", kinds(got))
	}
	got := p.Tick(t0.Add(500 * time.Millisecond))
	if len(got) != 1 || got[0].Kind != EnterOn {
		t.Fatalf("want EnterOn, got %v", kinds(got))
	}
	p.SetMode(On)
	p.Finger(false, t0.Add(600*time.Millisecond))

	t1 := t0.Add(time.Second)
	p.MoveX(980)
	p.MoveY(40)
	p.Finger(true, t1)
	got = p.Tick(t1.Add(500 * time.Millisecond))
	if len(got) != 1 || got[0].Kind != EnterOff {
		t.Fatalf("want EnterOff, got %v", kinds(got))
	}
}

func TestQuickTapNumlockDoesNothing(t *testing.T) {
	p := newPad()
	t0 := time.Unix(0, 0)
	p.MoveX(980)
	p.MoveY(40)
	p.Finger(true, t0)
	got := p.Finger(false, t0.Add(80*time.Millisecond))
	if len(got) != 0 {
		t.Fatalf("short numlock tap must be ignored, got %v", kinds(got))
	}
}

func TestBrightnessOnlyWhenOn(t *testing.T) {
	p := newPad()
	p.SetMode(On)
	t0 := time.Unix(0, 0)
	p.MoveX(30)
	p.MoveY(40)
	p.Finger(true, t0)
	got := p.Finger(false, t0.Add(80*time.Millisecond))
	if len(got) != 1 || got[0].Kind != Brightness {
		t.Fatalf("want Brightness, got %v", kinds(got))
	}
}

func TestGridKeyDownUpAndPercentShift(t *testing.T) {
	p := newPad()
	p.SetMode(On)
	t0 := time.Unix(0, 0)

	p.Finger(true, t0)
	p.MoveX(200)
	got := p.MoveY(400)
	if len(got) != 1 || got[0].Kind != KeyDown || got[0].Code != layout.KeyKp4 || got[0].Shift {
		t.Fatalf("KP4 down: %+v", got)
	}
	got = p.Finger(false, t0.Add(80*time.Millisecond))
	if len(got) != 1 || got[0].Kind != KeyUp || got[0].Code != layout.KeyKp4 {
		t.Fatalf("KP4 up: %+v", got)
	}

	t1 := t0.Add(time.Second)
	p.Finger(true, t1)
	p.MoveX(900)
	got = p.MoveY(600)
	if len(got) != 1 || got[0].Kind != KeyDown || got[0].Code != layout.Key5 || !got[0].Shift {
		t.Fatalf("percent down: %+v", got)
	}
}

func TestCalcDespiteStalePreviousPosition(t *testing.T) {
	p := newPad()
	t0 := time.Unix(0, 0)
	p.MoveX(500)
	p.MoveY(500)
	p.Finger(true, t0)
	p.MoveX(50)
	p.MoveY(40)
	got := p.Finger(false, t0.Add(80*time.Millisecond))
	if len(got) != 1 || got[0].Kind != Calc {
		t.Fatalf("want Calc after rebasing stale start, got %v", kinds(got))
	}
}

func TestBrightnessDespiteStalePreviousPosition(t *testing.T) {
	p := newPad()
	p.SetMode(On)
	t0 := time.Unix(0, 0)
	p.MoveX(500)
	p.MoveY(500)
	p.Finger(true, t0)
	p.MoveX(50)
	p.MoveY(40)
	got := p.Finger(false, t0.Add(80*time.Millisecond))
	if len(got) != 1 || got[0].Kind != Brightness {
		t.Fatalf("want Brightness after rebasing stale start, got %v", kinds(got))
	}
}

func TestLeaveNumlockIconCancelsHold(t *testing.T) {
	p := newPad()
	t0 := time.Unix(0, 0)
	p.MoveX(980)
	p.MoveY(40)
	p.Finger(true, t0)
	p.MoveX(500)
	p.MoveY(400)
	if got := p.Tick(t0.Add(500 * time.Millisecond)); len(got) != 0 {
		t.Fatalf("left icon, hold must cancel, got %v", kinds(got))
	}
}

func TestSetModeIsCallerOwned(t *testing.T) {
	p := newPad()
	t0 := time.Unix(0, 0)
	p.MoveX(980)
	p.MoveY(40)
	p.Finger(true, t0)
	p.Tick(t0.Add(500 * time.Millisecond))
	if p.Mode() != Off {
		t.Fatal("FSM must not flip mode before hardware commit")
	}
}
