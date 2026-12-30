package splash

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type StartupTick time.Time

// Startup animates the Death Star behind the first moments of a Bubble Tea
// view. It never delays the program: the view stays visible and interactive
// throughout. Its zero value leaves views unchanged.
type Startup struct {
	star          *artwork
	base          rgb
	started       time.Time
	progress      float64
	columns, rows int
}

// NewStartup may ask the terminal for its background color, so call it before
// the Bubble Tea program starts reading input.
func NewStartup() Startup {
	if !canAnimate() {
		return Startup{}
	}
	star := deathStar()
	return Startup{star: &star, base: terminalBackground()}
}

func (s Startup) Active() bool { return s.star != nil }

// Resize records the terminal size. The first call starts the animation; later
// ones recenter it, or end it if the star no longer fits.
func (s *Startup) Resize(columns, rows int, now time.Time) tea.Cmd {
	if !s.Active() {
		return nil
	}
	if !fits(columns, rows) {
		s.star = nil
		return nil
	}
	s.columns, s.rows = columns, rows
	if !s.started.IsZero() {
		return nil
	}
	s.started = now
	return startupTick()
}

func (s *Startup) Update(tick StartupTick) tea.Cmd {
	if !s.Active() || s.started.IsZero() {
		return nil
	}
	s.progress = min(1, float64(time.Time(tick).Sub(s.started))/float64(duration))
	if s.progress >= 1 {
		s.star = nil
		return nil
	}
	return startupTick()
}

func startupTick() tea.Cmd {
	return tea.Tick(time.Second/fps, func(t time.Time) tea.Msg { return StartupTick(t) })
}
