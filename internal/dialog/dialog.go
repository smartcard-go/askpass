// Package dialog implements the native MyGo askpass dialog view and prompt
// parser. It is compatible with OpenSSH's SSH_ASKPASS contract:
//   - SSH_ASKPASS_PROMPT unset/empty: masked secret input
//   - SSH_ASKPASS_PROMPT="confirm":   yes/no confirmation
//   - SSH_ASKPASS_PROMPT="none":      informational notice (OK only)
package dialog

import (
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Mode represents the OpenSSH SSH_ASKPASS_PROMPT mode.
type Mode string

const (
	ModeSecret  Mode = ""
	ModeConfirm Mode = "confirm"
	ModeNone    Mode = "none"
)

// ParseMode normalizes SSH_ASKPASS_PROMPT into a Mode.
func ParseMode(raw string) Mode {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "confirm":
		return ModeConfirm
	case "none":
		return ModeNone
	default:
		return ModeSecret
	}
}

// Options configures the askpass dialog.
type Options struct {
	Title       string
	RawPrompt   string
	Mode        Mode
	Placeholder string
	OnSubmit    func(value string)
	OnCancel    func()
}

// ParsedPrompt splits a raw multi-line askpass message (such as the
// Error / Description / Label text emitted by piv-ssh-agent) into styled parts.
type ParsedPrompt struct {
	Error       string
	Description string
	Label       string
}

// ParsePrompt parses raw askpass text into optional error, description, and label.
func ParsePrompt(raw string, mode Mode) ParsedPrompt {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	var lines []string
	for _, line := range strings.Split(raw, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			lines = append(lines, t)
		}
	}
	if len(lines) == 0 {
		switch mode {
		case ModeConfirm:
			return ParsedPrompt{Description: "Confirm this action?"}
		case ModeNone:
			return ParsedPrompt{Description: "Authentication notice."}
		default:
			return ParsedPrompt{Description: "Authentication required.", Label: "Passphrase:"}
		}
	}

	var p ParsedPrompt
	if len(lines) >= 2 && looksLikeError(lines[0]) {
		p.Error = lines[0]
		lines = lines[1:]
	}
	if mode == ModeSecret && len(lines) >= 2 && strings.HasSuffix(lines[len(lines)-1], ":") && len(lines[len(lines)-1]) <= 32 {
		p.Label = lines[len(lines)-1]
		lines = lines[:len(lines)-1]
	}
	p.Description = strings.Join(lines, "\n")
	if mode == ModeSecret && p.Label == "" {
		p.Label = "Passphrase:"
	}
	return p
}

func looksLikeError(line string) bool {
	l := strings.ToLower(line)
	for _, kw := range []string{"wrong", "incorrect", "invalid", "failed", "error", "blocked", "denied", "tries left", "try left"} {
		if strings.Contains(l, kw) {
			return true
		}
	}
	return false
}

// State holds the outcome of a single dialog invocation (safe for concurrent access).
type State struct {
	mu       sync.Mutex
	done     bool
	accepted bool
	value    string
}

// Result returns (value, accepted).
func (st *State) Result() (string, bool) {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.value, st.accepted
}

// Clear wipes the stored secret.
func (st *State) Clear() {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.value = ""
	st.accepted = false
	st.done = true
}

func (st *State) accept(v string) bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.done {
		return false
	}
	st.done = true
	st.accepted = true
	st.value = v
	return true
}

func (st *State) cancel() bool {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.done {
		return false
	}
	st.done = true
	st.accepted = false
	st.value = ""
	return true
}

var (
	rootStyle = s.Of(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Background(s.Palette.Background),
		s.Padding(20),
		s.Gap(12),
	)
	headerRowStyle = s.Of(
		s.Align(s.Center),
		s.Gap(8),
	)
	titleStyle = s.Of(
		s.FontSize(16),
		s.FontWeight(s.Bold),
		s.TextColor(s.Palette.Text),
	)
	errorBoxStyle = s.Of(
		s.Width(s.Fill),
		s.Padding(8, 12),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Danger),
		s.TextColor(s.Palette.Danger),
		s.FontSize(13),
	)
	descStyle = s.Of(
		s.Width(s.Fill),
		s.FontSize(13),
		s.TextColor(s.Palette.TextMuted),
	)
	labelStyle = s.Of(
		s.FontSize(12),
		s.FontWeight(s.Semibold),
		s.TextColor(s.Palette.Text),
	)
	inputStyle = s.Of(
		s.Width(s.Fill),
	)
	footerStyle = s.Of(
		s.Width(s.Fill),
		s.Justify(s.End),
		s.Align(s.Center),
		s.Gap(8),
	)
	spacerStyle = s.Of(
		s.Grow(1),
	)
)

// NewView builds the MyGo view function and returns its outcome State.
func NewView(opts Options) (func(), *State) {
	st := &State{}
	parsed := ParsePrompt(opts.RawPrompt, opts.Mode)
	title := strings.TrimSpace(opts.Title)
	if title == "" {
		switch opts.Mode {
		case ModeConfirm:
			title = "Confirm Action"
		case ModeNone:
			title = "Notice"
		default:
			title = "Authentication Required"
		}
	}
	placeholder := opts.Placeholder
	if placeholder == "" {
		placeholder = "Enter PIN or passphrase"
	}

	view := func() {
		secret := ui.NewSignal("")
		show := ui.NewSignal(false)

		doCancel := func() {
			secret.Set("")
			if st.cancel() && opts.OnCancel != nil {
				opts.OnCancel()
			}
		}
		doSubmit := func() {
			switch opts.Mode {
			case ModeConfirm:
				if st.accept("yes") && opts.OnSubmit != nil {
					opts.OnSubmit("yes")
				}
			case ModeNone:
				if st.accept("") && opts.OnSubmit != nil {
					opts.OnSubmit("")
				}
			default:
				val := secret.Peek()
				secret.Set("")
				if st.accept(val) && opts.OnSubmit != nil {
					opts.OnSubmit(val)
				}
			}
		}

		ui.Shortcut(0, ui.KeyEscape, doCancel)
		if opts.Mode != ModeSecret {
			ui.Shortcut(0, ui.KeyEnter, doSubmit)
		}

		ui.Column().Style(rootStyle).Children(func() {
			ui.Row().Style(headerRowStyle).Children(func() {
				ui.Badge("smartcard-askpass")
				ui.Text(title).Style(titleStyle)
			})

			if parsed.Error != "" {
				ui.Text(parsed.Error).Style(errorBoxStyle)
			}

			ui.Text(parsed.Description).Style(descStyle)

			if opts.Mode == ModeSecret {
				ui.Column().Style(s.Of(s.Width(s.Fill), s.Gap(6))).Children(func() {
					ui.Text(parsed.Label).Style(labelStyle)
					ui.TextInput(secret).
						Password(func() bool { return !show.Get() }).
						Placeholder(placeholder).
						Autocorrect(false).
						OnSubmit(doSubmit).
						Style(inputStyle).
						AutoFocus()
					ui.Checkbox(show, "Show input")
				})
			}

			ui.Column().Style(spacerStyle)

			ui.Row().Style(footerStyle).Children(func() {
				switch opts.Mode {
				case ModeNone:
					ui.PrimaryButton("OK").OnClick(doSubmit).AutoFocus()
				case ModeConfirm:
					ui.Button("Cancel").OnClick(doCancel)
					ui.PrimaryButton("Confirm").OnClick(doSubmit).AutoFocus()
				default:
					ui.Button("Cancel").OnClick(doCancel)
					ui.PrimaryButton("Unlock").OnClick(doSubmit)
				}
			})
		})
	}
	return view, st
}
