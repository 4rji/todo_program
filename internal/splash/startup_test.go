package splash

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func startedAt(progress float64) Startup {
	star := deathStar()
	s := Startup{star: &star, base: darkness}
	start := time.Now()
	s.Resize(80, 40, start)
	s.Update(StartupTick(start.Add(time.Duration(progress * float64(duration)))))
	return s
}

func TestStartupDurationAndResize(t *testing.T) {
	star := deathStar()
	s := Startup{star: &star, base: darkness}
	start := time.Now()
	if s.Resize(80, 40, start) == nil {
		t.Fatal("first size did not start the animation")
	}
	if s.Resize(90, 45, start) != nil || !s.Active() || s.columns != 90 || s.rows != 45 {
		t.Fatal("resize should recenter without scheduling a second tick loop")
	}
	if s.Update(StartupTick(start.Add(duration-time.Nanosecond))) == nil || !s.Active() {
		t.Fatal("animation ended early")
	}
	if s.Update(StartupTick(start.Add(duration))) != nil || s.Active() {
		t.Fatal("animation did not finish")
	}
	if s.Behind("menu\n") != "menu\n" {
		t.Fatal("finished animation changed the view")
	}
	s = startedAt(0.5)
	if s.Resize(40, 10, start); s.Active() {
		t.Fatal("animation kept running in a terminal it does not fit")
	}
}

func TestBehindKeepsTextAndLayout(t *testing.T) {
	s := startedAt(0.5)
	const text = "a list of words 日本語 that stays readable over the star"
	row := "\x1b[1;38;2;1;2;3;48;2;10;5;21m" + text + strings.Repeat(" ", 80-ansi.StringWidth(text)) + "\x1b[0m"
	view := strings.TrimSuffix(strings.Repeat(row+"\n", 40), "\n")
	got := s.Behind(view)
	lines := strings.Split(got, "\n")
	if len(lines) != 40 {
		t.Fatalf("view has %d lines, want 40", len(lines))
	}
	for i, line := range lines {
		if !strings.HasPrefix(ansi.Strip(line), text+" ") || ansi.StringWidth(line) != 80 {
			t.Fatalf("line %d lost text or width: %q", i, ansi.Strip(line))
		}
	}
	if !strings.ContainsAny(got, "▪▫■") {
		t.Error("star is missing from the blank area")
	}
	if strings.Count(lines[20], "\x1b[48;2;") < 5 {
		t.Error("star does not show through behind the text")
	}
	if lines[0] != row || lines[39] != row {
		t.Error("rows outside the star changed")
	}
}

func TestBehindShortViewFillsOnlyToStar(t *testing.T) {
	lines := strings.Split(startedAt(0.5).Behind("menu\n"), "\n")
	if lines[0] != "menu" || len(lines) != 35 {
		t.Fatalf("got first line %q and %d lines, want menu and 35", lines[0], len(lines))
	}
	if strings.Contains(strings.Join(lines, ""), "\x1b[48;") {
		t.Error("painted a background over the terminal's own")
	}
	if strings.ContainsAny(startedAt(0).Behind("menu\n"), "▪▫■·─") {
		t.Error("star is visible before it fades in")
	}
}

func BenchmarkBehind(b *testing.B) {
	s := startedAt(0.5)
	view := strings.Repeat("\x1b[48;2;10;5;21m"+strings.Repeat("word  ", 13)+"\x1b[0m\n", 39)
	for b.Loop() {
		s.Behind(view)
	}
}

func TestSurfaceColors(t *testing.T) {
	if c := surfaceColor(43, 8); c != neonGreen {
		t.Errorf("superlaser is %v, want %v", c, neonGreen)
	}
	left, right := surfaceColor(4, 15), surfaceColor(60, 15)
	if left.g <= right.g || left.r >= right.r {
		t.Errorf("surface does not go from blue (%v) to magenta (%v)", left, right)
	}
	for _, bg := range []rgb{darkness, light} {
		if lit(bg, 4, 15, 0) != bg || isLight(lit(bg, 4, 15, 1)) == isLight(bg) && isLight(bg) {
			t.Errorf("star does not emerge with contrast from %v", bg)
		}
	}
}
