package types

import (
	"encoding/json"
	"fmt"
	"loglady/loglady/core/types"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

/*
Describes how to style a section (or entire line of) text
*/
type Style struct {
	ForegroundColor lipgloss.TerminalColor `json:"foregroundColor"`
	BackgroundColor lipgloss.TerminalColor `json:"backgroundColor"`

	Bold          bool `json:"bold"`
	Underline     bool `json:"underline"`
	StrikeThrough bool `json:"strikeThrough"`
	Faint         bool `json:"faint"`
	Italic        bool `json:"italic"`
}

type FieldParsingError struct {
	field string
}

func (e FieldParsingError) Error() string {
	return fmt.Sprintf("error parsing style shorthand field '%s': key/value separator not found", e.field)
}

func IsValidColorString(input string) bool {
	return lipgloss.ColorProfile().Color(input) != nil
}

func SetColorFromString(target *lipgloss.TerminalColor, newColorString string) error {
	if IsValidColorString(newColorString) {
		*target = lipgloss.Color(newColorString)
	} else {
		return types.InvalidColorStringError{ColorString: newColorString}
	}
	return nil
}

func SetBoolFromString(target *bool, newBoolString string) error {
	formattedNewBoolString := strings.TrimSpace(strings.ToLower(newBoolString))
	switch formattedNewBoolString {
	case "true", "1":
		*target = true
	case "false", "0":
		*target = false
	default:
		return fmt.Errorf("error interpretting '%s' as boolean", newBoolString)
	}

	return nil
}

func (s *Style) UnmarshalJSON(data []byte) error {
	inputObj := &struct {
		ForegroundColor string `json:"foregroundColor"`
		BackgroundColor string `json:"backgroundColor"`

		Bold          bool `json:"bold"`
		Underline     bool `json:"underline"`
		StrikeThrough bool `json:"strikeThrough"`
		Faint         bool `json:"faint"`
		Italic        bool `json:"italic"`
	}{}
	if err := json.Unmarshal(data, &inputObj); err != nil {
		return err
	}
	s.ForegroundColor = lipgloss.Color(inputObj.ForegroundColor)
	s.BackgroundColor = lipgloss.Color(inputObj.BackgroundColor)
	s.Bold = inputObj.Bold
	s.Underline = inputObj.Underline
	s.StrikeThrough = inputObj.StrikeThrough
	s.Faint = inputObj.Faint
	s.Italic = inputObj.Italic
	return nil
}

func (s *Style) FromLipglossStyle(lgStyle lipgloss.Style) *Style {
	s = &Style{
		ForegroundColor: lgStyle.GetForeground(),
		BackgroundColor: lgStyle.GetBackground(),
		Bold:            lgStyle.GetBold(),
		Underline:       lgStyle.GetUnderline(),
		StrikeThrough:   lgStyle.GetStrikethrough(),
		Faint:           lgStyle.GetFaint(),
		Italic:          lgStyle.GetItalic(),
	}
	return s
}

func (s *Style) FromShorthandString(input string) error {
	const FIELD_SEPARATOR = ":"
	fields := strings.Split(input, " ")
	for _, field := range fields {
		// This allows for the possibility that multiple key/value separators exist in the same field,
		// not because that's correct, but because (if that happens) that error should be handled later on
		splitField := strings.Split(strings.TrimSpace(field), FIELD_SEPARATOR)
		if len(splitField) < 1 {
			return FieldParsingError{strings.TrimSpace(field)}
		}
		key := strings.TrimSpace(splitField[0])
		value := strings.Join(splitField[1:], FIELD_SEPARATOR)
		switch key {
		case "fg":
			if err := SetColorFromString(&(s.ForegroundColor), value); err != nil {
				return err
			}
		case "bg":
			if err := SetColorFromString(&(s.BackgroundColor), value); err != nil {
				return err
			}
		case "b":
			if err := SetBoolFromString(&(s.Bold), value); err != nil {
				return err
			}
		case "u":
			if err := SetBoolFromString(&(s.Underline), value); err != nil {
				return err
			}
		case "s":
			if err := SetBoolFromString(&(s.StrikeThrough), value); err != nil {
				return err
			}
		case "f":
			if err := SetBoolFromString(&(s.Faint), value); err != nil {
				return err
			}
		case "i":
			if err := SetBoolFromString(&(s.Italic), value); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s Style) ToLipglossStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Foreground(s.ForegroundColor).
		Background(s.BackgroundColor).
		Bold(s.Bold).
		Underline(s.Underline).
		Strikethrough(s.StrikeThrough).
		Faint(s.Faint).
		Italic(s.Italic)
}
