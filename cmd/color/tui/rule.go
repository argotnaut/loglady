package tui

import (
	"loglady/loglady/cmd/color/types"
	"strings"

	"loglady/loglady/tui/colors"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type RuleModel struct {
	rule *types.ColorizationRule
	size tea.WindowSizeMsg
}

func NewRuleModel(rule *types.ColorizationRule) RuleModel {
	return RuleModel{
		rule: rule,
	}
}

func (m RuleModel) GetRule() *types.ColorizationRule {
	return m.rule
}

func (m RuleModel) Init() tea.Cmd {
	return nil
}

func (m RuleModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		if m.rule != nil {
			switch msg.String() {
			case "e":
				m.rule.Enabled = !m.rule.Enabled
			case "b":
				m.rule.Style.Bold = !m.rule.Style.Bold
			case "s":
				m.rule.Style.StrikeThrough = !m.rule.Style.StrikeThrough
			case "u":
				m.rule.Style.Underline = !m.rule.Style.Underline
			case "i":
				m.rule.Style.Italic = !m.rule.Style.Italic
			case "f":
				m.rule.Style.Faint = !m.rule.Style.Faint
			}
		}
	case tea.WindowSizeMsg:
		m.size = msg
	}

	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m RuleModel) View() string {
	var output strings.Builder
	output.WriteString(m.rule.Colorize(m.rule.Name))
	output.WriteString("\n")
	output.WriteString(
		lipgloss.NewStyle().Foreground(
			lipgloss.Color("#818181"),
		).Render(
			ansi.Truncate(
				m.rule.Rule.String(),
				m.size.Width,
				"…",
			),
		),
	)
	return lipgloss.NewStyle().
		PaddingBottom(1).
		Width(m.size.Width).
		Background(
			lipgloss.Color(colors.RULES_VIEW_BACKGROUND),
		).Render(output.String())
}
