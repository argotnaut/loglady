package types

import (
	"encoding/json"
	"fmt"
	"io"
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
	// Whether to apply this rule to log lines
	Enabled bool `json:"enabled"`
	// A style to apply to the rule matches or to the entire line
	Style Style `json:"style"`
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

func (cr *ColorizationRule) InitFromString(ruleString string) error {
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

func (cr *ColorizationRule) Init(input interface{}) (err error) {
	if s, ok := input.(string); ok {
		return cr.InitFromString(s)
	}
	getKeyError := func(k string) error { return fmt.Errorf("could not find key '%s' in input interface", k) }
	inputMap := input.(map[string]interface{})
	if val, ok := inputMap["name"]; ok {
		cr.Name = val.(string)
	}
	if val, ok := inputMap["rule"]; ok {
		switch rule := val.(type) {
		case string:
			expression, err := regexp.Compile(rule)
			if err != nil {
				return fmt.Errorf("error compiling regex string '%s': %e", rule, err)
			}
			cr.Rule = expression
		case regexp.Regexp:
			cr.Rule = &rule
		default:
			return fmt.Errorf("error interpreting rule: %+v", rule)
		}
	} else {
		return getKeyError("rule")
	}
	if val, ok := inputMap["styleEntireLine"]; ok {
		switch styleEntireLine := val.(type) {
		case string:
			styleEntireLineBool := cr.StyleEntireLine
			err := SetBoolFromString(&styleEntireLineBool, styleEntireLine)
			if err != nil {
				return fmt.Errorf("error interpretting \"styleEntireLine\" field: %e", err)
			}
			cr.StyleEntireLine = styleEntireLineBool
		case bool:
			cr.StyleEntireLine = styleEntireLine
		}
	} else {
		return getKeyError("styleEntireLine")
	}
	if val, ok := inputMap["enabled"]; ok {
		switch enabled := val.(type) {
		case string:
			enabledBool := cr.Enabled
			err := SetBoolFromString(&enabledBool, enabled)
			if err != nil {
				return fmt.Errorf("error interpretting \"enabled\" field: %e", err)
			}
			cr.Enabled = enabledBool
		case bool:
			cr.Enabled = enabled
		}
	} else {
		return getKeyError("enabled")
	}
	if val, ok := inputMap["style"]; ok {
		fmt.Fprintf(os.Stderr, "style field ok\n")
		err := cr.Style.Init(val)
		if err != nil {
			return fmt.Errorf("error interpreting style: %e", err)
		}
	} else {
		return getKeyError("style")
	}
	return nil
}

func InitRuleSetFromJSONFile(jsonFilePath string) ([]ColorizationRule, error) {
	file, err := os.Open(jsonFilePath)
	if err != nil {
		panic(fmt.Errorf("%s", types.FileOpenError{Path: jsonFilePath, Err: err}.Error()))
	}
	rulesBytes, err := io.ReadAll(file)
	if err != nil {
		panic(fmt.Errorf("%s", types.FileReadError{Path: jsonFilePath, Err: err}.Error()))
	}
	var colorizationRuleSet map[string]interface{}
	err = json.Unmarshal(rulesBytes, &colorizationRuleSet)
	if err != nil {
		return nil, err
	}
	var output []ColorizationRule
	for name, potentialRule := range colorizationRuleSet {
		newRule := ColorizationRule{}
		err = newRule.Init(potentialRule)
		if err != nil {
			return output, fmt.Errorf("error parsing colorization rules from file '%s': %e", jsonFilePath, err)
		}
		if newRule.Name == "" {
			newRule.Name = name
		}
		output = append(output, newRule)
	}
	fmt.Fprintf(os.Stderr, "interpreted rules: %+v\n", output)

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
		colorizedText = cr.Rule.ReplaceAllStringFunc(text, func(s string) string {
			return cr.Style.ToLipglossStyle().Render(s)
		})
	}
	return colorizedText
}
