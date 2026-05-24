package tui

import (
	"fmt"
	"slices"
	"strings"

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
	lines                 []string
	ColorizationRules     []types.ColorizationRule
	// TODO: add spinner to display on each line
	// TODO: Make a test class that takes a text and takes some set amount of time to return each line when requested by index
	// - Make a LineProvider struct, which can be used in a custom version of PlaceVerticallyAndHorizontallyScrolled
}

func NewLogViewModel() LogViewModel {
	return LogViewModel{
		keyMap: list.DefaultKeyMap(),
	}
}

func (m LogViewModel) GetLines() []string {
	return m.lines
}

func (m *LogViewModel) ScrollUp() *LogViewModel {
	m.viewY = max(m.viewY-1, 0)
	return m
}

func (m LogViewModel) endViewIdx() int {
	return (len(m.GetLines()) - m.height)
}

func (m LogViewModel) rightViewIdx() int {
	return m.longestLineLength - m.width
}

func (m *LogViewModel) ScrollDown() *LogViewModel {
	m.viewY = min(m.viewY+1, m.endViewIdx())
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
	return m
}

func (m *LogViewModel) AddLine(line string) *LogViewModel {
	m.lines = append(m.lines, line)
	if len(line) > m.longestLineLength {
		m.longestLineLength = len(line)
	}
	return m
}

func (m LogViewModel) ColorizeLine(line string) (output string) {
	output = line
	for _, rule := range m.ColorizationRules {
		colorizedText := rule.Colorize(output)
		if colorizedText != "" {
			output = colorizedText
		}
	}
	return
}

func (m LogViewModel) GetColorizedLogRange(startIdx int, endIdx int) string {
	var output strings.Builder
	lineCount := len(m.lines)
	lineNumStringWidth := len(fmt.Sprintf("%d", lineCount))
	start := max(0, startIdx)
	end := min(endIdx, lineCount)
	for lineNum, line := range m.GetLines()[start:end] {
		lineNumString := lipgloss.NewStyle().Width(
			lineNumStringWidth + 2,
		).AlignVertical(
			lipgloss.Right,
		).Render(fmt.Sprintf(" %d", start+lineNum))

		output.WriteString(
			lipgloss.NewStyle().Foreground(
				lipgloss.Color(colors.LOG_LINE_NUMBERS_FOREGROUND),
			).Background(
				lipgloss.Color(colors.LOG_LINE_NUMBERS_BACKGROUND),
			).Render(lineNumString),
		)
		output.WriteString(utils.PlaceHorizontallyScrolled(
			m.width-len(lineNumString),
			m.viewX,
			m.ColorizeLine(line),
		))
		output.WriteRune('\n')
	}
	return output.String()
}

func (m LogViewModel) Init() tea.Cmd {
	return nil
}

func (m LogViewModel) HandleKey(msg tea.KeyMsg) LogViewModel {
	if slices.Contains(m.keyMap.CursorDown.Keys(), msg.String()) {
		m.ScrollDown()
	} else if slices.Contains(m.keyMap.CursorUp.Keys(), msg.String()) {
		m.ScrollUp()
	} else if slices.Contains([]string{"h"}, msg.String()) {
		m.ScrollLeft()
	} else if slices.Contains([]string{"l"}, msg.String()) {
		m.ScrollRight()
	} else if slices.Contains([]string{"$"}, msg.String()) {
		m.GoToLeft()
	} else if slices.Contains([]string{"0"}, msg.String()) {
		m.GoToRight()
	} else if slices.Contains(m.keyMap.GoToEnd.Keys(), msg.String()) {
		m.GoToEnd()
	} else if slices.Contains(m.keyMap.GoToStart.Keys(), msg.String()) {
		m.GoToStart()
	}
	return m
}

func (m LogViewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		m = m.HandleKey(msg)
	}
	return m, nil
}

func (m LogViewModel) View() string {
	return m.GetColorizedLogRange(m.viewY, m.viewY+m.height+1)
}
