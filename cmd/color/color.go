package color

import (
	"bufio"
	"fmt"
	"loglady/loglady/cmd/color/tui"
	"loglady/loglady/cmd/color/types"

	af "github.com/argotnaut/vanitea/appframe"
	con "github.com/argotnaut/vanitea/container"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
)

const (
	RULES_FLAG_NAME             = "rules"
	RULES_FILE_FLAG_NAME        = "rules-file"
	ONLY_SHOW_MATCHES_FLAG_NAME = "matching-lines-only"
)

func InitColorCommand() *cobra.Command {
	var rulesFilePath string
	var shorthandRules []string
	var onlyShowMatchingLines bool
	var useTUI bool
	var color = &cobra.Command{
		Use:   "color",
		Short: "Colorize the given input",
		Run: func(cmd *cobra.Command, args []string) {
			var colorizationRuleSet []types.ColorizationRule
			// Get colorization rules from a file, if provided
			if rulesFilePath != "" {
				fileColorizationRules, err := types.InitRuleSetFromJSONFile(rulesFilePath)
				if err != nil {
					panic(fmt.Errorf("error initializing ruleset from file: %+v", err))
				}
				colorizationRuleSet = fileColorizationRules
			}
			// Get colorization rules from shorthand, if provided
			if len(shorthandRules) > 0 {
				for _, rule := range shorthandRules {
					newRule := &types.ColorizationRule{}
					err := newRule.Init(rule)
					if err != nil {
						panic(fmt.Errorf("%s", types.ColorizerInitError{
							ColorizationRule: *newRule,
							Err:              err,
						}.Error()))
					}
					colorizationRuleSet = append(colorizationRuleSet, *newRule)
				}
			}

			logView := tui.NewLogViewModel()
			// Start reading the provided log
			inputReader := cmd.InOrStdin()
			scanner := bufio.NewScanner(inputReader)
			// (For each line of the log)
			for scanner.Scan() {
				logView.AddLine(scanner.Text())
			}
			logView.ColorizationRules = colorizationRuleSet
			if useTUI {
				tea.NewProgram(
					af.NewAppFrame(
						"logs",
						[]*con.Component{
							con.ComponentFromModel(
								logView,
							).SetBorderStyle(con.NO_BORDER_STYLE).SetFocusBorderStyle(con.NO_BORDER_STYLE),
						},
					),
					tea.WithAltScreen(),
				).Run()
			} else {
				for _, line := range logView.GetLines() {
					fmt.Println(logView.ColorizeLine(line))
				}
			}

		},
	}
	color.Flags().StringSliceVarP(&shorthandRules, RULES_FLAG_NAME, "r", []string{}, "The list of rules to be applied to the log lines")
	color.Flags().StringVarP(&rulesFilePath, RULES_FILE_FLAG_NAME, "R", "", "A file containing the list of rules to be applied to the log lines")
	color.Flags().BoolVarP(&onlyShowMatchingLines, ONLY_SHOW_MATCHES_FLAG_NAME, "m", false, "Only reprints lines in the log which match the rules")
	color.Flags().BoolVar(&useTUI, "tui", false, "Show TUI")
	return color
}
