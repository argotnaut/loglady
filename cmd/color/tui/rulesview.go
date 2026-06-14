package tui

import (
	"loglady/loglady/cmd/color/types"

	cl "github.com/argotnaut/vanitea/componentlist"
	con "github.com/argotnaut/vanitea/container"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type RulesViewModel struct {
	rulesListView cl.SelectableList
	size          tea.WindowSizeMsg
}

func NewRulesViewModel(rules *[]types.ColorizationRule) RulesViewModel {
	components := []*con.Component{}
	for i := range *rules {
		components = append(components, con.ComponentFromModel(
			NewRuleModel(&(*rules)[i]),
		))
	}
	return RulesViewModel{
		rulesListView: cl.NewSelectableList(components),
	}
}

func (m RulesViewModel) Init() tea.Cmd {
	return nil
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

	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m RulesViewModel) View() string {
	return lipgloss.NewStyle().
		MaxHeight(m.size.Height).
		Height(m.size.Height).
		Render(m.rulesListView.View())
}
