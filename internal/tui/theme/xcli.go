package theme

import ()

// XCliTheme implements the Theme interface with XCli brand colors.
// It provides both dark and light variants.
type XCliTheme struct {
	BaseTheme
}

// NewXCliTheme creates a new instance of the XCli theme.
func NewXCliTheme() *XCliTheme {
	// XCli color palette
	// Dark mode colors
	darkBackground := "#212121"
	darkCurrentLine := "#252525"
	darkSelection := "#303030"
	darkForeground := "#e0e0e0"
	darkComment := "#6a6a6a"
	darkPrimary := "#fab283"   // Primary orange/gold
	darkSecondary := "#5c9cf5" // Secondary blue
	darkAccent := "#9d7cd8"    // Accent purple
	darkRed := "#e06c75"       // Error red
	darkOrange := "#f5a742"    // Warning orange
	darkGreen := "#7fd88f"     // Success green
	darkCyan := "#56b6c2"      // Info cyan
	darkYellow := "#e5c07b"    // Emphasized text
	darkBorder := "#4b4c5c"    // Border color

	// Light mode colors
	lightBackground := "#f8f8f8"
	lightCurrentLine := "#f0f0f0"
	lightSelection := "#e5e5e6"
	lightForeground := "#2a2a2a"
	lightComment := "#8a8a8a"
	lightPrimary := "#3b7dd8"   // Primary blue
	lightSecondary := "#7b5bb6" // Secondary purple
	lightAccent := "#d68c27"    // Accent orange/gold
	lightRed := "#d1383d"       // Error red
	lightOrange := "#d68c27"    // Warning orange
	lightGreen := "#3d9a57"     // Success green
	lightCyan := "#318795"      // Info cyan
	lightYellow := "#b0851f"    // Emphasized text
	lightBorder := "#d3d3d3"    // Border color

	theme := &XCliTheme{}

	// Base colors
	theme.PrimaryColor = Adaptive(darkPrimary, lightPrimary)
	theme.SecondaryColor = Adaptive(darkSecondary, lightSecondary)
	theme.AccentColor = Adaptive(darkAccent, lightAccent)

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
	theme.BackgroundDarkerColor = Adaptive("#121212", "#ffffff")

	// Border colors
	theme.BorderNormalColor = Adaptive(darkBorder, lightBorder)
	theme.BorderFocusedColor = Adaptive(darkPrimary, lightPrimary)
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
	theme.MarkdownHeadingColor = Adaptive(darkSecondary, lightSecondary)
	theme.MarkdownLinkColor = Adaptive(darkPrimary, lightPrimary)
	theme.MarkdownLinkTextColor = Adaptive(darkCyan, lightCyan)
	theme.MarkdownCodeColor = Adaptive(darkGreen, lightGreen)
	theme.MarkdownBlockQuoteColor = Adaptive(darkYellow, lightYellow)
	theme.MarkdownEmphColor = Adaptive(darkYellow, lightYellow)
	theme.MarkdownStrongColor = Adaptive(darkAccent, lightAccent)
	theme.MarkdownHorizontalRuleColor = Adaptive(darkComment, lightComment)
	theme.MarkdownListItemColor = Adaptive(darkPrimary, lightPrimary)
	theme.MarkdownListEnumerationColor = Adaptive(darkCyan, lightCyan)
	theme.MarkdownImageColor = Adaptive(darkPrimary, lightPrimary)
	theme.MarkdownImageTextColor = Adaptive(darkCyan, lightCyan)
	theme.MarkdownCodeBlockColor = Adaptive(darkForeground, lightForeground)

	// Syntax highlighting colors
	theme.SyntaxCommentColor = Adaptive(darkComment, lightComment)
	theme.SyntaxKeywordColor = Adaptive(darkSecondary, lightSecondary)
	theme.SyntaxFunctionColor = Adaptive(darkPrimary, lightPrimary)
	theme.SyntaxVariableColor = Adaptive(darkRed, lightRed)
	theme.SyntaxStringColor = Adaptive(darkGreen, lightGreen)
	theme.SyntaxNumberColor = Adaptive(darkAccent, lightAccent)
	theme.SyntaxTypeColor = Adaptive(darkYellow, lightYellow)
	theme.SyntaxOperatorColor = Adaptive(darkCyan, lightCyan)
	theme.SyntaxPunctuationColor = Adaptive(darkForeground, lightForeground)

	return theme
}

func init() {
	// Register the XCli theme with the theme manager
	RegisterTheme("xcli", NewXCliTheme())
}
