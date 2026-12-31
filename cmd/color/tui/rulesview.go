package tui

import (
	"loglady/loglady/cmd/color/types"
	"slices"
	"strings"

	"loglady/loglady/tui/colors"

	cl "github.com/argotnaut/vanitea/componentlist"
	con "github.com/argotnaut/vanitea/container"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type RulesViewModel struct {
	rulesListView cl.SelectableList
	size          tea.WindowSizeMsg
}

func NewRulesViewModel(rules []*types.ColorizationRule) RulesViewModel {
	components := []*con.Component{}
	for i := range rules {
		if rules[i] != nil {
			components = append(components,
				con.ComponentFromModel(
					NewRuleModel(rules[i]),
				).SetFocusBorderStyle(con.NO_BORDER_STYLE).
					SetBorderStyle(con.NO_BORDER_STYLE),
			)
		}
	}

	selectList := cl.NewSelectableList(
		components,
		func(selectList cl.SelectableList, component *con.Component) (output string) {
			unfocusedColorStyle := lipgloss.NewStyle().Foreground(
				lipgloss.Color(colors.RULE_SELECTION_MARKER_COLOR),
			)
			focusedColorStyle := lipgloss.NewStyle().Foreground(
				lipgloss.Color(colors.RULES_VIEW_FOCUSED),
			)
			output = "▍"
			isSelected := func(s cl.SelectableList, comp *con.Component) bool {
				return slices.ContainsFunc(s.Selected, func(c *con.Component) bool { return c == comp })
			}
			isFocused := func(s cl.SelectableList, comp *con.Component) bool {
				return s.GetFocusedComponent() == comp
			}
			if isSelected(selectList, component) {
				output = "█ "
			}
			output = strings.Join( // Make the selection visual as tall as the component
				slices.Repeat(
					[]string{output},
					lipgloss.Height(component.GetModel().View()),
				),
				"\n",
			)
			if isFocused(selectList, component) {
				output = focusedColorStyle.Render(output)
			} else {
				output = unfocusedColorStyle.Render(output)
			}
			return
		},
	)

	for i, comp := range selectList.GetComponents() {
		if comp.GetModel().(RuleModel).rule.Enabled {
			selectList = selectList.SelectIndex(i)
		}
	}

	return RulesViewModel{
		rulesListView: selectList,
	}
}

type rulesChangeMsg []*types.ColorizationRule

func changeRules(newRules []*types.ColorizationRule) tea.Cmd {
	return func() tea.Msg {
		return rulesChangeMsg(newRules)
	}
}

func (m RulesViewModel) Init() tea.Cmd {
	return nil
}

func (m RulesViewModel) GetRules() (output []*types.ColorizationRule) {
	for _, component := range m.rulesListView.GetComponents() {
		rule := component.GetModel().(RuleModel).rule
		output = append(output, rule)
	}
	return
}

func (m RulesViewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.size = msg
	}

	updatedModel, cmd := m.rulesListView.Update(msg)
	updatedRulesList, _ := updatedModel.(cl.SelectableList)
	m.rulesListView = updatedRulesList
	for _, component := range m.rulesListView.GetComponents() {
		rule := component.GetModel().(RuleModel).GetRule()
		if rule != nil {
			nowEnabled := slices.Contains(
				m.rulesListView.GetSelected(),
				component,
			)
			if rule.Enabled != nowEnabled {
				cmds = append(cmds, changeRules(m.GetRules()))
			}
			rule.Enabled = nowEnabled
		}
	}
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m RulesViewModel) View() string {
	return lipgloss.NewStyle().
		MaxHeight(m.size.Height).
		Height(m.size.Height).
		Background(lipgloss.Color(colors.RULES_VIEW_BACKGROUND)).
		Render(m.rulesListView.View())
}
