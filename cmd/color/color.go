package color

import (
	"bufio"
	"fmt"
	"loglady/loglady/cmd/color/types"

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

			// Start reading the provided log
			inputReader := cmd.InOrStdin()
			scanner := bufio.NewScanner(inputReader)
			// (For each line of the log)
			for scanner.Scan() {
				text := scanner.Text()
				colorizedText := text
				for _, colorizationRule := range colorizationRuleSet {
					textColorizedForThisRule := colorizationRule.Colorize(colorizedText)
					if textColorizedForThisRule != "" {
						colorizedText = textColorizedForThisRule
					}
				}
				if !(onlyShowMatchingLines && colorizedText == text) {
					fmt.Println(colorizedText)
				}
			}
		},
	}
	// TODO: These rules colorize the matches, but there should also be rules which colorize the whole line
	color.Flags().StringSliceVarP(&shorthandRules, RULES_FLAG_NAME, "r", []string{}, "The list of rules to be applied to the log lines")
	color.Flags().StringVarP(&rulesFilePath, RULES_FILE_FLAG_NAME, "R", "", "A file containing the list of rules to be applied to the log lines")
	color.Flags().BoolVarP(&onlyShowMatchingLines, ONLY_SHOW_MATCHES_FLAG_NAME, "m", false, "Only reprints lines in the log which match the rules")
	return color
}
