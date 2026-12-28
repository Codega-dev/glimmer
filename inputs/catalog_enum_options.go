package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// Enum option lists for FieldEnum FieldSpecs, centralised so the choices live
// next to each other and a reused enum (WidgetColor, TextInputVariant, …) is
// listed once. Each entry's Value is the Go-typed enum value handed to Set; the
// Label is the prefix-stripped identifier (the shot slug / host label).
// Keep an option list in sync with its enum's const block — a new enum value
// needs a new option here for the screenshot sweep and host picker to see
// it.
var (
	buttonVariantOptions = []catalog.FieldOption{
		{Value: theme.ButtonFilled, Label: "Filled"},
		{Value: theme.ButtonOutlined, Label: "Outlined"},
		{Value: theme.ButtonElevated, Label: "Elevated"},
		{Value: theme.ButtonText, Label: "Text"},
		{Value: theme.ButtonTab, Label: "Tab"},
		{Value: theme.ButtonIcon, Label: "Icon"},
		{Value: theme.ButtonNav, Label: "Nav"},
		{Value: theme.ButtonClose, Label: "Close"},
	}
	buttonSizeOptions = []catalog.FieldOption{
		{Value: theme.ButtonSizeMedium, Label: "Medium"},
		{Value: theme.ButtonSizeSmall, Label: "Small"},
		{Value: theme.ButtonSizeLarge, Label: "Large"},
	}
	fabVariantOptions = []catalog.FieldOption{
		{Value: theme.FABSurface, Label: "Surface"},
		{Value: theme.FABPrimary, Label: "Primary"},
	}
	fabSizeOptions = []catalog.FieldOption{
		{Value: theme.FABSizeMedium, Label: "Medium"},
		{Value: theme.FABSizeSmall, Label: "Small"},
		{Value: theme.FABSizeLarge, Label: "Large"},
	}
	textInputVariantOptions = []catalog.FieldOption{
		{Value: theme.TextInputFilled, Label: "Filled"},
		{Value: theme.TextInputOutlined, Label: "Outlined"},
		{Value: theme.TextInputBare, Label: "Bare"},
	}
	textInputSizeOptions = []catalog.FieldOption{
		{Value: theme.TextInputSizeMedium, Label: "Medium"},
		{Value: theme.TextInputSizeSmall, Label: "Small"},
		{Value: theme.TextInputSizeLarge, Label: "Large"},
	}
	textInputTypeOptions = []catalog.FieldOption{
		{Value: theme.TextInputTypeText, Label: "Text"},
		{Value: theme.TextInputTypePassword, Label: "Password"},
		{Value: theme.TextInputTypeNumber, Label: "Number"},
		{Value: theme.TextInputTypeEmail, Label: "Email"},
	}
	textAlignOptions = []catalog.FieldOption{
		{Value: TextAlignLeft, Label: "Left"},
		{Value: TextAlignCenter, Label: "Center"},
		{Value: TextAlignRight, Label: "Right"},
	}
	widgetColorOptions = []catalog.FieldOption{
		{Value: WidgetColorPrimary, Label: "Primary"},
		{Value: WidgetColorSuccess, Label: "Success"},
		{Value: WidgetColorWarning, Label: "Warning"},
		{Value: WidgetColorError, Label: "Error"},
		{Value: WidgetColorInfo, Label: "Info"},
		{Value: WidgetColorDefault, Label: "Default"},
	}
	checkboxSizeOptions = []catalog.FieldOption{
		{Value: SelectableSizeMedium, Label: "Medium"},
		{Value: SelectableSizeSmall, Label: "Small"},
	}
	comboVariantOptions = []catalog.FieldOption{
		{Value: ComboSelect, Label: "Select"},
		{Value: ComboAutocomplete, Label: "Autocomplete"},
		{Value: ComboFreeSolo, Label: "Free solo"},
	}
	numberInputStyleOptions = []catalog.FieldOption{
		{Value: NumberInputPlain, Label: "Plain"},
		{Value: NumberInputSpinner, Label: "Spinner"},
		{Value: NumberInputAdornment, Label: "Adornment"},
	}
	radioVariantOptions = []catalog.FieldOption{
		{Value: RadioRing, Label: "Ring"},
		{Value: RadioCard, Label: "Card"},
	}
	radioSizeOptions = []catalog.FieldOption{
		{Value: SelectableSizeMedium, Label: "Medium"},
		{Value: SelectableSizeSmall, Label: "Small"},
	}
	chipVariantOptions = []catalog.FieldOption{
		{Value: ChipFilled, Label: "Filled"},
		{Value: ChipOutlined, Label: "Outlined"},
		{Value: ChipSoft, Label: "Soft"},
		{Value: ChipLabel, Label: "Label"},
	}
	chipSizeOptions = []catalog.FieldOption{
		{Value: ChipSizeMedium, Label: "Medium"},
		{Value: ChipSizeSmall, Label: "Small"},
	}
	sliderOrientationOptions = []catalog.FieldOption{
		{Value: SliderHorizontal, Label: "Horizontal"},
		{Value: SliderVertical, Label: "Vertical"},
	}
	sliderTrackOptions = []catalog.FieldOption{
		{Value: SliderTrackNormal, Label: "Normal"},
		{Value: SliderTrackInverted, Label: "Inverted"},
		{Value: SliderTrackFalse, Label: "False"},
	}
	sliderValueLabelOptions = []catalog.FieldOption{
		{Value: SliderValueLabelOff, Label: "Off"},
		{Value: SliderValueLabelAuto, Label: "Auto"},
		{Value: SliderValueLabelOn, Label: "On"},
	}

	// Display widgets.
	badgeVariantOptions = []catalog.FieldOption{
		{Value: BadgeDot, Label: "Dot"},
		{Value: BadgeCount, Label: "Count"},
	}
	imageFitOptions = []catalog.FieldOption{
		{Value: FitContain, Label: "Contain"},
		{Value: FitCover, Label: "Cover"},
		{Value: FitFill, Label: "Fill"},
		{Value: FitNone, Label: "None"},
		{Value: FitScaleDown, Label: "Scale down"},
	}
	imageAlignOptions = []catalog.FieldOption{
		{Value: ImageAlignCenter, Label: "Center"},
		{Value: ImageAlignTopLeft, Label: "Top left"},
		{Value: ImageAlignTop, Label: "Top"},
		{Value: ImageAlignTopRight, Label: "Top right"},
		{Value: ImageAlignLeft, Label: "Left"},
		{Value: ImageAlignRight, Label: "Right"},
		{Value: ImageAlignBottomLeft, Label: "Bottom left"},
		{Value: ImageAlignBottom, Label: "Bottom"},
		{Value: ImageAlignBottomRight, Label: "Bottom right"},
	}
	typographyOptions = []catalog.FieldOption{
		{Value: theme.UITextStyleInherit, Label: "Inherit"},
		{Value: theme.UITextStyleDisplayLarge, Label: "Display Large"},
		{Value: theme.UITextStyleDisplayMedium, Label: "Display Medium"},
		{Value: theme.UITextStyleDisplaySmall, Label: "Display Small"},
		{Value: theme.UITextStyleHeadline, Label: "Headline"},
		{Value: theme.UITextStyleTitle, Label: "Title"},
		{Value: theme.UITextStyleSubtitle, Label: "Subtitle"},
		{Value: theme.UITextStyleBody, Label: "Body"},
		{Value: theme.UITextStyleStrong, Label: "Strong"},
		{Value: theme.UITextStyleLabel, Label: "Label"},
		{Value: theme.UITextStyleCaption, Label: "Caption"},
		{Value: theme.UITextStyleButton, Label: "Button"},
		{Value: theme.UITextStyleOverline, Label: "Overline"},
		{Value: theme.UITextStylePlaceholder, Label: "Placeholder"},
	}
	linkUnderlineOptions = []catalog.FieldOption{
		{Value: LinkUnderlineHover, Label: "Hover"},
		{Value: LinkUnderlineAlways, Label: "Always"},
		{Value: LinkUnderlineNone, Label: "None"},
	}
	progressShapeOptions = []catalog.FieldOption{
		{Value: ProgressLinear, Label: "Linear"},
		{Value: ProgressCircular, Label: "Circular"},
	}
	progressVariantOptions = []catalog.FieldOption{
		{Value: ProgressDefault, Label: "Default"},
		{Value: ProgressError, Label: "Error"},
		{Value: ProgressWarning, Label: "Warning"},
		{Value: ProgressSuccess, Label: "Success"},
		{Value: ProgressInfo, Label: "Info"},
	}
	dividerVariantOptions = []catalog.FieldOption{
		{Value: DividerFullWidth, Label: "Full width"},
		{Value: DividerMiddle, Label: "Middle"},
		{Value: DividerInset, Label: "Inset"},
	}
	tooltipPlacementOptions = []catalog.FieldOption{
		{Value: PlacementBottom, Label: "Bottom"},
		{Value: PlacementTop, Label: "Top"},
		{Value: PlacementLeft, Label: "Left"},
		{Value: PlacementRight, Label: "Right"},
	}
	avatarVariantOptions = []catalog.FieldOption{
		{Value: AvatarCircular, Label: "Circular"},
		{Value: AvatarRounded, Label: "Rounded"},
		{Value: AvatarSquare, Label: "Square"},
	}
	skeletonVariantOptions = []catalog.FieldOption{
		{Value: SkeletonText, Label: "Text"},
		{Value: SkeletonRectangular, Label: "Rectangular"},
		{Value: SkeletonRounded, Label: "Rounded"},
		{Value: SkeletonCircular, Label: "Circular"},
	}
	skeletonAnimationOptions = []catalog.FieldOption{
		{Value: SkeletonAnimationPulse, Label: "Pulse"},
		{Value: SkeletonAnimationWave, Label: "Wave"},
		{Value: SkeletonAnimationNone, Label: "None"},
	}

	// Container widgets.
	accordionIconPositionOptions = []catalog.FieldOption{
		{Value: AccordionIconStart, Label: "Start"},
		{Value: AccordionIconEnd, Label: "End"},
	}
	containerVariantOptions = []catalog.FieldOption{
		{Value: theme.ContainerFilled, Label: "Filled"},
		{Value: theme.ContainerOutlined, Label: "Outlined"},
		{Value: theme.ContainerPlain, Label: "Plain"},
	}
	cardVariantOptions = []catalog.FieldOption{
		{Value: CardElevated, Label: "Elevated"},
		{Value: CardFilled, Label: "Filled"},
		{Value: CardOutlined, Label: "Outlined"},
	}
	layoutKindOptions = []catalog.FieldOption{
		{Value: LayoutNone, Label: "None"},
		{Value: LayoutVertical, Label: "Vertical"},
		{Value: LayoutHorizontal, Label: "Horizontal"},
		{Value: LayoutGrid, Label: "Grid"},
		{Value: LayoutWrap, Label: "Wrap"},
		{Value: LayoutStack, Label: "Stack"},
	}
	// overflowOptions are the CSS-style modes Tree (OverflowX) and Discussion
	// offer for their own Overflow fields; they do not resolve
	// OverflowDefault, so it is not offered there.
	overflowOptions = []catalog.FieldOption{
		{Value: OverflowVisible, Label: "Visible"},
		{Value: OverflowHidden, Label: "Hidden"},
		{Value: OverflowAuto, Label: "Auto"},
		{Value: OverflowScroll, Label: "Scroll"},
	}
	// treeOverflowYOptions is the Tree's OverflowY list: Default first, with
	// the plain label its rule answers to, then the explicit modes.
	treeOverflowYOptions = []catalog.FieldOption{
		{Value: OverflowDefault, Label: "Follow height"},
		{Value: OverflowVisible, Label: "Visible"},
		{Value: OverflowHidden, Label: "Hidden"},
		{Value: OverflowAuto, Label: "Auto"},
		{Value: OverflowScroll, Label: "Scroll"},
	}
	// treeOverflowXOptions is the Tree's OverflowX list: Default first, then
	// the explicit modes. Discussion keeps overflowOptions (no Default),
	// which it does not resolve.
	treeOverflowXOptions = []catalog.FieldOption{
		{Value: OverflowDefault, Label: "Default"},
		{Value: OverflowVisible, Label: "Visible"},
		{Value: OverflowHidden, Label: "Hidden"},
		{Value: OverflowAuto, Label: "Auto"},
		{Value: OverflowScroll, Label: "Scroll"},
	}
	// containerOverflowOptions are Container's: Default (follow the size: a
	// fixed axis clips and scrolls, any other is Visible) first, then the
	// explicit modes.
	containerOverflowOptions = []catalog.FieldOption{
		{Value: OverflowDefault, Label: "Default"},
		{Value: OverflowVisible, Label: "Visible"},
		{Value: OverflowHidden, Label: "Hidden"},
		{Value: OverflowAuto, Label: "Auto"},
		{Value: OverflowScroll, Label: "Scroll"},
	}
	cellBorderOptions = []catalog.FieldOption{
		{Value: CellBorderNone, Label: "None"},
		{Value: CellBorderSolid, Label: "Solid"},
		{Value: CellBorderDashed, Label: "Dashed"},
	}
	shapeRoleOptions = []catalog.FieldOption{
		{Value: render.Sharp, Label: "Sharp"},
		{Value: render.Soft, Label: "Soft"},
		{Value: render.Pill, Label: "Pill"},
	}
	splitterOrientationOptions = []catalog.FieldOption{
		{Value: SplitterVertical, Label: "Vertical"},
		{Value: SplitterHorizontal, Label: "Horizontal"},
	}
	stepperOrientationOptions = []catalog.FieldOption{
		{Value: StepperHorizontal, Label: "Horizontal"},
		{Value: StepperVertical, Label: "Vertical"},
	}
	chatVariantOptions = []catalog.FieldOption{
		{Value: ChatBubbles, Label: "Bubbles"},
		{Value: ChatFlat, Label: "Flat"},
	}
	tabVariantOptions = []catalog.FieldOption{
		{Value: TabVariantStandard, Label: "Standard"},
		{Value: TabVariantFullWidth, Label: "Full width"},
	}
	tabEmphasisOptions = []catalog.FieldOption{
		{Value: TabSecondary, Label: "Secondary"},
		{Value: TabPrimary, Label: "Primary"},
	}
	shellNavOptions = []catalog.FieldOption{
		{Value: ShellRail, Label: "Rail"},
		{Value: ShellTopTabs, Label: "Top Tabs"},
		{Value: ShellDrawer, Label: "Drawer"},
		{Value: ShellSidebar, Label: "Sidebar"},
		{Value: ShellSearchHeader, Label: "Search Header"},
		{Value: ShellTopBar, Label: "Top Bar"},
	}
	drawerAnchorOptions = []catalog.FieldOption{
		{Value: DrawerLeft, Label: "Left"},
		{Value: DrawerRight, Label: "Right"},
		{Value: DrawerTop, Label: "Top"},
		{Value: DrawerBottom, Label: "Bottom"},
	}
	drawerVariantOptions = []catalog.FieldOption{
		{Value: DrawerTemporary, Label: "Temporary"},
		{Value: DrawerPersistent, Label: "Persistent"},
		{Value: DrawerPermanent, Label: "Permanent"},
	}
	paginationModeOptions = []catalog.FieldOption{
		{Value: PaginationOff, Label: "Off"},
		{Value: PaginationFooter, Label: "Footer"},
	}
)
