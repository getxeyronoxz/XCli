package theme

import ()

// Gruvbox color palette constants
const (
	// Dark theme colors
	gruvboxDarkBg0          = "#282828"
	gruvboxDarkBg0Soft      = "#32302f"
	gruvboxDarkBg1          = "#3c3836"
	gruvboxDarkBg2          = "#504945"
	gruvboxDarkBg3          = "#665c54"
	gruvboxDarkBg4          = "#7c6f64"
	gruvboxDarkFg0          = "#fbf1c7"
	gruvboxDarkFg1          = "#ebdbb2"
	gruvboxDarkFg2          = "#d5c4a1"
	gruvboxDarkFg3          = "#bdae93"
	gruvboxDarkFg4          = "#a89984"
	gruvboxDarkGray         = "#928374"
	gruvboxDarkRed          = "#cc241d"
	gruvboxDarkRedBright    = "#fb4934"
	gruvboxDarkGreen        = "#98971a"
	gruvboxDarkGreenBright  = "#b8bb26"
	gruvboxDarkYellow       = "#d79921"
	gruvboxDarkYellowBright = "#fabd2f"
	gruvboxDarkBlue         = "#458588"
	gruvboxDarkBlueBright   = "#83a598"
	gruvboxDarkPurple       = "#b16286"
	gruvboxDarkPurpleBright = "#d3869b"
	gruvboxDarkAqua         = "#689d6a"
	gruvboxDarkAquaBright   = "#8ec07c"
	gruvboxDarkOrange       = "#d65d0e"
	gruvboxDarkOrangeBright = "#fe8019"

	// Light theme colors
	gruvboxLightBg0          = "#fbf1c7"
	gruvboxLightBg0Soft      = "#f2e5bc"
	gruvboxLightBg1          = "#ebdbb2"
	gruvboxLightBg2          = "#d5c4a1"
	gruvboxLightBg3          = "#bdae93"
	gruvboxLightBg4          = "#a89984"
	gruvboxLightFg0          = "#282828"
	gruvboxLightFg1          = "#3c3836"
	gruvboxLightFg2          = "#504945"
	gruvboxLightFg3          = "#665c54"
	gruvboxLightFg4          = "#7c6f64"
	gruvboxLightGray         = "#928374"
	gruvboxLightRed          = "#9d0006"
	gruvboxLightRedBright    = "#cc241d"
	gruvboxLightGreen        = "#79740e"
	gruvboxLightGreenBright  = "#98971a"
	gruvboxLightYellow       = "#b57614"
	gruvboxLightYellowBright = "#d79921"
	gruvboxLightBlue         = "#076678"
	gruvboxLightBlueBright   = "#458588"
	gruvboxLightPurple       = "#8f3f71"
	gruvboxLightPurpleBright = "#b16286"
	gruvboxLightAqua         = "#427b58"
	gruvboxLightAquaBright   = "#689d6a"
	gruvboxLightOrange       = "#af3a03"
	gruvboxLightOrangeBright = "#d65d0e"
)

// GruvboxTheme implements the Theme interface with Gruvbox colors.
// It provides both dark and light variants.
type GruvboxTheme struct {
	BaseTheme
}

// NewGruvboxTheme creates a new instance of the Gruvbox theme.
func NewGruvboxTheme() *GruvboxTheme {
	theme := &GruvboxTheme{}

	// Base colors
	theme.PrimaryColor = Adaptive(gruvboxDarkBlueBright, gruvboxLightBlueBright)
	theme.SecondaryColor = Adaptive(gruvboxDarkPurpleBright, gruvboxLightPurpleBright)
	theme.AccentColor = Adaptive(gruvboxDarkOrangeBright, gruvboxLightOrangeBright)

	// Status colors
	theme.ErrorColor = Adaptive(gruvboxDarkRedBright, gruvboxLightRedBright)
	theme.WarningColor = Adaptive(gruvboxDarkYellowBright, gruvboxLightYellowBright)
	theme.SuccessColor = Adaptive(gruvboxDarkGreenBright, gruvboxLightGreenBright)
	theme.InfoColor = Adaptive(gruvboxDarkBlueBright, gruvboxLightBlueBright)

	// Text colors
	theme.TextColor = Adaptive(gruvboxDarkFg1, gruvboxLightFg1)
	theme.TextMutedColor = Adaptive(gruvboxDarkFg4, gruvboxLightFg4)
	theme.TextEmphasizedColor = Adaptive(gruvboxDarkYellowBright, gruvboxLightYellowBright)

	// Background colors
	theme.BackgroundColor = Adaptive(gruvboxDarkBg0, gruvboxLightBg0)
	theme.BackgroundSecondaryColor = Adaptive(gruvboxDarkBg1, gruvboxLightBg1)
	theme.BackgroundDarkerColor = Adaptive(gruvboxDarkBg0Soft, gruvboxLightBg0Soft)

	// Border colors
	theme.BorderNormalColor = Adaptive(gruvboxDarkBg2, gruvboxLightBg2)
	theme.BorderFocusedColor = Adaptive(gruvboxDarkBlueBright, gruvboxLightBlueBright)
	theme.BorderDimColor = Adaptive(gruvboxDarkBg1, gruvboxLightBg1)

	// Diff view colors
	theme.DiffAddedColor = Adaptive(gruvboxDarkGreenBright, gruvboxLightGreenBright)
	theme.DiffRemovedColor = Adaptive(gruvboxDarkRedBright, gruvboxLightRedBright)
	theme.DiffContextColor = Adaptive(gruvboxDarkFg4, gruvboxLightFg4)
	theme.DiffHunkHeaderColor = Adaptive(gruvboxDarkFg3, gruvboxLightFg3)
	theme.DiffHighlightAddedColor = Adaptive(gruvboxDarkGreenBright, gruvboxLightGreenBright)
	theme.DiffHighlightRemovedColor = Adaptive(gruvboxDarkRedBright, gruvboxLightRedBright)
	theme.DiffAddedBgColor = Adaptive("#3C4C3C", "#E8F5E9")
	theme.DiffRemovedBgColor = Adaptive("#4C3C3C", "#FFEBEE")
	theme.DiffContextBgColor = Adaptive(gruvboxDarkBg0, gruvboxLightBg0)
	theme.DiffLineNumberColor = Adaptive(gruvboxDarkFg4, gruvboxLightFg4)
	theme.DiffAddedLineNumberBgColor = Adaptive("#32432F", "#C8E6C9")
	theme.DiffRemovedLineNumberBgColor = Adaptive("#43322F", "#FFCDD2")

	// Markdown colors
	theme.MarkdownTextColor = Adaptive(gruvboxDarkFg1, gruvboxLightFg1)
	theme.MarkdownHeadingColor = Adaptive(gruvboxDarkYellowBright, gruvboxLightYellowBright)
	theme.MarkdownLinkColor = Adaptive(gruvboxDarkBlueBright, gruvboxLightBlueBright)
	theme.MarkdownLinkTextColor = Adaptive(gruvboxDarkAquaBright, gruvboxLightAquaBright)
	theme.MarkdownCodeColor = Adaptive(gruvboxDarkGreenBright, gruvboxLightGreenBright)
	theme.MarkdownBlockQuoteColor = Adaptive(gruvboxDarkAquaBright, gruvboxLightAquaBright)
	theme.MarkdownEmphColor = Adaptive(gruvboxDarkYellowBright, gruvboxLightYellowBright)
	theme.MarkdownStrongColor = Adaptive(gruvboxDarkOrangeBright, gruvboxLightOrangeBright)
	theme.MarkdownHorizontalRuleColor = Adaptive(gruvboxDarkBg3, gruvboxLightBg3)
	theme.MarkdownListItemColor = Adaptive(gruvboxDarkBlueBright, gruvboxLightBlueBright)
	theme.MarkdownListEnumerationColor = Adaptive(gruvboxDarkBlueBright, gruvboxLightBlueBright)
	theme.MarkdownImageColor = Adaptive(gruvboxDarkPurpleBright, gruvboxLightPurpleBright)
	theme.MarkdownImageTextColor = Adaptive(gruvboxDarkAquaBright, gruvboxLightAquaBright)
	theme.MarkdownCodeBlockColor = Adaptive(gruvboxDarkFg1, gruvboxLightFg1)

	// Syntax highlighting colors
	theme.SyntaxCommentColor = Adaptive(gruvboxDarkGray, gruvboxLightGray)
	theme.SyntaxKeywordColor = Adaptive(gruvboxDarkRedBright, gruvboxLightRedBright)
	theme.SyntaxFunctionColor = Adaptive(gruvboxDarkGreenBright, gruvboxLightGreenBright)
	theme.SyntaxVariableColor = Adaptive(gruvboxDarkBlueBright, gruvboxLightBlueBright)
	theme.SyntaxStringColor = Adaptive(gruvboxDarkYellowBright, gruvboxLightYellowBright)
	theme.SyntaxNumberColor = Adaptive(gruvboxDarkPurpleBright, gruvboxLightPurpleBright)
	theme.SyntaxTypeColor = Adaptive(gruvboxDarkYellow, gruvboxLightYellow)
	theme.SyntaxOperatorColor = Adaptive(gruvboxDarkAquaBright, gruvboxLightAquaBright)
	theme.SyntaxPunctuationColor = Adaptive(gruvboxDarkFg1, gruvboxLightFg1)

	return theme
}

func init() {
	// Register the Gruvbox theme with the theme manager
	RegisterTheme("gruvbox", NewGruvboxTheme())
}
