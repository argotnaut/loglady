package types

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"loglady/loglady/core/types"
	"os"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

/*
Represents a description of how to colorize a given part of a log line
*/
type ColorizationRule struct {
	// A name to associate with the rule
	Name string `json:"name"`
	// A regular expression used to mark part of a string for colorization
	Rule *regexp.Regexp `json:"rule"`
	// Whether or not to style the entire line when a match is found
	StyleEntireLine bool `json:"styleEntireLine"`
	// A style to apply to the rule matches or to the entire line
	Style Style `json:"style"`
	// Whether to apply this rule to log lines
	Enabled bool `json:"enabled"`
}

const JUST_MATCH_COLORIZATION_RULE_DELIMITER = "->"
const WHOLE_LINE_COLORIZATION_RULE_DELIMITER = "=>"

type InterpretStyleFromShorthandError struct {
	Shorthand string
	Err       error
}

func (e InterpretStyleFromShorthandError) Error() string {
	return fmt.Sprintf("error initializing rule from the following shorthand '%s': %+v", e.Shorthand, e.Err)
}

type InterpretRuleFromShorthandError struct {
	Shorthand string
	Err       error
}

func (e InterpretRuleFromShorthandError) Error() string {
	return fmt.Sprintf("error initializing rule from the following shorthand '%s': %+v", e.Shorthand, e.Err)
}

func (cr *ColorizationRule) Init(ruleString string) error {
	justMatchSeparatorIdx := strings.LastIndex(ruleString, JUST_MATCH_COLORIZATION_RULE_DELIMITER)
	wholeLineSeparatorIdx := strings.LastIndex(ruleString, WHOLE_LINE_COLORIZATION_RULE_DELIMITER)
	separatorIdx := max(justMatchSeparatorIdx, wholeLineSeparatorIdx)
	separator := ""
	switch separatorIdx {
	case justMatchSeparatorIdx:
		separator = JUST_MATCH_COLORIZATION_RULE_DELIMITER
		cr.StyleEntireLine = false
	case wholeLineSeparatorIdx:
		separator = WHOLE_LINE_COLORIZATION_RULE_DELIMITER
		cr.StyleEntireLine = true
	}
	if separatorIdx < 0 {
		return InterpretStyleFromShorthandError{
			Shorthand: ruleString,
			Err: fmt.Errorf(
				"couldn't find a '%s' or '%s' in shorthand",
				JUST_MATCH_COLORIZATION_RULE_DELIMITER,
				WHOLE_LINE_COLORIZATION_RULE_DELIMITER,
			),
		}
	}

	rule, err := regexp.Compile(strings.TrimSpace(ruleString[:separatorIdx]))
	if err != nil {
		return err
	}
	cr.Rule = rule
	styleString := strings.TrimSpace(
		ruleString[separatorIdx+len(separator):],
	)

	newStyle := &Style{}
	if IsValidColorString(styleString) {
		newStyle.FromLipglossStyle(
			lipgloss.NewStyle().Foreground(
				lipgloss.Color(styleString),
			),
		)
	} else {
		err = newStyle.FromShorthandString(styleString)
		if err != nil {
			return InterpretStyleFromShorthandError{Shorthand: styleString, Err: err}
		}
	}
	cr.Style = *newStyle
	cr.Enabled = true
	return nil
}

func InitRuleSetFromJSONFile(jsonFilePath string) ([]ColorizationRule, error) {
	file, err := os.Open(jsonFilePath)
	if err != nil {
		log.Panicln(types.FileOpenError{Path: jsonFilePath, Err: err})
	}
	rulesBytes, err := io.ReadAll(file)
	if err != nil {
		log.Panicln(types.FileReadError{Path: jsonFilePath, Err: err})
	}
	var colorizationRuleSet map[string]interface{}
	err = json.Unmarshal(rulesBytes, &colorizationRuleSet)
	if err != nil {
		return nil, err
	}
	var output []ColorizationRule
	for name, potentialRule := range colorizationRuleSet {
		if rule, ok := potentialRule.(string); ok {
			newRule := ColorizationRule{Name: name}
			newRule.Init(rule)
			output = append(output, newRule)
		} else if rule, ok := potentialRule.(ColorizationRule); ok {
			output = append(output, rule)
		}
	}

	return output, nil
}

func (cr ColorizationRule) Colorize(text string) string {
	if !cr.Enabled {
		return text
	}
	colorizedText := ""
	if cr.StyleEntireLine {
		matched := cr.Rule.Match([]byte(text))
		if matched {
			colorizedText = cr.Style.ToLipglossStyle().Render(text)
		}
	} else {
		matchIndices := cr.Rule.FindAllStringIndex(text, -1)
		lastMatchEndIndex := 0
		if len(matchIndices) > 0 {
			for _, matchIdx := range matchIndices {
				colorizedText += // Add the folowing onto colorizedText:
					// The unmatched text between the end of the last match and the start of the current match
					text[lastMatchEndIndex:matchIdx[0]] +
						// The styled text of the match
						cr.Style.ToLipglossStyle().Render(
							text[matchIdx[0]:matchIdx[1]],
						)
				lastMatchEndIndex = matchIdx[1]
			}
			colorizedText += text[lastMatchEndIndex:]
		}
	}
	return colorizedText
}
