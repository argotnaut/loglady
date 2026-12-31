package tui

import (
	"loglady/loglady/cmd/color/types"

	"loglady/loglady/tui/colors"

	con "github.com/argotnaut/vanitea/container"
	lc "github.com/argotnaut/vanitea/linearcontainer"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type LogColorizerModel struct {
	logViewComponent   *con.Component
	rulesViewComponent *con.Component
	container          *lc.LinearContainerModel
}

func NewLogColorizerModel(rules []*types.ColorizationRule, lines *[]string) (output LogColorizerModel) {
	logView := NewLogViewModel(lines)
	logView.ColorizationRules = rules
	output.logViewComponent = con.ComponentFromModel(logView)
	output.rulesViewComponent = con.ComponentFromModel(
		NewRulesViewModel(rules),
	).SetHidden(true).SetMaximumWidth(50)
	rulesViewBorder := lipgloss.NewStyle().PaddingLeft(1).PaddingRight(1).Background(lipgloss.Color(colors.RULES_VIEW_BACKGROUND))
	output.container = lc.NewLinearContainerFromComponents(
		[]*con.Component{
			output.rulesViewComponent.SetBorderStyle(rulesViewBorder).SetFocusBorderStyle(rulesViewBorder),
			output.logViewComponent.SetBorderStyle(con.NO_BORDER_STYLE).SetFocusBorderStyle(con.NO_BORDER_STYLE),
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

func (m LogColorizerModel) GetLogView() LogViewModel {
	return m.logViewComponent.GetModel().(LogViewModel)
}

func (m LogColorizerModel) GetRulesView() RulesViewModel {
	return m.rulesViewComponent.GetModel().(RulesViewModel)
}

func (m *LogColorizerModel) AddLine(line string) {
	logView := m.GetLogView()
	logView.AddLine(line)
	m.logViewComponent.SetModel(logView)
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

	updateContainer := func(message tea.Msg) tea.Cmd {
		newContainerModel, cmd := m.container.Update(message)
		*(m.container) = newContainerModel.(lc.LinearContainerModel)
		return cmd
	}

	cmd = updateContainer(msg)

	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m LogColorizerModel) View() string {
	return lipgloss.NewStyle().Background(
		lipgloss.Color(colors.RULES_VIEW_BACKGROUND),
	).Render(m.container.View())
}
