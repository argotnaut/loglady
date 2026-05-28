package tui

import (
	"loglady/loglady/cmd/color/types"

	con "github.com/argotnaut/vanitea/container"
	lc "github.com/argotnaut/vanitea/linearcontainer"

	tea "github.com/charmbracelet/bubbletea"
)

type LogColorizerModel struct {
	logView   *LogViewModel
	rulesView RulesViewModel
	container *lc.LinearContainerModel
}

func NewLogColorizerModel(rules *[]types.ColorizationRule, lines *[]string) LogColorizerModel {
	logView := NewLogViewModel(lines)
	logView.ColorizationRules = rules
	output := LogColorizerModel{
		rulesView: NewRulesViewModel(rules),
		logView:   &logView,
	}
	output.container = lc.NewLinearContainerFromComponents(
		[]*con.Component{
			con.ComponentFromModel(output.rulesView),
			con.ComponentFromModel(output.logView).SetBorderStyle(con.NO_BORDER_STYLE).SetFocusBorderStyle(con.NO_BORDER_STYLE),
		},
	)
	output.container.SetFocusHandler(
		con.NewBinaryFocusHandler(
			[]string{"ctrl+h"},
			func() []*con.Component {
				return output.container.GetComponents()
			},
		),
	)
	return output
}

func (m *LogColorizerModel) AddLine(line string) {
	m.logView.AddLine(line)
}

func (m LogColorizerModel) getRulesComponent() *con.Component {
	return m.container.GetComponent(0)
}

func (m LogColorizerModel) Init() tea.Cmd {
	return m.container.Init()
}

func (m LogColorizerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+h":
			fullSize := m.container.GetFullContainerSize()
			m.getRulesComponent().ToggleHidden()
			cmds = append(cmds, m.container.ResizeComponents(fullSize))
		}
	}

	updateContainer := func(message tea.Msg) (LogColorizerModel, tea.Cmd) {
		newContainerModel, cmd := m.container.Update(message)
		*(m.container) = newContainerModel.(lc.LinearContainerModel)
		return m, cmd
	}

	m, cmd = updateContainer(msg)

	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m LogColorizerModel) View() string {
	return m.container.View()
}
