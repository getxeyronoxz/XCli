package theme

import ()

// Flexoki color palette constants
const (
	// Base colors
	flexokiPaper   = "#FFFCF0" // Paper (lightest)
	flexokiBase50  = "#F2F0E5" // bg-2 (light)
	flexokiBase100 = "#E6E4D9" // ui (light)
	flexokiBase150 = "#DAD8CE" // ui-2 (light)
	flexokiBase200 = "#CECDC3" // ui-3 (light)
	flexokiBase300 = "#B7B5AC" // tx-3 (light)
	flexokiBase500 = "#878580" // tx-2 (light)
	flexokiBase600 = "#6F6E69" // tx (light)
	flexokiBase700 = "#575653" // tx-3 (dark)
	flexokiBase800 = "#403E3C" // ui-3 (dark)
	flexokiBase850 = "#343331" // ui-2 (dark)
	flexokiBase900 = "#282726" // ui (dark)
	flexokiBase950 = "#1C1B1A" // bg-2 (dark)
	flexokiBlack   = "#100F0F" // bg (darkest)

	// Accent colors - Light theme (600)
	flexokiRed600     = "#AF3029"
	flexokiOrange600  = "#BC5215"
	flexokiYellow600  = "#AD8301"
	flexokiGreen600   = "#66800B"
	flexokiCyan600    = "#24837B"
	flexokiBlue600    = "#205EA6"
	flexokiPurple600  = "#5E409D"
	flexokiMagenta600 = "#A02F6F"

	// Accent colors - Dark theme (400)
	flexokiRed400     = "#D14D41"
	flexokiOrange400  = "#DA702C"
	flexokiYellow400  = "#D0A215"
	flexokiGreen400   = "#879A39"
	flexokiCyan400    = "#3AA99F"
	flexokiBlue400    = "#4385BE"
	flexokiPurple400  = "#8B7EC8"
	flexokiMagenta400 = "#CE5D97"
)

// FlexokiTheme implements the Theme interface with Flexoki colors.
// It provides both dark and light variants.
type FlexokiTheme struct {
	BaseTheme
}

// NewFlexokiTheme creates a new instance of the Flexoki theme.
func NewFlexokiTheme() *FlexokiTheme {
	theme := &FlexokiTheme{}

	// Base colors
	theme.PrimaryColor = Adaptive(flexokiBlue400, flexokiBlue600)
	theme.SecondaryColor = Adaptive(flexokiPurple400, flexokiPurple600)
	theme.AccentColor = Adaptive(flexokiOrange400, flexokiOrange600)

	// Status colors
	theme.ErrorColor = Adaptive(flexokiRed400, flexokiRed600)
	theme.WarningColor = Adaptive(flexokiYellow400, flexokiYellow600)
	theme.SuccessColor = Adaptive(flexokiGreen400, flexokiGreen600)
	theme.InfoColor = Adaptive(flexokiCyan400, flexokiCyan600)

	// Text colors
	theme.TextColor = Adaptive(flexokiBase300, flexokiBase600)
	theme.TextMutedColor = Adaptive(flexokiBase700, flexokiBase500)
	theme.TextEmphasizedColor = Adaptive(flexokiYellow400, flexokiYellow600)

	// Background colors
	theme.BackgroundColor = Adaptive(flexokiBlack, flexokiPaper)
	theme.BackgroundSecondaryColor = Adaptive(flexokiBase950, flexokiBase50)
	theme.BackgroundDarkerColor = Adaptive(flexokiBase900, flexokiBase100)

	// Border colors
	theme.BorderNormalColor = Adaptive(flexokiBase900, flexokiBase100)
	theme.BorderFocusedColor = Adaptive(flexokiBlue400, flexokiBlue600)
	theme.BorderDimColor = Adaptive(flexokiBase850, flexokiBase150)

	// Diff view colors
	theme.DiffAddedColor = Adaptive(flexokiGreen400, flexokiGreen600)
	theme.DiffRemovedColor = Adaptive(flexokiRed400, flexokiRed600)
	theme.DiffContextColor = Adaptive(flexokiBase700, flexokiBase500)
	theme.DiffHunkHeaderColor = Adaptive(flexokiBase700, flexokiBase500)
	theme.DiffHighlightAddedColor = Adaptive(flexokiGreen400, flexokiGreen600)
	theme.DiffHighlightRemovedColor = Adaptive(flexokiRed400, flexokiRed600)
	theme.DiffAddedBgColor = Adaptive("#1D2419", "#EFF2E2")
	theme.DiffRemovedBgColor = Adaptive("#241919", "#F2E2E2")
	theme.DiffContextBgColor = Adaptive(flexokiBlack, flexokiPaper)
	theme.DiffLineNumberColor = Adaptive(flexokiBase700, flexokiBase500)
	theme.DiffAddedLineNumberBgColor = Adaptive("#1A2017", "#E5EBD9")
	theme.DiffRemovedLineNumberBgColor = Adaptive("#201717", "#EBD9D9")

	// Markdown colors
	theme.MarkdownTextColor = Adaptive(flexokiBase300, flexokiBase600)
	theme.MarkdownHeadingColor = Adaptive(flexokiYellow400, flexokiYellow600)
	theme.MarkdownLinkColor = Adaptive(flexokiCyan400, flexokiCyan600)
	theme.MarkdownLinkTextColor = Adaptive(flexokiMagenta400, flexokiMagenta600)
	theme.MarkdownCodeColor = Adaptive(flexokiGreen400, flexokiGreen600)
	theme.MarkdownBlockQuoteColor = Adaptive(flexokiCyan400, flexokiCyan600)
	theme.MarkdownEmphColor = Adaptive(flexokiYellow400, flexokiYellow600)
	theme.MarkdownStrongColor = Adaptive(flexokiOrange400, flexokiOrange600)
	theme.MarkdownHorizontalRuleColor = Adaptive(flexokiBase800, flexokiBase200)
	theme.MarkdownListItemColor = Adaptive(flexokiBlue400, flexokiBlue600)
	theme.MarkdownListEnumerationColor = Adaptive(flexokiBlue400, flexokiBlue600)
	theme.MarkdownImageColor = Adaptive(flexokiPurple400, flexokiPurple600)
	theme.MarkdownImageTextColor = Adaptive(flexokiMagenta400, flexokiMagenta600)
	theme.MarkdownCodeBlockColor = Adaptive(flexokiBase300, flexokiBase600)

	// Syntax highlighting colors (based on Flexoki's mappings)
	theme.SyntaxCommentColor = Adaptive(flexokiBase700, flexokiBase300)
	theme.SyntaxKeywordColor = Adaptive(flexokiGreen400, flexokiGreen600)
	theme.SyntaxFunctionColor = Adaptive(flexokiOrange400, flexokiOrange600)
	theme.SyntaxVariableColor = Adaptive(flexokiBlue400, flexokiBlue600)
	theme.SyntaxStringColor = Adaptive(flexokiCyan400, flexokiCyan600)
	theme.SyntaxNumberColor = Adaptive(flexokiPurple400, flexokiPurple600)
	theme.SyntaxTypeColor = Adaptive(flexokiYellow400, flexokiYellow600)
	theme.SyntaxOperatorColor = Adaptive(flexokiBase500, flexokiBase500)
	theme.SyntaxPunctuationColor = Adaptive(flexokiBase500, flexokiBase500)

	return theme
}

func init() {
	// Register the Flexoki theme with the theme manager
	RegisterTheme("flexoki", NewFlexokiTheme())
}
