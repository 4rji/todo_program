package splash

import (
	"fmt"
	"io"
	"math"
	"os"
	"sync"

	"github.com/muesli/termenv"
)

type rgb struct{ r, g, b int }

var (
	darkness  = rgb{10, 5, 21}     // The menu's base background (#0a0515); light themes tint toward it.
	highlight = rgb{218, 225, 230} // The Death Star's brightest surface color.

	backgroundOnce sync.Once
	background     = darkness
)

// terminalBackground asks the terminal for its default background once.
// Terminals that do not answer get termenv's fallback: the COLORFGBG hint, or
// black. Query before Bubble Tea starts so the two readers do not compete.
// The terminal can still deliver its color reply after the query returns.
func terminalBackground() rgb {
	backgroundOnce.Do(func() {
		if color := termenv.NewOutput(os.Stdout).BackgroundColor(); color != nil {
			c := termenv.ConvertToRGB(color)
			background = rgb{int(c.R*255 + 0.5), int(c.G*255 + 0.5), int(c.B*255 + 0.5)}
		}
	})
	return background
}

func mix(from, to rgb, amount float64) rgb {
	return rgb{
		from.r + int(float64(to.r-from.r)*amount),
		from.g + int(float64(to.g-from.g)*amount),
		from.b + int(float64(to.b-from.b)*amount),
	}
}

// tint moves bg toward the Death Star's highlight by level (0 to 1). Light
// backgrounds tint toward darkness instead, so the star stays visible on them.
// Levels are quantized so neighboring cells can share color sequences.
func tint(bg rgb, level float64) rgb {
	target := highlight
	if isLight(bg) {
		target = darkness
	}
	return blend(bg, target, level)
}

func isLight(c rgb) bool { return 2126*c.r+7152*c.g+722*c.b > 10000*128 }

func blend(from, to rgb, level float64) rgb {
	return mix(from, to, math.Round(max(0, min(1, level))*shades)/shades)
}

// The menu's neon palette (see styles.go), used behind the view.
var (
	neonBlue    = rgb{0, 136, 255}
	neonMagenta = rgb{204, 0, 255}
	neonGreen   = rgb{0, 255, 170}
)

// surfaceColor is the Death Star's own color at a cell: a diagonal blue to
// magenta gradient with a green superlaser. The gradient has few steps so
// neighboring cells can share color sequences.
func surfaceColor(x, y int) rgb {
	const steps = 12
	nx := (float64(x) + 0.5 - width/2) / (width / 2.0)
	ny := (float64(y) + 0.5 - height/2) / (height / 2.0)
	if math.Hypot(dishPosition(nx, ny)) < 1.12 {
		return neonGreen
	}
	across := max(0, min(1, 0.5+0.4*nx+0.25*ny))
	return mix(neonBlue, neonMagenta, math.Round(across*steps)/steps)
}

// lit moves bg toward the surface color at a cell. Light backgrounds use a
// darker version of the color, so the star stays visible on them.
func lit(bg rgb, x, y int, level float64) rgb {
	color := surfaceColor(x, y)
	if isLight(bg) {
		color = mix(color, darkness, 0.45)
	}
	return blend(bg, color, level)
}

func writeForeground(out io.Writer, c rgb) {
	fmt.Fprintf(out, "\x1b[38;2;%d;%d;%dm", c.r, c.g, c.b)
}

// params returns the color as SGR parameters, to follow "38;" or "48;".
func (c rgb) params() string { return fmt.Sprintf("2;%d;%d;%d", c.r, c.g, c.b) }

// indexedColor approximates a 256-color palette entry.
func indexedColor(n int) rgb {
	if n < 16 {
		return [...]rgb{
			{0, 0, 0}, {128, 0, 0}, {0, 128, 0}, {128, 128, 0},
			{0, 0, 128}, {128, 0, 128}, {0, 128, 128}, {192, 192, 192},
			{128, 128, 128}, {255, 0, 0}, {0, 255, 0}, {255, 255, 0},
			{0, 0, 255}, {255, 0, 255}, {0, 255, 255}, {255, 255, 255},
		}[n]
	}
	if n >= 232 {
		gray := 8 + (n-232)*10
		return rgb{gray, gray, gray}
	}
	levels := [...]int{0, 95, 135, 175, 215, 255}
	n -= 16
	return rgb{levels[n/36], levels[n/6%6], levels[n%6]}
}
