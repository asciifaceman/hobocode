package hobocode

import (
	"os"
	"strings"

	"github.com/jedib0t/go-pretty/v6/text"
)

// Header prints a header title wrapped by "=" characters sized to the terminal width
//
// Stdout
func Header(title string) {
	printHeader(title, false)
}

// HeaderLeft prints a header title offset to the left wrapped by "=" characters sized to the terminal width
//
// Stdout
func HeaderLeft(title string) {
	printHeader(title, true)
}

func printHeader(title string, leftAligned bool) {
	width, _, err := Size(os.Stdout)
	if err != nil {
		width = 0
	}
	Icolor(0, os.Stdout, text.FgHiWhite, formatHeader(title, width, leftAligned))
}

func formatHeader(title string, width int, leftAligned bool) string {
	const frameWidth = len("[  ]")
	label := "[ " + title + " ]"

	// Leave one column free to avoid wrapping at the terminal edge.
	available := width - 1 - text.RuneWidthWithoutEscSequences(title)
	padding := available - frameWidth
	if padding <= 0 {
		return label
	}

	left := padding / 2
	if leftAligned {
		// HeaderLeft includes the frame in its one-tenth offset.
		left = available/10 - frameWidth
		if left < 0 {
			left = 0
		}
	}
	return strings.Repeat("=", left) + label + strings.Repeat("=", padding-left)
}
