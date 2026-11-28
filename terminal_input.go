package main

import (
	"regexp"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const backgroundPrefix = "\x1b]11;rgb:"

var (
	colorReplyEnd    = regexp.MustCompile(`^(?:[[:xdigit:]]{1,4}/){2}[[:xdigit:]]{1,4}(?:\x07|\x1b\\)`)
	colorReplyPrefix = regexp.MustCompile(`^(?:[[:xdigit:]]{1,4}/){0,2}[[:xdigit:]]{0,4}$`)
)

type colorReplyTimeout uint64

// Bubble Tea v1 decodes an OSC 11 reply as several keys. Hold a possible
// reply until its terminator arrives, then forward any surrounding typing.
type backgroundReply struct {
	raw     string
	keys    []tea.KeyMsg
	version colorReplyTimeout
}

func startsColorReply(k tea.KeyMsg) bool {
	return !k.Paste && (k.Type == tea.KeyEsc && !k.Alt ||
		k.Type == tea.KeyRunes && k.Alt && len(k.Runes) == 1 && k.Runes[0] == ']')
}

func replyKeyBytes(k tea.KeyMsg) string {
	if k.Paste {
		return ""
	}
	var part string
	switch k.Type {
	case tea.KeyRunes:
		part = string(k.Runes)
	case tea.KeyEsc, tea.KeyCtrlG:
		part = string(rune(k.Type))
	default:
		return ""
	}
	if k.Alt {
		return "\x1b" + part
	}
	return part
}

func (r *backgroundReply) release() []tea.KeyMsg {
	keys := r.keys
	r.keys = nil
	r.raw = ""
	return keys
}

func (r *backgroundReply) hold(raw string, k tea.KeyMsg) tea.Cmd {
	r.raw = raw
	r.keys = append(r.keys, k)
	r.version++
	version := r.version
	delay := 500 * time.Millisecond
	if raw == "\x1b" {
		// Give a split introducer one short interval to follow a lone Escape.
		delay = 35 * time.Millisecond
	}
	return tea.Tick(delay, func(time.Time) tea.Msg { return version })
}

func (r *backgroundReply) filter(k tea.KeyMsg) ([]tea.KeyMsg, tea.Cmd) {
	if part := replyKeyBytes(k); part != "" {
		raw := r.raw + part
		if strings.HasPrefix(backgroundPrefix, raw) {
			return nil, r.hold(raw, k)
		}
		if body, ok := strings.CutPrefix(raw, backgroundPrefix); ok {
			if end := colorReplyEnd.FindStringIndex(body); end != nil {
				r.release()
				if tail := body[end[1]:]; tail != "" {
					// A split ESC \ terminator can put the backslash and the
					// user's following text in the same plain rune event.
					return []tea.KeyMsg{{Type: tea.KeyRunes, Runes: []rune(tail)}}, nil
				}
				return nil, nil
			}
			if colorReplyPrefix.MatchString(strings.TrimSuffix(body, "\x1b")) {
				return nil, r.hold(raw, k)
			}
		}
	}

	keys := r.release()
	if startsColorReply(k) {
		return keys, r.hold(replyKeyBytes(k), k)
	}
	return append(keys, k), nil
}
