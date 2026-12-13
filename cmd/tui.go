package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/qwecold/expense-tracker/internal"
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

type screen int

const (
	screenMenu screen = iota
	screenAdd
	screenDelete
	screenSummary
)

type model struct {
	width    int
	height   int
	cursor   int
	expenses []internal.Expense
	store    *internal.EXPStorage

	screen  screen
	form    formState
	formErr string
	delIdx  int
}

type formState struct {
	description string
	amount      string
	focus       int
}

func initialModel(store *internal.EXPStorage) model {
	return model{
		width:    80,
		height:   24,
		cursor:   0,
		expenses: store.Expenses(),
		store:    store,
		screen:   screenMenu,
	}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyPressMsg:
		switch m.screen {
		case screenMenu:
			return m.updateMenu(msg)
		case screenAdd:
			return m.updateAdd(msg)
		case screenDelete:
			return m.updateDelete(msg)
		case screenSummary:
			return m.updateSummary(msg)
		}
	}
	return m, nil
}

func (m model) updateMenu(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "left", "h":
		if m.cursor > 0 {
			m.cursor--
		}
	case "right", "l":
		if m.cursor < 2 {
			m.cursor++
		}
	case "enter", " ":
		switch m.cursor {
		case 0:
			m.screen = screenAdd
			m.form = formState{}
			m.formErr = ""
		case 1:
			m.screen = screenDelete
			m.delIdx = 0
			m.formErr = ""
		case 2:
			m.screen = screenSummary
			m.formErr = ""
		}
	}
	return m, nil
}

func (m model) updateAdd(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenMenu
		return m, nil
	case "tab", "down":
		m.form.focus = (m.form.focus + 1) % 2
		return m, nil
	case "shift+tab", "up":
		m.form.focus = (m.form.focus + 1) % 2
		return m, nil
	case "backspace":
		if m.form.focus == 0 {
			if len(m.form.description) > 0 {
				m.form.description = m.form.description[:len(m.form.description)-1]
			}
		} else {
			if len(m.form.amount) > 0 {
				m.form.amount = m.form.amount[:len(m.form.amount)-1]
			}
		}
		return m, nil
	case "enter":
		amount, err := strconv.ParseFloat(m.form.amount, 64)
		if err != nil {
			m.formErr = "amount must be a number"
			return m, nil
		}
		if err := m.store.NewExpense(m.form.description, amount); err != nil {
			m.formErr = err.Error()
			return m, nil
		}
		m.expenses = m.store.Expenses()
		m.screen = screenMenu
		m.formErr = ""
		return m, nil
	}

	r := msg.String()
	if len([]rune(r)) == 1 {
		if m.form.focus == 0 {
			m.form.description += r
		} else {
			if r >= "0" && r <= "9" || r == "." {
				m.form.amount += r
			}
		}
	}
	return m, nil
}

func (m model) updateDelete(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.screen = screenMenu
		return m, nil
	case "up", "k":
		if m.delIdx > 0 {
			m.delIdx--
		}
		return m, nil
	case "down", "j":
		if m.delIdx < len(m.expenses)-1 {
			m.delIdx++
		}
		return m, nil
	case "enter":
		if len(m.expenses) == 0 {
			return m, nil
		}
		id := m.expenses[m.delIdx].ID
		if err := m.store.DeleteExpense(id); err != nil {
			m.formErr = err.Error()
			return m, nil
		}
		m.expenses = m.store.Expenses()
		if m.delIdx >= len(m.expenses) && m.delIdx > 0 {
			m.delIdx = len(m.expenses) - 1
		}
		m.formErr = ""
		return m, nil
	}
	return m, nil
}

func (m model) updateSummary(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "enter", " ":
		m.screen = screenMenu
	case "q", "ctrl+c":
		return m, tea.Quit
	}
	return m, nil
}

func (m model) View() tea.View {
	var body string
	switch m.screen {
	case screenMenu:
		body = m.viewMenu()
	case screenAdd:
		body = m.viewAdd()
	case screenDelete:
		body = m.viewDelete()
	case screenSummary:
		body = m.viewSummary()
	}

	finalView := lipgloss.Place(
		m.width,
		m.height,
		lipgloss.Center,
		lipgloss.Top,
		body,
	)

	return tea.NewView(finalView)
}

func (m model) viewMenu() string {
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
	summaryBtn := m.renderButton("Summary", m.cursor == 2)

	buttons := lipgloss.JoinHorizontal(
		lipgloss.Top,
		addBtn,
		"   ",
		deleteBtn,
		"   ",
		summaryBtn,
	)

	expensesBlock := m.renderExpenses()

	return lipgloss.JoinVertical(
		lipgloss.Center,
		renderedLogo,
		"",
		buttons,
		"",
		expensesBlock,
	)
}

func (m model) viewAdd() string {
	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#8be9fd")).
		Bold(true).
		MarginBottom(1)

	labelStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#f8f8f2")).
		Width(14)

	fieldStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#f8f8f2")).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#6272a4")).
		Padding(0, 1).
		Width(30)

	activeField := fieldStyle.
		BorderForeground(lipgloss.Color("#ff79c6"))

	descValue := m.form.description
	if descValue == "" {
		descValue = " "
	}

	amtValue := m.form.amount
	if amtValue == "" {
		amtValue = " "
	}

	var descBox, amtBox string
	if m.form.focus == 0 {
		descBox = activeField.Render(descValue)
		amtBox = fieldStyle.Render(amtValue)
	} else {
		descBox = fieldStyle.Render(descValue)
		amtBox = activeField.Render(amtValue)
	}

	line1 := lipgloss.JoinHorizontal(
		lipgloss.Top,
		labelStyle.Render("Description:"),
		descBox,
	)
	line2 := lipgloss.JoinHorizontal(
		lipgloss.Top,
		labelStyle.Render("Amount:"),
		amtBox,
	)

	hintStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6272a4")).
		Italic(true).
		MarginTop(1)

	hint := hintStyle.Render("tab/up/down — switch field | enter — save | esc — cancel")

	errLine := ""
	if m.formErr != "" {
		errStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ff5555")).
			Bold(true).
			MarginTop(1)
		errLine = errStyle.Render(m.formErr)
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		titleStyle.Render("New Expense"),
		line1,
		"",
		line2,
		"",
		hint,
		errLine,
	)
}

func (m model) viewDelete() string {
	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#8be9fd")).
		Bold(true).
		MarginBottom(1)

	selectedStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#282a36")).
		Background(lipgloss.Color("#ff5555")).
		Bold(true)

	normalStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#f8f8f2"))

	emptyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6272a4")).
		Italic(true)

	hintStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6272a4")).
		Italic(true).
		MarginTop(1)

	var b strings.Builder
	b.WriteString(titleStyle.Render("Delete Expense"))
	b.WriteString("\n\n")

	if len(m.expenses) == 0 {
		b.WriteString(emptyStyle.Render("No expenses to delete."))
		b.WriteString("\n")
		b.WriteString(hintStyle.Render("esc — back"))
		return b.String()
	}

	for i, e := range m.expenses {
		desc := e.Description
		if len(desc) > 30 {
			desc = desc[:29] + "…"
		}
		line := fmt.Sprintf("%-4d %-17s %-30s %10.2f",
			e.ID,
			e.Date.Format("01-02-2006 15:04"),
			desc,
			e.Amount,
		)
		if i == m.delIdx {
			b.WriteString(selectedStyle.Render("> " + line))
		} else {
			b.WriteString(normalStyle.Render("  " + line))
		}
		b.WriteString("\n")
	}

	b.WriteString(hintStyle.Render("up/down — select | enter — delete | esc — back"))

	if m.formErr != "" {
		errStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ff5555")).
			Bold(true).
			MarginTop(1)
		b.WriteString("\n")
		b.WriteString(errStyle.Render(m.formErr))
	}

	return b.String()
}

func (m model) viewSummary() string {
	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#8be9fd")).
		Bold(true).
		MarginBottom(1)

	totalStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#50fa7b")).
		Bold(true).
		MarginTop(1)

	hintStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6272a4")).
		Italic(true).
		MarginTop(2)

	return lipgloss.JoinVertical(
		lipgloss.Left,
		titleStyle.Render("Summary"),
		totalStyle.Render(fmt.Sprintf("Total spent: %.2f", m.store.Total())),
		hintStyle.Render("esc — back"),
	)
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

func (m model) renderExpenses() string {
	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#8be9fd")).
		Bold(true).
		MarginBottom(1)

	headerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6272a4")).
		Bold(true)

	rowStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#f8f8f2"))

	emptyStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#6272a4")).
		Italic(true)

	var b strings.Builder

	b.WriteString(titleStyle.Render("Expenses"))
	b.WriteString("\n")

	if len(m.expenses) == 0 {
		b.WriteString(emptyStyle.Render("No expenses yet."))
		return b.String()
	}

	const (
		idW   = 4
		dateW = 17
		descW = 30
		amtW  = 12
	)

	header := fmt.Sprintf("%-*s %-*s %-*s %*s",
		idW, "ID",
		dateW, "DATE",
		descW, "DESCRIPTION",
		amtW, "AMOUNT",
	)
	b.WriteString(headerStyle.Render(header))
	b.WriteString("\n")

	for _, e := range m.expenses {
		desc := e.Description
		if len(desc) > descW {
			desc = desc[:descW-1] + "…"
		}
		row := fmt.Sprintf("%-*d %-*s %-*s %*.2f",
			idW, e.ID,
			dateW, e.Date.Format("01-02-2006 15:04"),
			descW, desc,
			amtW, e.Amount,
		)
		b.WriteString(rowStyle.Render(row))
		b.WriteString("\n")
	}

	return b.String()
}

func Hi(store *internal.EXPStorage) {
	fmt.Print("\033[2J\033[H")
	p := tea.NewProgram(initialModel(store))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error: %v", err)
		os.Exit(1)
	}
}
