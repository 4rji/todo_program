package splash

import (
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// textGlow scales the light that reaches the background behind the view, low
// enough to keep text readable while the sweep passes under it.
const textGlow = 0.30

// glyphGlow brightens the glyphs, since saturated colors look dimmer than the
// gray the shades were chosen for.
const glyphGlow = 1.35

// Behind draws the current animation frame behind view. Text and layout are
// kept: glyphs only fill blank areas, and the star shows through text as a
// lighter cell background. Short views gain blank lines down to the star,
// never beyond the screen height.
func (s Startup) Behind(view string) string {
	if !s.Active() || s.started.IsZero() {
		return view
	}
	left, top := (s.columns-width)/2, (s.rows-height)/2
	lines := strings.Split(strings.TrimSuffix(view, "\n"), "\n")
	for len(lines) < top+height {
		lines = append(lines, "")
	}
	for y := 0; y < height; y++ {
		lines[top+y] = s.overlay(lines[top+y], left, y)
	}
	return strings.Join(lines, "\n")
}

func (s Startup) overlay(line string, left, y int) string {
	// Find the blank cells first, so gaps between words can stay clear.
	type token struct {
		text  string
		cells int
	}
	var tokens []token
	var blank []bool
	var state byte
	for len(line) > 0 {
		seq, cells, n, next := ansi.DecodeSequence(line, state, nil)
		line, state = line[n:], next
		tokens = append(tokens, token{seq, cells})
		for range cells {
			blank = append(blank, seq == " ")
		}
	}
	// Past its text, the terminal shows the line's current background.
	for len(blank) < left+width {
		tokens = append(tokens, token{" ", 1})
		blank = append(blank, true)
	}
	isBlank := func(x int) bool { return x < 0 || x >= len(blank) || blank[x] }

	var out strings.Builder
	out.Grow(len(tokens) * 24)
	style := newSGRState(s.base)
	fg, bg := style.fg, style.bgCode // What the terminal is currently set to.
	set := func(wantFG, wantBG string) {
		if wantFG != fg {
			out.WriteString("\x1b[" + wantFG + "m")
			fg = wantFG
		}
		if wantBG != bg {
			out.WriteString("\x1b[" + wantBG + "m")
			bg = wantBG
		}
	}

	column := 0
	for _, t := range tokens {
		if t.cells == 0 {
			set(style.fg, style.bgCode)
			out.WriteString(t.text)
			if isSGR(t.text) {
				style.apply(t.text[2:len(t.text)-1], s.base)
				fg, bg = style.fg, style.bgCode
			}
			continue
		}
		x := column - left
		column += t.cells
		text, cellFG, cellBG := t.text, style.fg, style.bgCode
		if x >= 0 && x < width && s.star[y][x].glyph != 0 && !style.reverse {
			c := s.star[y][x]
			level := c.shade * glow(x, y, s.progress)
			behind := style.bg
			if style.trueColor {
				behind = lit(style.bg, x, y, level*textGlow)
				cellBG = "48;" + behind.params()
			}
			if level > 0 && t.text == " " && isBlank(column-2) && isBlank(column) {
				text, cellFG = string(c.glyph), "38;"+lit(behind, x, y, level*glyphGlow).params()
			}
		}
		set(cellFG, cellBG)
		out.WriteString(text)
	}
	set(style.fg, style.bgCode)
	return out.String()
}

// sgrState tracks just enough of a line's styling to tint and restore cells.
type sgrState struct {
	fg, bgCode string // Parameters that restore the colors, such as "39".
	bg         rgb
	trueColor  bool // bg was set as an exact color, so tinting it is safe.
	reverse    bool
}

func newSGRState(terminal rgb) sgrState {
	return sgrState{fg: "39", bgCode: "49", bg: terminal}
}

func isSGR(seq string) bool {
	if len(seq) < 3 || !strings.HasPrefix(seq, "\x1b[") || seq[len(seq)-1] != 'm' {
		return false
	}
	return strings.Trim(seq[2:len(seq)-1], "0123456789;") == ""
}

func (s *sgrState) apply(params string, terminal rgb) {
	parts := strings.Split(params, ";")
	setBG := func(code string, c rgb, trueColor bool) {
		s.bgCode, s.bg, s.trueColor = code, c, trueColor
	}
	for i := 0; i < len(parts); i++ {
		code, _ := strconv.Atoi(parts[i]) // An empty parameter means 0.
		switch {
		case code == 0:
			*s = newSGRState(terminal)
		case code == 7:
			s.reverse = true
		case code == 27:
			s.reverse = false
		case code >= 30 && code <= 37 || code == 39 || code >= 90 && code <= 97:
			s.fg = parts[i]
		case code == 49:
			setBG("49", terminal, false)
		case code >= 40 && code <= 47:
			setBG(parts[i], indexedColor(code-40), false)
		case code >= 100 && code <= 107:
			setBG(parts[i], indexedColor(code-100+8), false)
		case (code == 38 || code == 48) && i+4 < len(parts) && parts[i+1] == "2":
			full := strings.Join(parts[i:i+5], ";")
			if code == 38 {
				s.fg = full
			} else {
				r, _ := strconv.Atoi(parts[i+2])
				g, _ := strconv.Atoi(parts[i+3])
				b, _ := strconv.Atoi(parts[i+4])
				setBG(full, rgb{r, g, b}, true)
			}
			i += 4
		case (code == 38 || code == 48) && i+2 < len(parts) && parts[i+1] == "5":
			full := strings.Join(parts[i:i+3], ";")
			if code == 38 {
				s.fg = full
			} else if n, err := strconv.Atoi(parts[i+2]); err == nil && n <= 255 {
				setBG(full, indexedColor(n), false)
			}
			i += 2
		}
	}
}
