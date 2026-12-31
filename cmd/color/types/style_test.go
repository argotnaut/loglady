package types

import (
    "testing"
    "github.com/charmbracelet/lipgloss"
    coretypes "loglady/loglady/core/types"
)

func TestFromShorthandString_ValidColorsAndBool(t *testing.T) {
    input := "fg:#00FF00 bg:#0000FF b:true u:false s:true f:false i:true"
    var s Style
    if err := s.FromShorthandString(input); err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    expectedFg := lipgloss.Color("#00FF00")
    expectedBg := lipgloss.Color("#0000FF")
    if s.ForegroundColor != expectedFg {
        t.Errorf("expected fg %v, got %v", expectedFg, s.ForegroundColor)
    }
    if s.BackgroundColor != expectedBg {
        t.Errorf("expected bg %v, got %v", expectedBg, s.BackgroundColor)
    }
    if !s.Bold || s.Underline || !s.StrikeThrough || s.Faint || !s.Italic {
        t.Errorf("unexpected bool values: Bold=%v Underline=%v StrikeThrough=%v Faint=%v Italic=%v", s.Bold, s.Underline, s.StrikeThrough, s.Faint, s.Italic)
    }
}

func TestFromShorthandString_InvalidColor(t *testing.T) {
    input := "fg:notacolor"
    var s Style
    err := s.FromShorthandString(input)
    if err == nil {
        t.Fatalf("expected error, got nil")
    }
    // The error should be of type coretypes.InvalidColorStringError
    if _, ok := err.(coretypes.InvalidColorStringError); !ok {
        t.Errorf("expected InvalidColorStringError, got %T", err)
    }
}

func TestFromShorthandString_InvalidBool(t *testing.T) {
    input := "b:maybe"
    var s Style
    err := s.FromShorthandString(input)
    if err == nil {
        t.Fatalf("expected error, got nil")
    }
}

func TestFromShorthandString_EmptyString(t *testing.T) {
    input := ""
    var s Style
    if err := s.FromShorthandString(input); err != nil {
        t.Fatalf("unexpected error on empty string: %v", err)
    }
}

func TestSetBoolFromString(t *testing.T) {
    tests := []struct{
        name    string
        input   string
        want    bool
        wantErr bool
    }{ {
            name:  "true literal",
            input: "true",
            want:  true,
        }, {
            name:  "True with spaces",
            input: "  True ",
            want:  true,
        }, {
            name:  "1 integer",
            input: "1",
            want:  true,
        }, {
            name:  "false literal",
            input: "false",
            want:  false,
        }, {
            name:  "0 integer",
            input: "0",
            want:  false,
        }, {
            name:    "invalid string",
            input:   "maybe",
            wantErr: true,
        }, }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            var val bool
            err := SetBoolFromString(&val, tt.input)
            if (err != nil) != tt.wantErr {
                t.Fatalf("expected error %v, got %v", tt.wantErr, err)
            }
            if !tt.wantErr && val != tt.want {
                t.Fatalf("expected value %v, got %v", tt.want, val)
            }
        })
    }
}
