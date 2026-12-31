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
	ColorizationRules     []*types.ColorizationRule
	cachedRender          string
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

func (m LogViewModel) GetRules() []*types.ColorizationRule {
	return m.ColorizationRules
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
	type flagType bool
	const (
		START flagType = true
		END   flagType = false
	)
	rules := m.GetRules()
	type styleChangeFlag struct {
		ruleIdx  int      // the index of the colorization rule associated with this flag
		index    int      // the index in the string at which this flag was planted
		flagType flagType // whether the match for this style is starting or ending at this point
	}
	styleChangeFlags := []styleChangeFlag{}
	// Get all the places in the string where the applicability of each style changes (i.e. plant all the styleChangeFlags)
	for ruleIdx := 0; ruleIdx < len(rules); ruleIdx++ {
		rule := rules[ruleIdx]
		var matches [][]int
		if !rule.Enabled {
			continue
		}
		if rule.StyleEntireLine {
			if rule.Rule.MatchString(line) {
				matches = [][]int{
					{0, len(line) - 1},
				}
			}
		} else {
			matches = rule.Rule.FindAllStringIndex(line, len(line))
		}
		// Find all the regex matches in the string for this rule
		for _, match := range matches {
			if match[0] == match[1] {
				continue
			}
			// Plant a styleChangeFlag at the start and end indices of this match
			for i, indexInString := range match {
				flagType := START
				if i > 0 {
					flagType = END
				}
				if rule.StyleEntireLine {
					if flagType == START {
						indexInString = 0
					} else {
						indexInString = len(line)
					}
				}
				styleChangeFlags = append(styleChangeFlags, styleChangeFlag{
					ruleIdx:  ruleIdx,
					index:    indexInString,
					flagType: flagType,
				})
			}
		}
	}

	// If there were no style changes, return the unstyled string
	if len(styleChangeFlags) < 1 {
		return line
	}

	// Walk from styleChangeFlag to styleChangeFlag, building the styled string as we go
	slices.SortFunc(styleChangeFlags, func(a styleChangeFlag, b styleChangeFlag) int {
		return a.index - b.index // sort styleChangeFlags so they can be iterated through by index from left to right in the string
	})
	var outputBuilder strings.Builder
	currentIdxInString := 0
	applicableStyleIndices := []int{}
	for _, flag := range styleChangeFlags {
		// Colorize and write the substring up to this styleChangeFlag
		substring := line[currentIdxInString:flag.index]

		if len(applicableStyleIndices) > 0 {
			substring = rules[applicableStyleIndices[0]].Style.ToLipglossStyle().Render(substring)
		}
		outputBuilder.WriteString(substring)

		// Update applicable styles and currentIdxInString based on this styleChangeFlag
		currentIdxInString = flag.index
		if flag.flagType == START {
			// Do a sorted insert of flag.ruleIdx into applicableStyleIndices
			var insertIdx int
			for insertIdx = 0; insertIdx < len(applicableStyleIndices); insertIdx++ {
				if applicableStyleIndices[insertIdx] > flag.ruleIdx {
					break
				}
			}
			applicableStyleIndices = slices.Insert(
				applicableStyleIndices,
				insertIdx,
				flag.ruleIdx,
			)
		} else {
			applicableStyleIndices = slices.DeleteFunc(
				applicableStyleIndices,
				func(idx int) bool { return idx == flag.ruleIdx },
			)
		}
	}
	outputBuilder.WriteString(line[currentIdxInString:])

	return outputBuilder.String()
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
	return tea.Tick(time.Second/20, func(t time.Time) tea.Msg {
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
		if m.width != msg.Width || m.height != msg.Height {
			m.cachedRender = ""
		}
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		oldViewX := m.viewX
		oldViewY := m.viewY
		m.HandleKey(msg)
		if oldViewX != m.viewX || oldViewY != m.viewY {
			m.cachedRender = ""
		}
	case tickMsg:
		cmd = tickCmd()
		if m.PinToEnd {
			m.viewY = m.endViewIdx()
		}
	case rulesChangeMsg:
		m.cachedRender = ""
	}

	if m.cachedRender == "" {
		m.cachedRender = m.GetColorizedLogRange(m.viewY, m.viewY+m.height+1)
	}

	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m LogViewModel) View() string {
	return m.cachedRender
}
