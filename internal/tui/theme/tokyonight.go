package theme

import ()

// TokyoNightTheme implements the Theme interface with Tokyo Night colors.
// It provides both dark and light variants.
type TokyoNightTheme struct {
	BaseTheme
}

// NewTokyoNightTheme creates a new instance of the Tokyo Night theme.
func NewTokyoNightTheme() *TokyoNightTheme {
	// Tokyo Night color palette
	// Dark mode colors
	darkBackground := "#222436"
	darkCurrentLine := "#1e2030"
	darkSelection := "#2f334d"
	darkForeground := "#c8d3f5"
	darkComment := "#636da6"
	darkRed := "#ff757f"
	darkOrange := "#ff966c"
	darkYellow := "#ffc777"
	darkGreen := "#c3e88d"
	darkCyan := "#86e1fc"
	darkBlue := "#82aaff"
	darkPurple := "#c099ff"
	darkBorder := "#3b4261"

	// Light mode colors (Tokyo Night Day)
	lightBackground := "#e1e2e7"
	lightCurrentLine := "#d5d6db"
	lightSelection := "#c8c9ce"
	lightForeground := "#3760bf"
	lightComment := "#848cb5"
	lightRed := "#f52a65"
	lightOrange := "#b15c00"
	lightYellow := "#8c6c3e"
	lightGreen := "#587539"
	lightCyan := "#007197"
	lightBlue := "#2e7de9"
	lightPurple := "#9854f1"
	lightBorder := "#a8aecb"

	theme := &TokyoNightTheme{}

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
	theme.BackgroundDarkerColor = Adaptive("#191B29", "#f0f0f5")

	// Border colors
	theme.BorderNormalColor = Adaptive(darkBorder, lightBorder)
	theme.BorderFocusedColor = Adaptive(darkBlue, lightBlue)
	theme.BorderDimColor = Adaptive(darkSelection, lightSelection)

	// Diff view colors
	theme.DiffAddedColor = Adaptive("#4fd6be", "#1e725c")
	theme.DiffRemovedColor = Adaptive("#c53b53", "#c53b53")
	theme.DiffContextColor = Adaptive("#828bb8", "#7086b5")
	theme.DiffHunkHeaderColor = Adaptive("#828bb8", "#7086b5")
	theme.DiffHighlightAddedColor = Adaptive("#b8db87", "#4db380")
	theme.DiffHighlightRemovedColor = Adaptive("#e26a75", "#f52a65")
	theme.DiffAddedBgColor = Adaptive("#20303b", "#d5e5d5")
	theme.DiffRemovedBgColor = Adaptive("#37222c", "#f7d8db")
	theme.DiffContextBgColor = Adaptive(darkBackground, lightBackground)
	theme.DiffLineNumberColor = Adaptive("#545c7e", "#848cb5")
	theme.DiffAddedLineNumberBgColor = Adaptive("#1b2b34", "#c5d5c5")
	theme.DiffRemovedLineNumberBgColor = Adaptive("#2d1f26", "#e7c8cb")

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
	// Register the Tokyo Night theme with the theme manager
	RegisterTheme("tokyonight", NewTokyoNightTheme())
}
