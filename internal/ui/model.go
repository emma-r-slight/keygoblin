package ui

import (
	"context"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"keygoblin/internal/resolver"
	"keygoblin/internal/state"
)

type Resolver interface {
	Resolve(ctx context.Context, transcript string) (resolver.Result, error)
}

type Transcriber interface {
	Listen(ctx context.Context) (string, error)
}

type Options struct {
	Resolver       Resolver
	Transcriber    Transcriber
	Store          *state.Store
	DisplayTimeout time.Duration
	AutoClose      bool
}

type status string

const (
	statusIntro         status = "Intro"
	statusReady         status = "Ready"
	statusRecording     status = "Recording"
	statusThinking      status = "Thinking"
	statusResult        status = "Result"
	statusClarification status = "Clarification"
	statusError         status = "Error"
	statusTextInput     status = "Text query"
)

type Model struct {
	resolver       Resolver
	transcriber    Transcriber
	store          *state.Store
	displayTimeout time.Duration
	autoClose      bool
	pinned         bool
	status         status
	result         resolver.Result
	message        string
	input          textinput.Model
	introFrame     int
	width          int
	height         int
}

type transcriptMsg struct {
	transcript string
	err        error
}

type resolvedMsg struct {
	result resolver.Result
	err    error
}

type clearMsg struct{}

type introPage struct {
	art     string
	message string
}

var introPages = []introPage{
	{
		art: `  ,      ,
 /(.-""-.)\
 |\  oo  /|
  \  --  /
   '.__.'`,
		message: "I find the Vim keys for what you want to do.",
	},
	{
		art: `  ,      ,
 /(.-""-.)\
 |\  OO  /|
  \  --  /
   '.__.'`,
		message: "Press Space or r to speak. Press / to type instead.",
	},
	{
		art: `  ,      ,
 /(.-""-.)\
 |\  ^^  /|
  \  ==  /
   '.__.'`,
		message: "Press a to repeat the last answer. Press p to pin the popup.",
	},
	{
		art: `  ,      ,
 /(.-""-.)\
 |\  oo  /|
  \  \/  /
   '.__.'`,
		message: "Ready. Press n to start.",
	},
}

func New(options Options) Model {
	input := textinput.New()
	input.Placeholder = "type a Neovim task, e.g. delete inside quotes"
	input.CharLimit = 200
	input.Width = 48

	timeout := options.DisplayTimeout
	if timeout <= 0 {
		timeout = 7 * time.Second
	}
	startStatus := statusIntro
	startMessage := "waking the key goblin..."
	if options.Store != nil && options.Store.IntroSeen() {
		startStatus = statusReady
		startMessage = "Ready. Press Space/r to listen, / to type, p to pin."
	}
	return Model{
		resolver:       options.Resolver,
		transcriber:    options.Transcriber,
		store:          options.Store,
		displayTimeout: timeout,
		autoClose:      options.AutoClose,
		status:         startStatus,
		message:        startMessage,
		introFrame:     0,
		input:          input,
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		if msg.Width > 10 {
			m.input.Width = msg.Width - 8
		}
		return m, nil
	case tea.KeyMsg:
		if m.status == statusIntro {
			switch msg.String() {
			case "ctrl+c", "q", "esc":
				return m, tea.Quit
			case " ", "enter", "n", "right":
				return m.advanceIntro(), nil
			}
			return m, nil
		}

		if m.status == statusTextInput {
			switch msg.String() {
			case "esc":
				m.status = statusReady
				m.input.Blur()
				m.input.SetValue("")
				return m, nil
			case "enter":
				query := strings.TrimSpace(m.input.Value())
				m.input.Blur()
				m.input.SetValue("")
				if query == "" {
					m.status = statusReady
					return m, nil
				}
				m.status = statusThinking
				m.message = "Finding command..."
				return m, resolveCmd(m.resolver, query)
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}

		switch msg.String() {
		case "ctrl+c", "q", "esc":
			return m, tea.Quit
		case "/", "t":
			m.status = statusTextInput
			m.input.Focus()
			m.message = "Type a Neovim task and press Enter."
			return m, textinput.Blink
		case " ", "r":
			m.status = statusRecording
			m.message = "Listening..."
			return m, listenCmd(m.transcriber)
		case "p":
			m.pinned = !m.pinned
			if m.pinned {
				m.message = "Pinned. Results will stay open."
			} else {
				m.message = "Unpinned. Results will auto-close."
			}
			return m, nil
		case "a":
			m.status = statusThinking
			m.message = "Repeating last command..."
			return m, resolveCmd(m.resolver, "repeat")
		}
	case transcriptMsg:
		if msg.err != nil {
			m.status = statusError
			m.message = msg.err.Error()
			return m, clearAfter(m.displayTimeout)
		}
		m.status = statusThinking
		m.message = "Finding command..."
		return m, resolveCmd(m.resolver, msg.transcript)
	case resolvedMsg:
		if msg.err != nil {
			m.status = statusError
			m.message = msg.err.Error()
			return m, clearAfter(m.displayTimeout)
		}
		if msg.result.Type == "close" {
			return m, tea.Quit
		}
		if msg.result.Type == "clear" {
			m.status = statusReady
			m.message = "Ready."
			return m, nil
		}
		m.result = msg.result
		if msg.result.Type == "clarification" {
			m.status = statusClarification
		} else if msg.result.Type == "unknown" {
			m.status = statusError
		} else {
			m.status = statusResult
		}
		return m, afterResult(m.displayTimeout, m.autoClose && !m.pinned)
	case clearMsg:
		m.status = statusReady
		m.message = "Ready. Press Space/r to listen, / to type, p to pin."
		m.result = resolver.Result{}
		return m, nil
	}
	return m, nil
}

func (m Model) advanceIntro() Model {
	m.introFrame++
	if m.introFrame < len(introPages) {
		return m
	}
	m.status = statusReady
	m.message = "Ready. Press Space/r to listen, / to type, p to pin."
	if m.store != nil {
		_ = m.store.MarkIntroSeen()
	}
	return m
}

func (m Model) View() string {
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("14"))
	statusStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("11"))
	keyStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("10"))
	errorStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
	box := lipgloss.NewStyle().Padding(1, 2).Width(max(40, m.width-4))

	var b strings.Builder
	b.WriteString(titleStyle.Render("Keygoblin"))
	b.WriteString("\n")
	b.WriteString(statusStyle.Render(string(m.status)))
	b.WriteString("\n\n")

	switch m.status {
	case statusIntro:
		b.WriteString(renderIntro(m))
	case statusTextInput:
		b.WriteString(m.message)
		b.WriteString("\n\n")
		b.WriteString(m.input.View())
	case statusResult, statusClarification:
		b.WriteString(renderResult(m.result, keyStyle))
	case statusError:
		if m.result.Display != "" {
			b.WriteString(errorStyle.Render(m.result.Display))
		} else {
			b.WriteString(errorStyle.Render(m.message))
		}
	default:
		b.WriteString(m.message)
	}
	b.WriteString("\n\n")
	if m.status == statusIntro {
		b.WriteString("n next  Enter next  q close")
		return box.Render(b.String())
	}
	if m.autoClose && !m.pinned {
		b.WriteString("auto-close on  ")
	} else {
		b.WriteString("pinned  ")
	}
	b.WriteString("Space/r listen  / type  a repeat  p pin  q close")
	return box.Render(b.String())
}

func renderIntro(m Model) string {
	if m.introFrame < len(introPages) {
		page := introPages[m.introFrame]
		return page.art + "\n\n" + page.message
	}
	return "keygoblin is ready\n\nReady."
}

func renderResult(result resolver.Result, keyStyle lipgloss.Style) string {
	display := strings.TrimSpace(result.Display)
	if display == "" {
		display = result.Title
	}
	var b strings.Builder
	if display != "" {
		b.WriteString(display)
	}
	if result.Keys != "" && !strings.Contains(display, result.Keys) {
		if b.Len() > 0 {
			b.WriteString("\n")
		}
		b.WriteString(keyStyle.Render(result.Keys))
	}
	if result.Explanation != "" {
		b.WriteString("\n\n")
		b.WriteString(result.Explanation)
	}
	if result.Help != "" {
		b.WriteString("\n")
		b.WriteString(result.Help)
	}
	return b.String()
}

func listenCmd(transcriber Transcriber) tea.Cmd {
	return func() tea.Msg {
		if transcriber == nil {
			return transcriptMsg{err: errString("voice transcriber is not configured")}
		}
		transcript, err := transcriber.Listen(context.Background())
		return transcriptMsg{transcript: transcript, err: err}
	}
}

func resolveCmd(res Resolver, transcript string) tea.Cmd {
	return func() tea.Msg {
		if res == nil {
			return resolvedMsg{err: errString("resolver is not configured")}
		}
		result, err := res.Resolve(context.Background(), transcript)
		return resolvedMsg{result: result, err: err}
	}
}

func clearAfter(duration time.Duration) tea.Cmd {
	return tea.Tick(duration, func(time.Time) tea.Msg {
		return clearMsg{}
	})
}

func afterResult(duration time.Duration, quit bool) tea.Cmd {
	return tea.Tick(duration, func(time.Time) tea.Msg {
		if quit {
			return tea.Quit()
		}
		return clearMsg{}
	})
}

type errString string

func (e errString) Error() string { return string(e) }

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
