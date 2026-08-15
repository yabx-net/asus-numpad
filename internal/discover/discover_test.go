package discover

import (
	"strings"
	"testing"
)

const sample = `I: Bus=0011 Vendor=0001 Product=0001 Version=ab83
N: Name="AT Translated Set 2 keyboard"
P: Phys=isa0060/serio0/input0
S: Sysfs=/devices/platform/i8042/serio0/input/input2
H: Handlers=sysrq kbd event2 leds 

I: Bus=0018 Vendor=04f3 Product=31b9 Version=0100
N: Name="ASUE140D:00 04F3:31B9 Mouse"
P: Phys=i2c-ASUE140D:00
S: Sysfs=/devices/platform/AMDI0010:00/i2c-0/i2c-ASUE140D:00/0018:04F3:31B9.0001/input/input7
H: Handlers=mouse0 event3 

I: Bus=0018 Vendor=04f3 Product=31b9 Version=0100
N: Name="ASUE140D:00 04F3:31B9 Touchpad"
P: Phys=i2c-ASUE140D:00
S: Sysfs=/devices/platform/AMDI0010:00/i2c-0/i2c-ASUE140D:00/0018:04F3:31B9.0001/input/input8
H: Handlers=mouse1 event4 
B: ABS=2e0800000000003
`

func TestParseASUE(t *testing.T) {
	d, err := Parse(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if d.EventPath != "/dev/input/event4" {
		t.Fatalf("event: %s", d.EventPath)
	}
	if d.I2CBus != 0 {
		t.Fatalf("i2c: %d", d.I2CBus)
	}
}

func TestParseMissing(t *testing.T) {
	_, err := Parse(strings.NewReader("N: Name=\"Foo\"\n"))
	if err == nil {
		t.Fatal("expected error")
	}
}
