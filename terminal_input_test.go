package main

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

// Start in the selector with fixture data so the real keyboard decoder can
// run without starting a catalog scan.
type loadedSelector struct{ Model }

func (loadedSelector) Init() tea.Cmd { return nil }

func TestTerminalColorReplyInput(t *testing.T) {
	t.Setenv("TERM", "dumb")
	const body = "11;rgb:0000/0c0c/1f1f"
	const report = "\x1b]" + body + "\x1b\\"
	tests := []struct {
		name   string
		reads  []string
		search string
	}{
		{"background reply", []string{report}, ""},
		{"bell terminator", []string{"\x1b]11;rgb:A/0c/1f1\a"}, ""},
		{"split introducer and terminator", []string{"\x1b", "]1", "1;r", "gb:0000/0c", "0c/1f1f", "\x1b", "\\"}, ""},
		{"typing around a reply", []string{"v" + report + "pn"}, "vpn"},
		{"typing after split terminator", []string{report[:len(report)-2], "\x1b", "\\vpn"}, "vpn"},
		{"repeated replies", []string{report + report + "vpn" + report}, "vpn"},
		{"unframed color text", []string{body}, body},
		{"bracketed paste", []string{"\x1b[200~]" + body + "\\\x1b[201~"}, "]" + body + "\\"},
		{"ordinary Alt bracket", []string{"\x1b]vpn"}, "]vpn"},
		{"unrelated Escape", []string{"old", "\x1b", "vpn"}, "vpn"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := initialModel()
			m.mode, m.width, m.height = modeBrowse, 80, 24
			m.scripts = []Script{{Name: "vpn"}}
			m.filtered = m.scripts
			var reads []io.Reader
			for _, chunk := range tt.reads {
				reads = append(reads, strings.NewReader(chunk))
			}
			reads = append(reads, strings.NewReader("\x03"))
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			p := tea.NewProgram(loadedSelector{m}, tea.WithContext(ctx), tea.WithInput(io.MultiReader(reads...)),
				tea.WithOutput(io.Discard), tea.WithoutRenderer(), tea.WithoutSignalHandler())
			final, err := p.Run()
			if err != nil {
				t.Fatal(err)
			}
			got := final.(Model)
			wantMode := modeBrowse
			if tt.search != "" {
				wantMode = modeSearch
			}
			if got.mode != wantMode || got.query != tt.search || got.input.Value() != tt.search {
				t.Fatalf("mode=%v query=%q input=%q, want search %q", got.mode, got.query, got.input.Value(), tt.search)
			}
		})
	}
}

func TestColorReplyWhileCatalogLoads(t *testing.T) {
	t.Setenv("TERM", "dumb")
	var m tea.Model = initialModel()
	for _, key := range []tea.KeyMsg{
		{Type: tea.KeyRunes, Runes: []rune("v")},
		{Type: tea.KeyRunes, Runes: []rune{']'}, Alt: true},
		{Type: tea.KeyRunes, Runes: []rune("11;rgb:0000/0c0c/1f1f")},
		{Type: tea.KeyCtrlG},
		{Type: tea.KeyRunes, Runes: []rune("pn")},
	} {
		m, _ = m.Update(key)
	}
	m, _ = m.Update(loadedMsg{scripts: []Script{{Name: "vpn"}}})
	got := m.(Model)
	if got.mode != modeSearch || got.query != "vpn" || len(got.filtered) != 1 {
		t.Fatalf("queued typing produced mode=%v query=%q hits=%d", got.mode, got.query, len(got.filtered))
	}
}

func TestIncompleteColorReplyReleasesKeys(t *testing.T) {
	t.Setenv("TERM", "dumb")
	var m tea.Model = initialModel()
	m, _ = m.Update(loadedMsg{scripts: []Script{{Name: "vpn"}}})
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Alt: true, Runes: []rune{']'}})
	old := m.(Model).colorReply.version
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("11;r")})
	m, _ = m.Update(old)
	if m.(Model).mode != modeBrowse {
		t.Fatal("an expired timer released a newer partial reply")
	}
	current := m.(Model).colorReply.version
	m, _ = m.Update(current)
	m, _ = m.Update(current)
	if got := m.(Model).query; got != "]11;r" {
		t.Fatalf("incomplete input replayed as %q", got)
	}
	m, esc := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m, _ = m.Update(esc())
	if m.(Model).mode != modeBrowse {
		t.Fatal("standalone Escape did not cancel search")
	}
}
