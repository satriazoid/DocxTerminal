package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
)

type screen int

const (
	screenMenu screen = iota
	screenList
	screenView
	screenAdd
	screenEditPick
	screenDelete
	screenConfirm
)

type editorDoneMsg struct{ err error }

var (
	cAccent = lipgloss.Color("81")
	cBorder = lipgloss.Color("240")
	cMuted  = lipgloss.Color("245")
	cText   = lipgloss.Color("252")
	cSelBg  = lipgloss.Color("236")
	cWarn   = lipgloss.Color("203")
	cOk     = lipgloss.Color("114")

	stTitle   = lipgloss.NewStyle().Bold(true).Foreground(cAccent)
	stMuted   = lipgloss.NewStyle().Foreground(cMuted)
	stDim     = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	stSel     = lipgloss.NewStyle().Foreground(cAccent).Background(cSelBg).Bold(true)
	stNorm    = lipgloss.NewStyle().Foreground(cText)
	stErr     = lipgloss.NewStyle().Foreground(cWarn).Bold(true)
	stOk      = lipgloss.NewStyle().Foreground(cOk)
	stHelp    = lipgloss.NewStyle().Foreground(cMuted)
	stSearch  = lipgloss.NewStyle().Foreground(cAccent).Bold(true)
	stContent = lipgloss.NewStyle().PaddingLeft(2)
	stBar     = lipgloss.NewStyle().Foreground(cText).Bold(true)
)

type tui struct {
	store       *Store
	screen      screen
	cursor      int
	menu        []string
	docs        []string
	viewName    string
	content     string
	status      string
	input       textinput.Model
	vp          viewport.Model
	w, h        int
	confirm     string
	pending     string
	searchMode  bool
	searchQuery string
}

func newTUI(s *Store) tui {
	ti := textinput.New()
	ti.Placeholder = "name (git, pnpm, ...)"
	ti.CharLimit = 64
	ti.Width = 40
	docs, _ := s.List()
	return tui{
		store: s,
		menu:  []string{"List", "Add", "Edit", "Delete", "Quit"},
		docs:  docs,
		input: ti,
		vp:    viewport.New(80, 20),
	}
}

func (m tui) Init() tea.Cmd { return nil }

func (m tui) refresh() tui {
	docs, err := m.store.List()
	if err != nil {
		m.status = err.Error()
		return m
	}
	m.docs = docs
	if m.cursor >= len(m.filteredDocs()) && m.cursor > 0 {
		m.cursor = len(m.filteredDocs()) - 1
	}
	if m.cursor < 0 {
		m.cursor = 0
	}
	return m
}

func (m tui) filteredDocs() []string {
	if m.searchQuery == "" {
		return m.docs
	}
	q := strings.ToLower(m.searchQuery)
	var result []string
	for _, d := range m.docs {
		if strings.Contains(strings.ToLower(d), q) {
			result = append(result, d)
		}
	}
	return result
}

func (m tui) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		inner := max(10, m.h-12)
		m.vp.Width = max(20, m.w-6)
		m.vp.Height = inner
		if m.content != "" {
			m.vp.SetContent(renderMarkdown(m.content, m.vp.Width))
		}
		return m, nil

	case editorDoneMsg:
		if msg.err != nil {
			m.status = msg.err.Error()
		} else {
			m.status = "saved"
			m = m.refresh()
			if m.viewName != "" {
				if body, err := m.store.Read(m.viewName); err == nil {
					m.content = body
					m.vp.SetContent(renderMarkdown(body, m.vp.Width))
					m.screen = screenView
				}
			}
		}
		return m, nil

	case tea.KeyMsg:
		if m.screen == screenAdd {
			return m.updateAdd(msg)
		}
		if m.screen == screenConfirm {
			return m.updateConfirm(msg)
		}
		if m.screen == screenView {
			return m.updateView(msg)
		}

		if m.searchMode {
			return m.updateSearch(msg)
		}

		if (m.screen == screenList || m.screen == screenEditPick || m.screen == screenDelete) && msg.String() == "/" {
			m.searchMode = true
			m.searchQuery = ""
			m.cursor = 0
			return m, nil
		}

		switch msg.String() {
		case "1", "2", "3", "4", "5":
			if m.screen == screenMenu {
				n := int(msg.String()[0] - '1')
				if n < len(m.menu) {
					m.cursor = n
					return m.enter()
				}
			}
		case "ctrl+c":
			return m, tea.Quit
		case "q", "esc":
			if m.screen == screenMenu {
				return m, tea.Quit
			}
			if m.searchQuery != "" && (m.screen == screenList || m.screen == screenEditPick || m.screen == screenDelete) {
				m.searchQuery = ""
				m.cursor = 0
				return m, nil
			}
			m.screen = screenMenu
			m.cursor = 0
			m.status = ""
			return m, nil
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			m.cursor++
			lim := m.listLen() - 1
			if m.cursor > lim {
				m.cursor = lim
			}
			if m.cursor < 0 {
				m.cursor = 0
			}
		case "enter":
			return m.enter()
		}
	}
	return m, nil
}

func (m tui) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.searchMode = false
		m.searchQuery = ""
		m.cursor = 0
		return m, nil
	case "enter":
		m.searchMode = false
		return m, nil
	case "backspace":
		if len(m.searchQuery) > 0 {
			m.searchQuery = m.searchQuery[:len(m.searchQuery)-1]
			m.cursor = 0
		}
		return m, nil
	default:
		s := msg.String()
		if len(s) == 1 && s[0] >= 32 && s[0] <= 126 {
			m.searchQuery += s
			m.cursor = 0
		}
		return m, nil
	}
}

func (m tui) listLen() int {
	switch m.screen {
	case screenMenu:
		return len(m.menu)
	case screenList, screenEditPick, screenDelete:
		return len(m.filteredDocs())
	}
	return 1
}

func (m tui) enter() (tea.Model, tea.Cmd) {
	switch m.screen {
	case screenMenu:
		switch m.cursor {
		case 0:
			m = m.refresh()
			m.screen = screenList
			m.cursor = 0
			m.status = ""
		case 1:
			m.screen = screenAdd
			m.input.SetValue("")
			m.input.Focus()
			m.status = ""
			return m, textinput.Blink
		case 2:
			m = m.refresh()
			m.screen = screenEditPick
			m.cursor = 0
			m.status = ""
		case 3:
			m = m.refresh()
			m.screen = screenDelete
			m.cursor = 0
			m.status = ""
		case 4:
			return m, tea.Quit
		}
	case screenList:
		filtered := m.filteredDocs()
		if len(filtered) == 0 {
			m.status = "empty"
			return m, nil
		}
		name := filtered[m.clamp(filtered)]
		body, err := m.store.Read(name)
		if err != nil {
			m.status = err.Error()
			return m, nil
		}
		m.viewName = name
		m.content = body
		m.vp.SetContent(renderMarkdown(body, m.vp.Width))
		m.vp.GotoTop()
		m.screen = screenView
	case screenEditPick:
		filtered := m.filteredDocs()
		if len(filtered) == 0 {
			m.status = "empty"
			return m, nil
		}
		return m.openEditor(filtered[m.clamp(filtered)])
	case screenDelete:
		filtered := m.filteredDocs()
		if len(filtered) == 0 {
			m.status = "empty"
			return m, nil
		}
		m.pending = filtered[m.clamp(filtered)]
		m.confirm = "delete " + m.pending + "?"
		m.screen = screenConfirm
	}
	return m, nil
}

func (m tui) clamp(items []string) int {
	if m.cursor < 0 {
		return 0
	}
	if m.cursor >= len(items) {
		return len(items) - 1
	}
	return m.cursor
}

func (m tui) openEditor(name string) (tea.Model, tea.Cmd) {
	p, err := m.store.FilePath(name)
	if err != nil {
		m.status = err.Error()
		return m, nil
	}
	m.viewName = name
	cmd := editorCmd(p)
	return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
		return editorDoneMsg{err: err}
	})
}

func (m tui) updateAdd(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenMenu
		m.input.Blur()
		return m, nil
	case "enter":
		name := strings.TrimSpace(m.input.Value())
		if name == "" {
			m.status = "name required"
			return m, nil
		}
		if err := m.store.Create(name); err != nil {
			m.status = err.Error()
			return m, nil
		}
		m.input.Blur()
		return m.openEditor(name)
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m tui) updateConfirm(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y", "Y", "enter":
		if err := m.store.Delete(m.pending); err != nil {
			m.status = err.Error()
		} else {
			m.status = "deleted " + m.pending
		}
		m.pending = ""
		m = m.refresh()
		m.screen = screenDelete
		return m, nil
	case "n", "N", "esc", "q":
		m.pending = ""
		m.screen = screenDelete
		m.status = "cancelled"
		return m, nil
	}
	return m, nil
}

func renderMarkdown(src string, width int) string {
	if width < 20 {
		width = 20
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return src
	}
	out, err := r.Render(src)
	if err != nil {
		return src
	}
	return out
}

func (m tui) updateView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc":
		m.screen = screenList
		return m, nil
	case "e":
		return m.openEditor(m.viewName)
	case "ctrl+c":
		return m, tea.Quit
	}
	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}

func (m tui) View() string {
	if m.w == 0 {
		return "loading..."
	}
	header := m.header()
	body := ""
	switch m.screen {
	case screenMenu:
		body = m.renderChoices(m.menu)
	case screenList:
		body = m.listView("list")
	case screenEditPick:
		body = m.listView("edit — pick")
	case screenDelete:
		body = m.listView("delete — pick")
	case screenAdd:
		body = stMuted.Render("add") + "\n\n" + m.input.View()
	case screenView:
		body = stMuted.Render(m.viewName+".md") + "\n" + m.vp.View()
	case screenConfirm:
		body = stErr.Render(m.confirm) + "\n\n" + stMuted.Render("y confirm · n cancel")
	}

	status := m.status
	if status == "" {
		status = " "
	}

	content := stContent.Render(header + "\n\n" + body)
	footer := stOk.Render(status) + "\n" + stHelp.Render(m.help())
	return m.fill(content, 2, footer)
}

func (m tui) fill(content string, reserved int, footer string) string {
	used := strings.Count(content, "\n") + reserved
	if m.h > 0 && used < m.h {
		content += strings.Repeat("\n", m.h-used)
	}
	return content + "\n" + footer
}

func (m tui) renderChoices(items []string) string {
	var b strings.Builder
	for i, it := range items {
		cur := "  "
		style := stNorm
		if i == m.cursor {
			cur = "▸ "
			style = stSel
		}
		b.WriteString(style.Render(cur+it) + "\n")
	}
	return b.String()
}

const logo = `
 ▄▄▄▄· ▪  ▄▄▄▄▄▄▄▄▄· ▄▄▄▄· ▄ •▄ ▪   ▄▄· ▄▄▄▄▄▄▄▄
 ▀▄▄▌▪██ •██• ▀▄▄▄·▐█ ▀█▪█▌▄▌▪██ ▪ ██• ██• ██
 ▐▀▀▄▐█ ▌█▌▐█·▄▀▀▀█▄█▀▀▀ ▀▐▀▀▄ ▐█· ▐█·▐█▌▐▌▐█·
 ▐█•█▌▐█▌▐▌▐█▄▄▐█•█▌▐█•█▌▐█•█▌▐█▌▐█•█▌▐█▄▄▐█▌
.▀  ▀ ▀▀▀ ▀▀▀ .▀  ▀.▀  ▀.▀  ▀ ▀▀▀ ▀  ▀ ▀▀▀`

func (m tui) header() string {
	brand := stTitle.Render("dt") + stBar.Render(" · ") +
		stTitle.Render("DocxTerminal")
	sub := stDim.Render("markdown cheat sheets  ·  " + shortDir(m.store.Dir) + "  ·  v" + appVersion)
	if m.w >= 50 {
		return stTitle.Render(logo) + "\n" + brand + "\n" + sub
	}
	return brand + "\n" + sub
}

func shortDir(dir string) string {
	home, err := os.UserHomeDir()
	if err == nil {
		if rel, err := filepath.Rel(home, dir); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.Join("~", rel)
		}
	}
	return dir
}

func (m tui) listView(title string) string {
	if m.searchMode || m.searchQuery != "" {
		title += " " + stSearch.Render("/"+m.searchQuery)
		if m.searchMode {
			title += stMuted.Render("▍")
		}
	}
	docs := m.filteredDocs()
	head := stDim.Render(fmt.Sprintf("%-2s%-24s %6s", "", "name", "size"))
	rows := []string{stMuted.Render(title), head}
	if len(docs) == 0 {
		msg := "(no documents)"
		if m.searchQuery != "" {
			msg = "(no match for \"" + m.searchQuery + "\")"
		}
		rows = append(rows, stMuted.Render(msg))
		return strings.Join(rows, "\n")
	}
	for i, name := range docs {
		cur, style := "  ", stNorm
		if i == m.cursor {
			cur, style = "▸ ", stSel
		}
		size := ""
		if in, err := m.store.Info(name); err == nil {
			size = humanSize(in.Size)
		}
		rows = append(rows, style.Render(fmt.Sprintf("%s%-24s %6s", cur, name, size)))
	}
	return strings.Join(rows, "\n")
}

func (m tui) help() string {
	switch m.screen {
	case screenMenu:
		return "1-5 select · j/k move · q quit"
	case screenList:
		if m.searchMode {
			return "type to filter · enter done · esc cancel"
		}
		return "/ search · j/k move · enter view · q back"
	case screenView:
		return "rendered markdown · e edit · j/k scroll · q back"
	case screenAdd:
		return "enter create+edit · esc back"
	case screenEditPick:
		if m.searchMode {
			return "type to filter · enter done · esc cancel"
		}
		return "/ search · j/k move · enter edit · q back"
	case screenDelete:
		if m.searchMode {
			return "type to filter · enter done · esc cancel"
		}
		return "/ search · j/k move · enter delete · q back"
	case screenConfirm:
		return "y / n"
	}
	return ""
}

func runTUI(s *Store) error {
	p := tea.NewProgram(newTUI(s), tea.WithAltScreen())
	_, err := p.Run()
	return err
}
