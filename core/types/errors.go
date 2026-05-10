package types

import "fmt"

type ReadFromStdInError struct{}

func (e ReadFromStdInError) Error() string {
	return "error reading from stdin"
}

type ReadFlagError struct {
	FlagName string
	Err      error
}

func (e ReadFlagError) Error() string {
	return fmt.Sprintf("error reading flag '%s': %+v", e.FlagName, e.Err)
}

type ReadStyleError struct {
	StyleString string
	Err         error
}

func (e ReadStyleError) Error() string {
	return fmt.Sprintf("error interpreting style from string '%s': %+v", e.StyleString, e.Err)
}

type InvalidColorStringError struct {
	ColorString string
}

func (e InvalidColorStringError) Error() string {
	return fmt.Sprintf("lipgloss can't form a terminal color from '%s'", e.ColorString)
}

type FileOpenError struct {
	Path string
	Err  error
}

func (e FileOpenError) Error() string {
	return fmt.Sprintf("error opening the file '%s': %+v", e.Path, e.Err)
}

type FileReadError struct {
	Path string
	Err  error
}

func (e FileReadError) Error() string {
	return fmt.Sprintf("error reading from file '%s': %+v", e.Path, e.Err)
}
