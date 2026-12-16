package termenv

import (
	"charm.land/lipgloss/v2"
)

// Basic text style
var BasicTextStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground((ColorText))

// Alpha text style
var AlphaTextStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground((ColorAlpha))

// Greeter style (Hidden border)
var GreeterStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground((ColorText)).
	BorderStyle(lipgloss.HiddenBorder()).
	BorderForeground((ColorAlpha)).
	MarginTop(1).
	MarginLeft(1)

// Greeter style (Rounded border)
var GreeterRoundedStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(ColorText).
	BorderStyle(lipgloss.RoundedBorder()).
	MarginTop(1)
	// Do not add MarginLeft

// Simple enum style
var EnumeratorStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground((ColorAlpha))

// Custom error style
var ErrorStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground((ColorError))
