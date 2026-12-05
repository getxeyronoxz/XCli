package theme

import ()

// TronTheme implements the Theme interface with Tron-inspired colors.
// It provides both dark and light variants, though Tron is primarily a dark theme.
type TronTheme struct {
	BaseTheme
}

// NewTronTheme creates a new instance of the Tron theme.
func NewTronTheme() *TronTheme {
	// Tron color palette
	// Inspired by the Tron movie's neon aesthetic
	darkBackground := "#0c141f"
	darkCurrentLine := "#1a2633"
	darkSelection := "#1a2633"
	darkForeground := "#caf0ff"
	darkComment := "#4d6b87"
	darkCyan := "#00d9ff"
	darkBlue := "#007fff"
	darkOrange := "#ff9000"
	darkPink := "#ff00a0"
	darkPurple := "#b73fff"
	darkRed := "#ff3333"
	darkYellow := "#ffcc00"
	darkGreen := "#00ff8f"
	darkBorder := "#1a2633"

	// Light mode approximation
	lightBackground := "#f0f8ff"
	lightCurrentLine := "#e0f0ff"
	lightSelection := "#d0e8ff"
	lightForeground := "#0c141f"
	lightComment := "#4d6b87"
	lightCyan := "#0097b3"
	lightBlue := "#0066cc"
	lightOrange := "#cc7300"
	lightPink := "#cc0080"
	lightPurple := "#9932cc"
	lightRed := "#cc2929"
	lightYellow := "#cc9900"
	lightGreen := "#00cc72"
	lightBorder := "#d0e8ff"

	theme := &TronTheme{}

	// Base colors
	theme.PrimaryColor = Adaptive(darkCyan, lightCyan)
	theme.SecondaryColor = Adaptive(darkBlue, lightBlue)
	theme.AccentColor = Adaptive(darkOrange, lightOrange)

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
	theme.BackgroundDarkerColor = Adaptive("#070d14", "#ffffff")

	// Border colors
	theme.BorderNormalColor = Adaptive(darkBorder, lightBorder)
	theme.BorderFocusedColor = Adaptive(darkCyan, lightCyan)
	theme.BorderDimColor = Adaptive(darkSelection, lightSelection)

	// Diff view colors
	theme.DiffAddedColor = Adaptive(darkGreen, lightGreen)
	theme.DiffRemovedColor = Adaptive(darkRed, lightRed)
	theme.DiffContextColor = Adaptive(darkComment, lightComment)
	theme.DiffHunkHeaderColor = Adaptive(darkBlue, lightBlue)
	theme.DiffHighlightAddedColor = Adaptive("#00ff8f", "#a5d6a7")
	theme.DiffHighlightRemovedColor = Adaptive("#ff3333", "#ef9a9a")
	theme.DiffAddedBgColor = Adaptive("#0a2a1a", "#e8f5e9")
	theme.DiffRemovedBgColor = Adaptive("#2a0a0a", "#ffebee")
	theme.DiffContextBgColor = Adaptive(darkBackground, lightBackground)
	theme.DiffLineNumberColor = Adaptive(darkComment, lightComment)
	theme.DiffAddedLineNumberBgColor = Adaptive("#082015", "#c8e6c9")
	theme.DiffRemovedLineNumberBgColor = Adaptive("#200808", "#ffcdd2")

	// Markdown colors
	theme.MarkdownTextColor = Adaptive(darkForeground, lightForeground)
	theme.MarkdownHeadingColor = Adaptive(darkCyan, lightCyan)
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
	theme.SyntaxKeywordColor = Adaptive(darkCyan, lightCyan)
	theme.SyntaxFunctionColor = Adaptive(darkGreen, lightGreen)
	theme.SyntaxVariableColor = Adaptive(darkOrange, lightOrange)
	theme.SyntaxStringColor = Adaptive(darkYellow, lightYellow)
	theme.SyntaxNumberColor = Adaptive(darkBlue, lightBlue)
	theme.SyntaxTypeColor = Adaptive(darkPurple, lightPurple)
	theme.SyntaxOperatorColor = Adaptive(darkPink, lightPink)
	theme.SyntaxPunctuationColor = Adaptive(darkForeground, lightForeground)

	return theme
}

func init() {
	// Register the Tron theme with the theme manager
	RegisterTheme("tron", NewTronTheme())
}
