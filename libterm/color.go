// Package libterm formats text with optional ANSI terminal styles.
//
// Use libterm.New(libterm.AutoColor()) to follow the environment and stdout.
// Use libterm.New(true) or libterm.New(false) for an explicit choice.
package libterm

import (
	"os"
	"strings"
)

// Style formats nonempty strings. Its zero value leaves text unchanged.
type Style struct {
	enabled bool
}

// New returns a style that uses ANSI escape sequences when enabled.
func New(enabled bool) Style { return Style{enabled: enabled} }

// AutoColor reports whether stdout is a character device, NO_COLOR is empty
// and TERM is not "dumb" (case-insensitive).
func AutoColor() bool {
	return autoColor(os.Stdout, os.Getenv("NO_COLOR"), os.Getenv("TERM"))
}

func autoColor(out *os.File, noColor, term string) bool {
	if noColor != "" || strings.EqualFold(term, "dumb") {
		return false
	}

	info, err := out.Stat()

	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// Bold renders text in bold.
func (s Style) Bold(text string) string { return s.paint("1", text) }

// Dim renders text with reduced intensity.
func (s Style) Dim(text string) string { return s.paint("2", text) }

// Red renders text in red.
func (s Style) Red(text string) string { return s.paint("31", text) }

// Green renders text in green.
func (s Style) Green(text string) string { return s.paint("32", text) }

// Yellow renders text in yellow.
func (s Style) Yellow(text string) string { return s.paint("33", text) }

// Cyan renders text in cyan.
func (s Style) Cyan(text string) string { return s.paint("36", text) }

func (s Style) paint(code, text string) string {
	if !s.enabled || text == "" {
		return text
	}

	return "\x1b[" + code + "m" + text + "\x1b[0m"
}
