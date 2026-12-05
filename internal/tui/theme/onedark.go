package theme

import ()

// OneDarkTheme implements the Theme interface with Atom's One Dark colors.
// It provides both dark and light variants.
type OneDarkTheme struct {
	BaseTheme
}

// NewOneDarkTheme creates a new instance of the One Dark theme.
func NewOneDarkTheme() *OneDarkTheme {
	// One Dark color palette
	// Dark mode colors from Atom One Dark
	darkBackground := "#282c34"
	darkCurrentLine := "#2c313c"
	darkSelection := "#3e4451"
	darkForeground := "#abb2bf"
	darkComment := "#5c6370"
	darkRed := "#e06c75"
	darkOrange := "#d19a66"
	darkYellow := "#e5c07b"
	darkGreen := "#98c379"
	darkCyan := "#56b6c2"
	darkBlue := "#61afef"
	darkPurple := "#c678dd"
	darkBorder := "#3b4048"

	// Light mode colors from Atom One Light
	lightBackground := "#fafafa"
	lightCurrentLine := "#f0f0f0"
	lightSelection := "#e5e5e6"
	lightForeground := "#383a42"
	lightComment := "#a0a1a7"
	lightRed := "#e45649"
	lightOrange := "#da8548"
	lightYellow := "#c18401"
	lightGreen := "#50a14f"
	lightCyan := "#0184bc"
	lightBlue := "#4078f2"
	lightPurple := "#a626a4"
	lightBorder := "#d3d3d3"

	theme := &OneDarkTheme{}

	// Base colors
	theme.PrimaryColor = Adaptive(darkBlue, lightBlue)
	theme.SecondaryColor = Adaptive(darkPurple, lightPurple)
	theme.AccentColor = Adaptive(darkOrange, lightOrange)

	// Status colors
	theme.ErrorColor = Adaptive(darkRed, lightRed)
	theme.WarningColor = Adaptive(darkOrange, lightOrange)
	theme.SuccessColor = Adaptive(darkGreen, lightGreen)
	theme.InfoColor = Adaptive(darkBlue, lightBlue)

	// Text colors
	theme.TextColor = Adaptive(darkForeground, lightForeground)
	theme.TextMutedColor = Adaptive(darkComment, lightComment)
	theme.TextEmphasizedColor = Adaptive(darkYellow, lightYellow)

	// Background colors
	theme.BackgroundColor = Adaptive(darkBackground, lightBackground)
	theme.BackgroundSecondaryColor = Adaptive(darkCurrentLine, lightCurrentLine)
	theme.BackgroundDarkerColor = Adaptive("#21252b", "#ffffff")

	// Border colors
	theme.BorderNormalColor = Adaptive(darkBorder, lightBorder)
	theme.BorderFocusedColor = Adaptive(darkBlue, lightBlue)
	theme.BorderDimColor = Adaptive(darkSelection, lightSelection)

	// Diff view colors
	theme.DiffAddedColor = Adaptive("#478247", "#2E7D32")
	theme.DiffRemovedColor = Adaptive("#7C4444", "#C62828")
	theme.DiffContextColor = Adaptive("#a0a0a0", "#757575")
	theme.DiffHunkHeaderColor = Adaptive("#a0a0a0", "#757575")
	theme.DiffHighlightAddedColor = Adaptive("#DAFADA", "#A5D6A7")
	theme.DiffHighlightRemovedColor = Adaptive("#FADADD", "#EF9A9A")
	theme.DiffAddedBgColor = Adaptive("#303A30", "#E8F5E9")
	theme.DiffRemovedBgColor = Adaptive("#3A3030", "#FFEBEE")
	theme.DiffContextBgColor = Adaptive(darkBackground, lightBackground)
	theme.DiffLineNumberColor = Adaptive("#888888", "#9E9E9E")
	theme.DiffAddedLineNumberBgColor = Adaptive("#293229", "#C8E6C9")
	theme.DiffRemovedLineNumberBgColor = Adaptive("#332929", "#FFCDD2")

	// Markdown colors
	theme.MarkdownTextColor = Adaptive(darkForeground, lightForeground)
	theme.MarkdownHeadingColor = Adaptive(darkPurple, lightPurple)
	theme.MarkdownLinkColor = Adaptive(darkBlue, lightBlue)
	theme.MarkdownLinkTextColor = Adaptive(darkCyan, lightCyan)
	theme.MarkdownCodeColor = Adaptive(darkGreen, lightGreen)
	theme.MarkdownBlockQuoteColor = Adaptive(darkYellow, lightYellow)
	theme.MarkdownEmphColor = Adaptive(darkYellow, lightYellow)
	theme.MarkdownStrongColor = Adaptive(darkOrange, lightOrange)
	theme.MarkdownHorizontalRuleColor = Adaptive(darkComment, lightComment)
	theme.MarkdownListItemColor = Adaptive(darkBlue, lightBlue)
	theme.MarkdownListEnumerationColor = Adaptive(darkCyan, lightCyan)
	theme.MarkdownImageColor = Adaptive(darkBlue, lightBlue)
	theme.MarkdownImageTextColor = Adaptive(darkCyan, lightCyan)
	theme.MarkdownCodeBlockColor = Adaptive(darkForeground, lightForeground)

	// Syntax highlighting colors
	theme.SyntaxCommentColor = Adaptive(darkComment, lightComment)
	theme.SyntaxKeywordColor = Adaptive(darkPurple, lightPurple)
	theme.SyntaxFunctionColor = Adaptive(darkBlue, lightBlue)
	theme.SyntaxVariableColor = Adaptive(darkRed, lightRed)
	theme.SyntaxStringColor = Adaptive(darkGreen, lightGreen)
	theme.SyntaxNumberColor = Adaptive(darkOrange, lightOrange)
	theme.SyntaxTypeColor = Adaptive(darkYellow, lightYellow)
	theme.SyntaxOperatorColor = Adaptive(darkCyan, lightCyan)
	theme.SyntaxPunctuationColor = Adaptive(darkForeground, lightForeground)

	return theme
}

func init() {
	// Register the One Dark theme with the theme manager
	RegisterTheme("onedark", NewOneDarkTheme())
}
