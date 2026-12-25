package hfd

// MenuItem is one item in the application menu bar.
type MenuItem struct {
	Label  string // displayed text
	Action string // emits the "menu" event {action} to JS when selected
}

// serializeMenu encodes the menu bar into the C-readable format:
//
//	"MenuLabel\n" + "Label\x1fAction\n" for each item
//
// (characters that would break the serialization are stripped.)
func serializeMenu(opts Options) string {
	if len(opts.Menu) == 0 {
		return ""
	}
	label := opts.MenuLabel
	if label == "" {
		label = "Menu"
	}
	var b []byte
	b = append(b, sanitizeLabel(label, "Menu")...)
	b = append(b, '\n')
	for _, it := range opts.Menu {
		b = append(b, sanitizeLabel(it.Label, "?")...)
		b = append(b, 0x1f)
		b = append(b, sanitizeLabel(it.Action, "unknown")...)
		b = append(b, '\n')
	}
	return string(b)
}

// sanitizeLabel strips \n, \t, \x1f and , from s to keep the serialization safe.
func sanitizeLabel(s, fallback string) string {
	out := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '\n' || c == '\t' || c == ',' || c == 0x1f || c < 0x20 {
			continue
		}
		out = append(out, c)
	}
	if len(out) == 0 {
		return fallback
	}
	return string(out)
}
