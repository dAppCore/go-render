// SPDX-Licence-Identifier: EUPL-1.2

package html

import "testing"

func TestTermTheme_TermThemeFor_Good(t *testing.T) {
	dark, light := TermThemeFor(true), TermThemeFor(false)
	if dark.Heading.GetForeground() == light.Heading.GetForeground() {
		t.Fatal("dark and light themes picked the same heading colour")
	}
}

func TestTermTheme_DefaultTermTheme_Good(t *testing.T) {
	// Asked once: a second call agrees with the first and doesn't query again
	// (a test binary's stdin isn't a terminal, so both take the dark default).
	first, second := DefaultTermTheme(), DefaultTermTheme()
	if first.Heading.GetForeground() != second.Heading.GetForeground() {
		t.Fatal("DefaultTermTheme changed between calls")
	}
	if first.Heading.GetForeground() != TermThemeFor(true).Heading.GetForeground() {
		t.Fatal("with no terminal to ask, the default is the dark theme")
	}
}
