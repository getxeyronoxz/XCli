package theme

import ()

// DraculaTheme implements the Theme interface with Dracula colors.
// It provides both dark and light variants, though Dracula is primarily a dark theme.
type DraculaTheme struct {
	BaseTheme
}

// NewDraculaTheme creates a new instance of the Dracula theme.
func NewDraculaTheme() *DraculaTheme {
	// Dracula color palette
	// Official colors from https://draculatheme.com/
	darkBackground := "#282a36"
	darkCurrentLine := "#44475a"
	darkSelection := "#44475a"
	darkForeground := "#f8f8f2"
	darkComment := "#6272a4"
	darkCyan := "#8be9fd"
	darkGreen := "#50fa7b"
	darkOrange := "#ffb86c"
	darkPink := "#ff79c6"
	darkPurple := "#bd93f9"
	darkRed := "#ff5555"
	darkYellow := "#f1fa8c"
	darkBorder := "#44475a"

	// Light mode approximation (Dracula is primarily a dark theme)
	lightBackground := "#f8f8f2"
	lightCurrentLine := "#e6e6e6"
	lightSelection := "#d8d8d8"
	lightForeground := "#282a36"
	lightComment := "#6272a4"
	lightCyan := "#0097a7"
	lightGreen := "#388e3c"
	lightOrange := "#f57c00"
	lightPink := "#d81b60"
	lightPurple := "#7e57c2"
	lightRed := "#e53935"
	lightYellow := "#fbc02d"
	lightBorder := "#d8d8d8"

	theme := &DraculaTheme{}

	// Base colors
	theme.PrimaryColor = Adaptive(darkPurple, lightPurple)
	theme.SecondaryColor = Adaptive(darkPink, lightPink)
	theme.AccentColor = Adaptive(darkCyan, lightCyan)

	// Status colors
	theme.ErrorColor = Adaptive(darkRed, lightRed)
	theme.WarningColor = Adaptive(darkOrange, lightOrange)
	theme.SuccessColor = Adaptive(darkGreen, lightGreen)
	theme.InfoColor = Adaptive(darkCyan, lightCyan)

	// Text colors
	theme.TextColor = Adaptive(darkForeground, lightForeground)
	theme.TextMutedColor = Adaptive(darkComment, lightComment)
	theme.TextEmphasizedColor = Adaptive(darkYellow, lightYellow)

	// Background colors
	theme.BackgroundColor = Adaptive(darkBackground, lightBackground)
	theme.BackgroundSecondaryColor = Adaptive(darkCurrentLine, lightCurrentLine)
	theme.BackgroundDarkerColor = Adaptive("#21222c", "#ffffff")

	// Border colors
	theme.BorderNormalColor = Adaptive(darkBorder, lightBorder)
	theme.BorderFocusedColor = Adaptive(darkPurple, lightPurple)
	theme.BorderDimColor = Adaptive(darkSelection, lightSelection)

	// Diff view colors
	theme.DiffAddedColor = Adaptive(darkGreen, lightGreen)
	theme.DiffRemovedColor = Adaptive(darkRed, lightRed)
	theme.DiffContextColor = Adaptive(darkComment, lightComment)
	theme.DiffHunkHeaderColor = Adaptive(darkPurple, lightPurple)
	theme.DiffHighlightAddedColor = Adaptive("#50fa7b", "#a5d6a7")
	theme.DiffHighlightRemovedColor = Adaptive("#ff5555", "#ef9a9a")
	theme.DiffAddedBgColor = Adaptive("#2c3b2c", "#e8f5e9")
	theme.DiffRemovedBgColor = Adaptive("#3b2c2c", "#ffebee")
	theme.DiffContextBgColor = Adaptive(darkBackground, lightBackground)
	theme.DiffLineNumberColor = Adaptive(darkComment, lightComment)
	theme.DiffAddedLineNumberBgColor = Adaptive("#253025", "#c8e6c9")
	theme.DiffRemovedLineNumberBgColor = Adaptive("#302525", "#ffcdd2")

	// Markdown colors
	theme.MarkdownTextColor = Adaptive(darkForeground, lightForeground)
	theme.MarkdownHeadingColor = Adaptive(darkPink, lightPink)
	theme.MarkdownLinkColor = Adaptive(darkPurple, lightPurple)
	theme.MarkdownLinkTextColor = Adaptive(darkCyan, lightCyan)
	theme.MarkdownCodeColor = Adaptive(darkGreen, lightGreen)
	theme.MarkdownBlockQuoteColor = Adaptive(darkYellow, lightYellow)
	theme.MarkdownEmphColor = Adaptive(darkYellow, lightYellow)
	theme.MarkdownStrongColor = Adaptive(darkOrange, lightOrange)
	theme.MarkdownHorizontalRuleColor = Adaptive(darkComment, lightComment)
	theme.MarkdownListItemColor = Adaptive(darkPurple, lightPurple)
	theme.MarkdownListEnumerationColor = Adaptive(darkCyan, lightCyan)
	theme.MarkdownImageColor = Adaptive(darkPurple, lightPurple)
	theme.MarkdownImageTextColor = Adaptive(darkCyan, lightCyan)
	theme.MarkdownCodeBlockColor = Adaptive(darkForeground, lightForeground)

	// Syntax highlighting colors
	theme.SyntaxCommentColor = Adaptive(darkComment, lightComment)
	theme.SyntaxKeywordColor = Adaptive(darkPink, lightPink)
	theme.SyntaxFunctionColor = Adaptive(darkGreen, lightGreen)
	theme.SyntaxVariableColor = Adaptive(darkOrange, lightOrange)
	theme.SyntaxStringColor = Adaptive(darkYellow, lightYellow)
	theme.SyntaxNumberColor = Adaptive(darkPurple, lightPurple)
	theme.SyntaxTypeColor = Adaptive(darkCyan, lightCyan)
	theme.SyntaxOperatorColor = Adaptive(darkPink, lightPink)
	theme.SyntaxPunctuationColor = Adaptive(darkForeground, lightForeground)

	return theme
}

func init() {
	// Register the Dracula theme with the theme manager
	RegisterTheme("dracula", NewDraculaTheme())
}
