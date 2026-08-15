package layout

// Linux input key codes (linux/input-event-codes.h).
const (
	KeyLeftShift  = 42
	Key5          = 6
	KeyBackspace  = 14
	KeyKpAsterisk = 55
	KeyKp7        = 71
	KeyKp8        = 72
	KeyKp9        = 73
	KeyKpMinus    = 74
	KeyKp4        = 75
	KeyKp5        = 76
	KeyKp6        = 77
	KeyKpPlus     = 78
	KeyKp1        = 79
	KeyKp2        = 80
	KeyKp3        = 81
	KeyKp0        = 82
	KeyKpDot      = 83
	KeyKpEnter    = 96
	KeyKpSlash    = 98
	KeyKpEqual    = 117
	KeyCalc       = 140
)

// Key is one cell of the numpad overlay.
type Key struct {
	Code  int
	Shift bool
}

// Zone is a rectangle in normalized pad coordinates [0,1], origin top-left.
type Zone struct {
	X0, Y0 float64
	X1, Y1 float64
}

func (z Zone) Contains(nx, ny float64) bool {
	return nx >= z.X0 && nx < z.X1 && ny >= z.Y0 && ny < z.Y1
}

// Layout describes one NumberPad overlay (m433ia and similar).
type Layout struct {
	Name      string
	Cols      int
	Rows      int
	TopOffset float64
	Numlock   Zone
	Calc      Zone
	Keys      [][]Key
}

func (l Layout) At(row, col int) (Key, bool) {
	if row < 0 || col < 0 || row >= len(l.Keys) || col >= len(l.Keys[row]) {
		return Key{}, false
	}
	k := l.Keys[row][col]
	if k.Code == 0 {
		return Key{}, false
	}
	return k, true
}

func (l Layout) AllCodes() []int {
	seen := map[int]struct{}{
		KeyLeftShift: {},
		KeyCalc:      {},
	}
	for _, row := range l.Keys {
		for _, k := range row {
			if k.Code != 0 {
				seen[k.Code] = struct{}{}
			}
		}
	}
	out := make([]int, 0, len(seen))
	for c := range seen {
		out = append(out, c)
	}
	return out
}

// M433IA is the VivoBook M433IA overlay (% and = on the right column).
func M433IA() Layout {
	pct := Key{Code: Key5, Shift: true}
	return Layout{
		Name:      "m433ia",
		Cols:      5,
		Rows:      4,
		TopOffset: 0.3,
		// Matches the printed icons, not the old script's 10% strip.
		Numlock: Zone{X0: 0.95, Y0: 0, X1: 1.01, Y1: 0.09},
		// Left icon is easy to miss at the original 6%×7%; keep it in the
		// header strip so it does not eat the 7 key (row 0 starts ~7.5%).
		Calc: Zone{X0: 0, Y0: 0, X1: 0.14, Y1: 0.10},
		Keys: [][]Key{
			{{Code: KeyKp7}, {Code: KeyKp8}, {Code: KeyKp9}, {Code: KeyKpSlash}, {Code: KeyBackspace}},
			{{Code: KeyKp4}, {Code: KeyKp5}, {Code: KeyKp6}, {Code: KeyKpAsterisk}, {Code: KeyBackspace}},
			{{Code: KeyKp1}, {Code: KeyKp2}, {Code: KeyKp3}, {Code: KeyKpMinus}, pct},
			{{Code: KeyKp0}, {Code: KeyKpDot}, {Code: KeyKpEnter}, {Code: KeyKpPlus}, {Code: KeyKpEqual}},
		},
	}
}

func ByName(name string) (Layout, bool) {
	switch name {
	case "m433ia":
		return M433IA(), true
	default:
		return Layout{}, false
	}
}
