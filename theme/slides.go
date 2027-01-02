package theme

// SlideStyles is the look of a slide deck (package slides) that the tokens do not say:
// its type scale and its space. Colours, faces and icons come from the theme's own
// tokens. Lengths are canvas units, a slide being 1280 × 720 of them at any size it is
// shown at, so no UI scale applies to them.
//
// **invariant:** zero means "use the default", which is a 16:9 page at the sizes print
// uses; populate only the values you want to override.
type SlideStyles struct {
	// TextSize is the em of a slide's text. Default 21⅓: 16 points on a page 960 points
	// wide. Headings follow it.
	TextSize float64
	// CalloutTextSize is the em of the text in a callout. Default 16.
	CalloutTextSize float64

	// TextStyles overrides the document roles on a slide, field by field: Rem over
	// TextSize, Weight, LineSpacing, FontFamily, Family, Color, and SpaceBefore and
	// SpaceAfter in canvas units. They do not follow Tokens.EditorTextStyles, whose
	// sizes are for a page that is read up close.
	TextStyles [editorTextStyleVariantCount]TextStyle
	// BlockSpacing overrides the space around and inside blocks, in canvas units.
	BlockSpacing EditorBlockSpacing

	// Padding is the space between the slide's edge and its text. Default 42.
	Padding float64
	// LeadGap is the space between the text over the columns and the columns, and
	// ColumnGap that between two columns. Default 40 each.
	LeadGap   float64
	ColumnGap float64
	// PictureMaxHeight is how tall a picture in the text is at most. Default 440.
	PictureMaxHeight float64
	// Radius rounds quotes, magnified regions and spotlights. Default 4.
	Radius float64

	// SpotlightOpacity is how dark a spotlight makes the rest of the slide, 0 to 1.
	// Default 0.65.
	SpotlightOpacity float64
}
