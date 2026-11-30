package main

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const banner = "g0ofycat"

var (
	brandStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#7D56F4")).Bold(true)
	headingStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B9C")).Bold(true)
	bodyStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#CDD6F4"))
	mutedStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#6C7086"))
	accentStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#5FD7A5"))
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#F9E2AF")).Bold(true)
	linkStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#89B4FA")).Underline(true)
)

type screen int

const (
	home screen = iota
	about
	work
	contact
)

type model struct {
	width, height int
	current       screen
	selected      int
	detail        bool
	user          string
}

func newModel(w, h int, user string) model {
	if w < 40 {
		w = 40
	}
	if h < 12 {
		h = 12
	}
	return model{width: w, height: h, user: user}
}

func (m model) Init() tea.Cmd {
	return func() tea.Msg {
		return tea.WindowSizeMsg{Width: m.width, Height: m.height}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.width < 40 {
			m.width = 40
		}
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "esc":
			switch {
			case m.detail:
				m.detail = false
			case m.current != home:
				m.current = home
			default:
				return m, tea.Quit
			}
		case "right", "l", "tab":
			m.current = (m.current + 1) % 4
			m.detail = false
		case "left", "h", "shift+tab":
			m.current = (m.current + 3) % 4
			m.detail = false
		case "1":
			m.current, m.detail = home, false
		case "2":
			m.current, m.detail = about, false
		case "3":
			m.current, m.detail = work, false
		case "4":
			m.current, m.detail = contact, false
		case "down", "j":
			if m.current == work && !m.detail && m.selected < len(projects)-1 {
				m.selected++
			}
		case "up", "k":
			if m.current == work && !m.detail && m.selected > 0 {
				m.selected--
			}
		case "enter":
			if m.current == work {
				m.detail = !m.detail
			}
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}

func (m model) render() string {
	var b strings.Builder
	b.WriteString(m.tabs())
	b.WriteString("\n\n")
	switch m.current {
	case home:
		b.WriteString(m.renderHome())
	case about:
		b.WriteString(m.renderAbout())
	case work:
		b.WriteString(m.renderWork())
	case contact:
		b.WriteString(m.renderContact())
	}
	b.WriteString("\n\n")
	b.WriteString(mutedStyle.Render("←/→ or 1-4 sections   ↑/↓ select   ↵ details   esc back   q quit"))
	return b.String()
}

func (m model) tabs() string {
	labels := []string{"home", "about", "work", "contact"}
	parts := make([]string, len(labels))
	for i, label := range labels {
		tab := fmt.Sprintf("[%d] %s", i+1, label)
		if screen(i) == m.current {
			parts[i] = selectedStyle.Render(tab)
		} else {
			parts[i] = mutedStyle.Render(tab)
		}
	}
	return strings.Join(parts, "  ")
}

func (m model) renderHome() string {
	var b strings.Builder
	b.WriteString(brandStyle.Render(banner))
	b.WriteString("\n")
	b.WriteString(headingStyle.Render("recreational programmer & stem major"))
	b.WriteString("\n\n")
	b.WriteString(bodyStyle.Render(m.wrap(bio)))
	b.WriteString("\n\n")
	b.WriteString(mutedStyle.Render("connected as " + m.user + "  ·  " + siteURL))
	return b.String()
}

func (m model) renderAbout() string {
	var b strings.Builder
	b.WriteString(headingStyle.Render("── about ──"))
	b.WriteString("\n\n")
	b.WriteString(bodyStyle.Render(m.wrap(bio)))
	b.WriteString("\n\n")
	b.WriteString(accentStyle.Render("main fields"))
	b.WriteString("\n")
	for _, f := range fields {
		b.WriteString(bodyStyle.Render("  • " + f))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(accentStyle.Render("programming languages"))
	b.WriteString("\n")
	b.WriteString(bodyStyle.Render("  " + strings.Join(languages, " · ")))
	b.WriteString("\n\n")
	b.WriteString(mutedStyle.Render(m.wrap(note)))
	return b.String()
}

func (m model) renderWork() string {
	var b strings.Builder
	if m.detail {
		p := projects[m.selected]
		b.WriteString(headingStyle.Render("── " + p.Name + " ──"))
		b.WriteString("\n\n")
		b.WriteString(bodyStyle.Render(m.wrap(p.Summary)))
		b.WriteString("\n\n")
		b.WriteString(accentStyle.Render("built with"))
		b.WriteString("\n  ")
		b.WriteString(bodyStyle.Render(strings.Join(p.Tags, " · ")))
		b.WriteString("\n\n")
		b.WriteString(linkStyle.Render("↗ " + hyperlink(p.URL)))
		b.WriteString("\n\n")
		b.WriteString(mutedStyle.Render("esc or ↵: back to the list"))
		return b.String()
	}

	b.WriteString(headingStyle.Render("── selected work ──"))
	b.WriteString("\n\n")
	for i, p := range projects {
		name := fmt.Sprintf("%-16s", p.Name)
		if i == m.selected {
			b.WriteString(selectedStyle.Render("▸ " + name))
			b.WriteString("\n  ")
			b.WriteString(bodyStyle.Render(m.wrap(p.Summary)))
		} else {
			b.WriteString("  " + bodyStyle.Render(name))
			b.WriteString("\n  ")
			b.WriteString(mutedStyle.Render(m.wrap(p.Summary)))
		}
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(mutedStyle.Render(m.wrap(note)))
	return b.String()
}

func (m model) renderContact() string {
	var b strings.Builder
	b.WriteString(headingStyle.Render("── elsewhere ──"))
	b.WriteString("\n\n")
	b.WriteString(bodyStyle.Render(m.wrap(note)))
	b.WriteString("\n\n")
	b.WriteString(accentStyle.Render("GitHub   "))
	b.WriteString(hyperlink(githubURL))
	b.WriteString("\n")
	b.WriteString(accentStyle.Render("Website  "))
	b.WriteString(hyperlink(siteURL))
	b.WriteString("\n\n")
	b.WriteString(mutedStyle.Render("find all my projects on the GitHub profile above"))
	return b.String()
}

func (m model) wrap(s string) string {
	w := m.width - 4
	if w < 24 {
		w = 24
	}
	return lipgloss.NewStyle().Width(w).Render(s)
}

func hyperlink(url string) string {
	return "\x1b]8;;" + url + "\x1b\\" + linkStyle.Render(url) + "\x1b]8;;\x1b\\"
}
