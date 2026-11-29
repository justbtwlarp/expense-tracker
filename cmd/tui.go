package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const expenseLogoLarge = `
███████╗██╗  ██╗██████╗ ███████╗███╗   ██╗███████╗███████╗    ████████╗██████╗  █████╗  ██████╗██╗  ██╗███████╗██████╗
██╔════╝╚██╗██╔╝██╔══██╗██╔════╝████╗  ██║██╔════╝██╔════╝    ╚══██╔══╝██╔══██╗██╔══██╗██╔════╝██║ ██╔╝██╔════╝██╔══██╗
█████╗   ╚███╔╝ ██████╔╝█████╗  ██╔██╗ ██║███████╗█████╗         ██║   ██████╔╝███████║██║     █████╔╝ █████╗  ██████╔╝
██╔══╝   ██╔██╗ ██╔═══╝ ██╔══╝  ██║╚██╗██║╚════██║██╔══╝         ██║   ██╔══██╗██╔══██║██║     ██╔═██╗ ██╔══╝  ██╔══██╗
███████╗██╔╝ ██╗██║     ███████╗██║ ╚████║███████║███████╗       ██║   ██║  ██║██║  ██║╚██████╗██║  ██╗███████╗██║  ██║
╚══════╝╚═╝  ╚═╝╚═╝     ╚══════╝╚═╝  ╚═══╝╚══════╝╚══════╝       ╚═╝   ╚═╝  ╚═╝╚═╝  ╚═╝ ╚═════╝╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝
`

const expenseLogoSmall = `
█▀▀ ▀▄▀ █▀█ █▀▀ █▄ █ █▀ █▀▀   ▀█▀ █▀█ █▀█ █▀▀ █ █ █▀▀ █▀█
██▄ █ █ █▀▀ ██▄ █ ▀█ ▄█ ██▄    █  █▀▄ █▀█ █▄▄ █▀▄ ██▄ █▀▄
`

type model struct {
	width  int
	height int
	cursor int
}

func initialModel() model {
	return model{width: 80, height: 24, cursor: 0}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "left", "h":
			if m.cursor > 0 {
				m.cursor--
			}
		case "right", "l":
			if m.cursor < 1 {
				m.cursor++
			}
		case "enter", " ":
			if m.cursor == 0 {
			} else {
			}
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	logoStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#ff79c6")).
		Bold(true)

	largeWidth := lipgloss.Width(expenseLogoLarge)

	var renderedLogo string
	if m.width >= largeWidth {
		renderedLogo = logoStyle.Render(expenseLogoLarge)
	} else {
		renderedLogo = logoStyle.Render(expenseLogoSmall)
	}

	addBtn := m.renderButton("Add", m.cursor == 0)
	deleteBtn := m.renderButton("Delete", m.cursor == 1)

	buttons := lipgloss.JoinHorizontal(
		lipgloss.Top,
		addBtn,
		"   ",
		deleteBtn,
	)

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		renderedLogo,
		"",
		buttons,
	)

	finalView := lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Top,
		content,
	)

	return tea.NewView(finalView)
}

func (m model) renderButton(label string, active bool) string {
	style := lipgloss.NewStyle().
		Padding(0, 2).
		Margin(0, 1).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#6272a4"))

	if active {
		style = style.
			Foreground(lipgloss.Color("#282a36")).
			Background(lipgloss.Color("#ff79c6")).
			BorderForeground(lipgloss.Color("#ff79c6")).
			Bold(true)
	} else {
		style = style.
			Foreground(lipgloss.Color("#f8f8f2"))
	}

	return style.Render(label)
}

func Hi() {
	fmt.Print("\033[2J\033[H")
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}
