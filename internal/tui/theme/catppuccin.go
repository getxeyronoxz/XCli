package theme

import (
	catppuccin "github.com/catppuccin/go"
)

// CatppuccinTheme implements the Theme interface with Catppuccin colors.
// It provides both dark (Mocha) and light (Latte) variants.
type CatppuccinTheme struct {
	BaseTheme
}

// NewCatppuccinTheme creates a new instance of the Catppuccin theme.
func NewCatppuccinTheme() *CatppuccinTheme {
	// Get the Catppuccin palettes
	mocha := catppuccin.Mocha
	latte := catppuccin.Latte

	theme := &CatppuccinTheme{}

	// Base colors
	theme.PrimaryColor = Adaptive(mocha.Blue().Hex, latte.Blue().Hex)
	theme.SecondaryColor = Adaptive(mocha.Mauve().Hex, latte.Mauve().Hex)
	theme.AccentColor = Adaptive(mocha.Peach().Hex, latte.Peach().Hex)

	// Status colors
	theme.ErrorColor = Adaptive(mocha.Red().Hex, latte.Red().Hex)
	theme.WarningColor = Adaptive(mocha.Peach().Hex, latte.Peach().Hex)
	theme.SuccessColor = Adaptive(mocha.Green().Hex, latte.Green().Hex)
	theme.InfoColor = Adaptive(mocha.Blue().Hex, latte.Blue().Hex)

	// Text colors
	theme.TextColor = Adaptive(mocha.Text().Hex, latte.Text().Hex)
	theme.TextMutedColor = Adaptive(mocha.Subtext0().Hex, latte.Subtext0().Hex)
	theme.TextEmphasizedColor = Adaptive(mocha.Lavender().Hex, latte.Lavender().Hex)

	// Background colors
	theme.BackgroundColor = Adaptive("#212121", "#EEEEEE")
	theme.BackgroundSecondaryColor = Adaptive("#2c2c2c", "#E0E0E0")
	theme.BackgroundDarkerColor = Adaptive("#181818", "#F5F5F5")

	// Border colors
	theme.BorderNormalColor = Adaptive("#4b4c5c", "#BDBDBD")
	theme.BorderFocusedColor = Adaptive(mocha.Blue().Hex, latte.Blue().Hex)
	theme.BorderDimColor = Adaptive(mocha.Surface0().Hex, latte.Surface0().Hex)

	// Diff view colors
	theme.DiffAddedColor = Adaptive("#478247", "#2E7D32")
	theme.DiffRemovedColor = Adaptive("#7C4444", "#C62828")
	theme.DiffContextColor = Adaptive("#a0a0a0", "#757575")
	theme.DiffHunkHeaderColor = Adaptive("#a0a0a0", "#757575")
	theme.DiffHighlightAddedColor = Adaptive("#DAFADA", "#A5D6A7")
	theme.DiffHighlightRemovedColor = Adaptive("#FADADD", "#EF9A9A")
	theme.DiffAddedBgColor = Adaptive("#303A30", "#E8F5E9")
	theme.DiffRemovedBgColor = Adaptive("#3A3030", "#FFEBEE")
	theme.DiffContextBgColor = Adaptive("#212121", "#F5F5F5")
	theme.DiffLineNumberColor = Adaptive("#888888", "#9E9E9E")
	theme.DiffAddedLineNumberBgColor = Adaptive("#293229", "#C8E6C9")
	theme.DiffRemovedLineNumberBgColor = Adaptive("#332929", "#FFCDD2")

	// Markdown colors
	theme.MarkdownTextColor = Adaptive(mocha.Text().Hex, latte.Text().Hex)
	theme.MarkdownHeadingColor = Adaptive(mocha.Mauve().Hex, latte.Mauve().Hex)
	theme.MarkdownLinkColor = Adaptive(mocha.Sky().Hex, latte.Sky().Hex)
	theme.MarkdownLinkTextColor = Adaptive(mocha.Pink().Hex, latte.Pink().Hex)
	theme.MarkdownCodeColor = Adaptive(mocha.Green().Hex, latte.Green().Hex)
	theme.MarkdownBlockQuoteColor = Adaptive(mocha.Yellow().Hex, latte.Yellow().Hex)
	theme.MarkdownEmphColor = Adaptive(mocha.Yellow().Hex, latte.Yellow().Hex)
	theme.MarkdownStrongColor = Adaptive(mocha.Peach().Hex, latte.Peach().Hex)
	theme.MarkdownHorizontalRuleColor = Adaptive(mocha.Overlay0().Hex, latte.Overlay0().Hex)
	theme.MarkdownListItemColor = Adaptive(mocha.Blue().Hex, latte.Blue().Hex)
	theme.MarkdownListEnumerationColor = Adaptive(mocha.Sky().Hex, latte.Sky().Hex)
	theme.MarkdownImageColor = Adaptive(mocha.Sapphire().Hex, latte.Sapphire().Hex)
	theme.MarkdownImageTextColor = Adaptive(mocha.Pink().Hex, latte.Pink().Hex)
	theme.MarkdownCodeBlockColor = Adaptive(mocha.Text().Hex, latte.Text().Hex)

	// Syntax highlighting colors
	theme.SyntaxCommentColor = Adaptive(mocha.Overlay1().Hex, latte.Overlay1().Hex)
	theme.SyntaxKeywordColor = Adaptive(mocha.Pink().Hex, latte.Pink().Hex)
	theme.SyntaxFunctionColor = Adaptive(mocha.Green().Hex, latte.Green().Hex)
	theme.SyntaxVariableColor = Adaptive(mocha.Sky().Hex, latte.Sky().Hex)
	theme.SyntaxStringColor = Adaptive(mocha.Yellow().Hex, latte.Yellow().Hex)
	theme.SyntaxNumberColor = Adaptive(mocha.Teal().Hex, latte.Teal().Hex)
	theme.SyntaxTypeColor = Adaptive(mocha.Sky().Hex, latte.Sky().Hex)
	theme.SyntaxOperatorColor = Adaptive(mocha.Pink().Hex, latte.Pink().Hex)
	theme.SyntaxPunctuationColor = Adaptive(mocha.Text().Hex, latte.Text().Hex)

	return theme
}

func init() {
	// Register the Catppuccin theme with the theme manager
	RegisterTheme("catppuccin", NewCatppuccinTheme())
}
