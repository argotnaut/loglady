package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"loglady/loglady/cmd/color/types"
	"loglady/loglady/tui/colors"

	"github.com/argotnaut/vanitea/utils"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type LogViewModel struct {
	keyMap                list.KeyMap
	viewX                 int
	viewY                 int
	width                 int
	height                int
	longestLineLength     int
	OnlyShowMatchingLines bool
	PinToEnd              bool
	lines                 *[]string
	ColorizationRules     *[]types.ColorizationRule
}

func NewLogViewModel(linesSlice *[]string) LogViewModel {
	newLines := linesSlice
	if linesSlice == nil {
		newLines = &[]string{}
	}
	return LogViewModel{
		keyMap:   list.DefaultKeyMap(),
		lines:    newLines,
		PinToEnd: true,
	}
}

func (m LogViewModel) GetLines() []string {
	if m.lines != nil {
		return *m.lines
	}
	return []string{}
}

func (m LogViewModel) GetRules() []types.ColorizationRule {
	if m.ColorizationRules != nil {
		return *m.ColorizationRules
	}
	return []types.ColorizationRule{}
}

func (m *LogViewModel) ScrollUp() *LogViewModel {
	m.PinToEnd = false
	m.viewY = max(m.viewY-1, 0)
	return m
}

func (m LogViewModel) endViewIdx() int {
	return (len(m.GetLines()) - m.height)
}

func (m LogViewModel) rightViewIdx() int {
	// TODO: there should be a function for getting the styled line number string
	return max(0, (m.longestLineLength-m.width)+len(fmt.Sprintf(" %d ", len(m.GetLines()))))
}

func (m *LogViewModel) ScrollDown() *LogViewModel {
	m.viewY = min(m.viewY+1, m.endViewIdx())
	if m.viewY >= m.endViewIdx()-1 {
		m.PinToEnd = true
	}
	return m
}

func (m *LogViewModel) ScrollLeft() *LogViewModel {
	m.viewX = max(m.viewX-1, 0)
	return m
}

func (m *LogViewModel) ScrollRight() *LogViewModel {
	m.viewX = max(0, min(m.viewX+1, m.rightViewIdx()))
	return m
}

func (m *LogViewModel) GoToEnd() *LogViewModel {
	m.viewY = m.endViewIdx()
	m.PinToEnd = true
	return m
}

func (m *LogViewModel) GoToLeft() *LogViewModel {
	m.viewX = 0
	return m
}

func (m *LogViewModel) GoToRight() *LogViewModel {
	m.viewX = m.rightViewIdx()
	return m
}

func (m *LogViewModel) GoToStart() *LogViewModel {
	m.viewY = 0
	m.PinToEnd = false
	return m
}

type newLineMsg struct {
	line string
}

func (m *LogViewModel) AddLine(line string) *LogViewModel {
	if m.lines != nil {
		*(m.lines) = append(*(m.lines), line)
		if len(line) > m.longestLineLength {
			m.longestLineLength = len(line)
		}
	}

	return m
}

func (m LogViewModel) ColorizeLine(line string) (output string) {
	output = line
	for _, rule := range m.GetRules() {
		colorizedText := rule.Colorize(output)
		if colorizedText != "" {
			output = colorizedText
		}
	}
	return
}

func (m LogViewModel) NumberOfLines() int {
	return len(m.GetLines())
}

func (m LogViewModel) lineNumberString() string {
	return fmt.Sprintf("%d", m.NumberOfLines())
}

func (m LogViewModel) lineNumberStyle() lipgloss.Style {
	return lipgloss.NewStyle().Width(
		lipgloss.Width(m.lineNumberString()) + 2,
	).AlignVertical(
		lipgloss.Right,
	).Foreground(
		lipgloss.Color(colors.LOG_LINE_NUMBERS_FOREGROUND),
	).Background(
		lipgloss.Color(colors.LOG_LINE_NUMBERS_BACKGROUND),
	)
}

func (m LogViewModel) styledLineNumberString() string {
	return m.lineNumberStyle().Render(m.lineNumberString())
}

func (m LogViewModel) GetColorizedLogRange(startIdx int, endIdx int) string {
	var output strings.Builder
	start := max(0, startIdx)
	end := min(endIdx, m.NumberOfLines())
	numEmptyLines := m.height // This will decrease with every line written, leaving us with the number of empty lines in the view height

	for lineNum, line := range m.GetLines()[start:end] {
		output.WriteString(m.lineNumberStyle().Render(
			fmt.Sprintf(" %d", start+lineNum+1),
		))
		output.WriteString(utils.PlaceHorizontallyScrolled(
			m.width-lipgloss.Width(m.styledLineNumberString()),
			m.viewX,
			m.ColorizeLine(line),
		))
		output.WriteRune('\n')
		numEmptyLines -= 1
	}
	for range numEmptyLines {
		output.WriteString(m.lineNumberStyle().Render(" -"))
		output.WriteRune('\n')
	}
	return output.String()
}

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second/100, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m LogViewModel) Init() tea.Cmd {
	return tickCmd()
}

func (m *LogViewModel) HandleKey(msg tea.KeyMsg) *LogViewModel {
	if slices.Contains(m.keyMap.CursorDown.Keys(), msg.String()) {
		m.ScrollDown()
	} else if slices.Contains(m.keyMap.CursorUp.Keys(), msg.String()) {
		m.ScrollUp()
	} else if slices.Contains([]string{"h"}, msg.String()) {
		m.ScrollLeft()
	} else if slices.Contains([]string{"l"}, msg.String()) {
		m.ScrollRight()
	} else if slices.Contains([]string{"0"}, msg.String()) {
		m.GoToLeft()
	} else if slices.Contains([]string{"$"}, msg.String()) {
		m.GoToRight()
	} else if slices.Contains(m.keyMap.GoToEnd.Keys(), msg.String()) {
		m.GoToEnd()
	} else if slices.Contains(m.keyMap.GoToStart.Keys(), msg.String()) {
		m.GoToStart()
	}
	return m
}

func (m LogViewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		m.HandleKey(msg)
	case tickMsg:
		cmd = tickCmd()
		if m.PinToEnd {
			m.viewY = m.endViewIdx()
		}
	}

	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m LogViewModel) View() string {
	return m.GetColorizedLogRange(m.viewY, m.viewY+m.height+1)
}
