package tui

// Style is an SGR parameter list, e.g. "1;31".
type Style string

const (
	Bold    Style = "1"
	Dim     Style = "2"
	Red     Style = "31"
	Green   Style = "32"
	Yellow  Style = "33"
	Blue    Style = "34"
	Magenta Style = "35"
	Cyan    Style = "36"
	Gray    Style = "90"
)

// Reset clears all SGR attributes.
const Reset = "\x1b[0m"

// S wraps text in the style's escape sequence. An empty style or empty text
// returns text unchanged.
func (s Style) S(text string) string {
	if s == "" || text == "" {
		return text
	}
	return "\x1b[" + string(s) + "m" + text + Reset
}

// Add combines two styles; if either is empty, the other is returned.
func (s Style) Add(o Style) Style {
	if s == "" {
		return o
	}
	if o == "" {
		return s
	}
	return s + ";" + o
}
