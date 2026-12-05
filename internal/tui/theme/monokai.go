package theme

import ()

// MonokaiProTheme implements the Theme interface with Monokai Pro colors.
// It provides both dark and light variants.
type MonokaiProTheme struct {
	BaseTheme
}

// NewMonokaiProTheme creates a new instance of the Monokai Pro theme.
func NewMonokaiProTheme() *MonokaiProTheme {
	// Monokai Pro color palette (dark mode)
	darkBackground := "#2d2a2e"
	darkCurrentLine := "#403e41"
	darkSelection := "#5b595c"
	darkForeground := "#fcfcfa"
	darkComment := "#727072"
	darkRed := "#ff6188"
	darkOrange := "#fc9867"
	darkYellow := "#ffd866"
	darkGreen := "#a9dc76"
	darkCyan := "#78dce8"
	darkBlue := "#ab9df2"
	darkPurple := "#ab9df2"
	darkBorder := "#403e41"

	// Light mode colors (adapted from dark)
	lightBackground := "#fafafa"
	lightCurrentLine := "#f0f0f0"
	lightSelection := "#e5e5e6"
	lightForeground := "#2d2a2e"
	lightComment := "#939293"
	lightRed := "#f92672"
	lightOrange := "#fd971f"
	lightYellow := "#e6db74"
	lightGreen := "#9bca65"
	lightCyan := "#66d9ef"
	lightBlue := "#7e75db"
	lightPurple := "#ae81ff"
	lightBorder := "#d3d3d3"

	theme := &MonokaiProTheme{}

	// Base colors
	theme.PrimaryColor = Adaptive(darkCyan, lightCyan)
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
	theme.BackgroundDarkerColor = Adaptive("#221f22", "#ffffff")

	// Border colors
	theme.BorderNormalColor = Adaptive(darkBorder, lightBorder)
	theme.BorderFocusedColor = Adaptive(darkCyan, lightCyan)
	theme.BorderDimColor = Adaptive(darkSelection, lightSelection)

	// Diff view colors
	theme.DiffAddedColor = Adaptive("#a9dc76", "#9bca65")
	theme.DiffRemovedColor = Adaptive("#ff6188", "#f92672")
	theme.DiffContextColor = Adaptive("#a0a0a0", "#757575")
	theme.DiffHunkHeaderColor = Adaptive("#a0a0a0", "#757575")
	theme.DiffHighlightAddedColor = Adaptive("#c2e7a9", "#c5e0b4")
	theme.DiffHighlightRemovedColor = Adaptive("#ff8ca6", "#ffb3c8")
	theme.DiffAddedBgColor = Adaptive("#3a4a35", "#e8f5e9")
	theme.DiffRemovedBgColor = Adaptive("#4a3439", "#ffebee")
	theme.DiffContextBgColor = Adaptive(darkBackground, lightBackground)
	theme.DiffLineNumberColor = Adaptive("#888888", "#9e9e9e")
	theme.DiffAddedLineNumberBgColor = Adaptive("#2d3a28", "#c8e6c9")
	theme.DiffRemovedLineNumberBgColor = Adaptive("#3d2a2e", "#ffcdd2")

	// Markdown colors
	theme.MarkdownTextColor = Adaptive(darkForeground, lightForeground)
	theme.MarkdownHeadingColor = Adaptive(darkPurple, lightPurple)
	theme.MarkdownLinkColor = Adaptive(darkCyan, lightCyan)
	theme.MarkdownLinkTextColor = Adaptive(darkBlue, lightBlue)
	theme.MarkdownCodeColor = Adaptive(darkGreen, lightGreen)
	theme.MarkdownBlockQuoteColor = Adaptive(darkYellow, lightYellow)
	theme.MarkdownEmphColor = Adaptive(darkYellow, lightYellow)
	theme.MarkdownStrongColor = Adaptive(darkOrange, lightOrange)
	theme.MarkdownHorizontalRuleColor = Adaptive(darkComment, lightComment)
	theme.MarkdownListItemColor = Adaptive(darkCyan, lightCyan)
	theme.MarkdownListEnumerationColor = Adaptive(darkBlue, lightBlue)
	theme.MarkdownImageColor = Adaptive(darkCyan, lightCyan)
	theme.MarkdownImageTextColor = Adaptive(darkBlue, lightBlue)
	theme.MarkdownCodeBlockColor = Adaptive(darkForeground, lightForeground)

	// Syntax highlighting colors
	theme.SyntaxCommentColor = Adaptive(darkComment, lightComment)
	theme.SyntaxKeywordColor = Adaptive(darkRed, lightRed)
	theme.SyntaxFunctionColor = Adaptive(darkGreen, lightGreen)
	theme.SyntaxVariableColor = Adaptive(darkForeground, lightForeground)
	theme.SyntaxStringColor = Adaptive(darkYellow, lightYellow)
	theme.SyntaxNumberColor = Adaptive(darkPurple, lightPurple)
	theme.SyntaxTypeColor = Adaptive(darkBlue, lightBlue)
	theme.SyntaxOperatorColor = Adaptive(darkCyan, lightCyan)
	theme.SyntaxPunctuationColor = Adaptive(darkForeground, lightForeground)

	return theme
}

func init() {
	// Register the Monokai Pro theme with the theme manager
	RegisterTheme("monokai", NewMonokaiProTheme())
}
