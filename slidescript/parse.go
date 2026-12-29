package slidescript

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Extension is the file extension of a deck.
const Extension = ".ss"

// DefaultColumnLevel is the level of a "|| Heading" written without "#"s.
const DefaultColumnLevel = 3

// ErrNotDeck is returned by [Parse] for a source with no readable deck block.
var ErrNotDeck = errors.New("not a slide deck")

// DeckConfig is the deck's first YAML block.
type DeckConfig struct {
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
	Lang        string `yaml:"lang"`
	Crop        string `yaml:"crop"` // default background crop of every slide
}

// SlideConfig is a slide's YAML block. Every key is optional.
type SlideConfig struct {
	// Title names the slide in lists. It is not drawn on the slide.
	Title      string `yaml:"title"`
	Align      string `yaml:"align"`      // left | center | right
	Valign     string `yaml:"valign"`     // top | middle | bottom
	Background string `yaml:"background"` // image address or colour; see IsColor
	Speaker    string `yaml:"speaker"`
	Crop       string `yaml:"crop"` // background crop; see Crop
}

// Column is one "||" column of a slide. Level is 0 exactly when Heading is
// empty, else 1 to 6.
type Column struct {
	Heading string
	Level   int
	Body    string // markdown
}

// Node is a ":::node" box floating over the slide. The geometry is as written.
type Node struct {
	X, Y   string // "20%" or "150px"
	Rotate string // "15deg"; empty for none
	Width  string // empty for automatic
	Align  string // left | center | right
	Step   int    // reveal order; 0 is always visible
	Body   string // markdown
}

// Region is a ":::region" magnified cut of the background image.
type Region struct {
	X, Y, W, H string // percentages
	Grow       string // scale at rest; empty is 1
	Rotate     string
}

// Spotlight is a ":::spotlight" that dims the slide outside its box.
type Spotlight struct {
	X, Y, W, H string // percentages
	Shape      string // "rect" (default) or "circle"
	Rotate     string
}

// Slide is one slide. Its slices are never nil.
type Slide struct {
	Config     SlideConfig
	Crop       *Crop // resolved background crop; nil is uncropped
	Nodes      []Node
	Regions    []Region
	Spotlights []Spotlight
	Lead       string // markdown before the first column, or the whole body
	Columns    []Column
}

// Document is a parsed deck. Slides is never nil and may be empty.
type Document struct {
	Config DeckConfig
	Slides []Slide
}

// IsDeckPath reports whether path names a deck, by its extension in any case.
func IsDeckPath(path string) bool {
	return strings.EqualFold(filepath.Ext(path), Extension)
}

var colorValue = regexp.MustCompile(`(?i)^(#|rgb|hsl|transparent|inherit|initial|unset|currentColor)|^[a-z]+$`)

// IsColor reports whether a background value is a colour; anything else is an
// image address.
func IsColor(bg string) bool { return colorValue.MatchString(bg) }

// DeckValue is one key of the deck's YAML block as text, "" when it is not
// there or is a list or a map. It reads the keys DeckConfig does not name: what
// an application keeps with its decks.
func DeckValue(src, key string) string {
	blocks := splitBlocks(src)
	var m map[string]any
	if len(blocks) < 2 || unmarshal(blocks[1].text(), &m) != nil {
		return ""
	}
	switch v := m[key].(type) {
	case nil, []any, map[string]any:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

// Equal reports whether both slides were written the same, crop included.
func (s Slide) Equal(o Slide) bool {
	sameCrop := s.Crop == o.Crop || s.Crop != nil && o.Crop != nil && *s.Crop == *o.Crop
	return sameCrop && s.Config == o.Config && s.Lead == o.Lead && slices.Equal(s.Nodes, o.Nodes) &&
		slices.Equal(s.Regions, o.Regions) && slices.Equal(s.Spotlights, o.Spotlights) && slices.Equal(s.Columns, o.Columns)
}

// MaxStep is the largest reveal step among the slide's nodes, 0 when it has none.
func (s Slide) MaxStep() int {
	n := 0
	for _, node := range s.Nodes {
		n = max(n, node.Step)
	}
	return n
}

// Name is the slide's title, or "Slide N" for the slide at index i.
func (s Slide) Name(i int) string {
	if s.Config.Title != "" {
		return s.Config.Title
	}
	return fmt.Sprintf("Slide %d", i+1)
}

var setextRule = regexp.MustCompile(`^[^\n]+\n {0,3}=+[ \t\r]*(\n|$)`)

// HasHeading reports whether the lead opens with a level-1 heading.
func (s Slide) HasHeading() bool {
	first, _, _ := strings.Cut(s.Lead, "\n")
	first = strings.TrimRight(first, " \t\r")
	return first == "#" || strings.HasPrefix(first, "# ") || strings.HasPrefix(first, "#\t") ||
		setextRule.MatchString(s.Lead)
}

var previewMarks = strings.NewReplacer("#", "", "*", "", "_", "", "`", "", ">", "", "-", "")

// Preview is the first non-blank line of markdown without its markup characters,
// for naming a node or column in a list.
func Preview(markdown string) string {
	for _, l := range strings.Split(markdown, "\n") {
		if strings.TrimSpace(l) != "" {
			return strings.TrimSpace(previewMarks.Replace(l))
		}
	}
	return ""
}

// Parse reads a deck. A slide config that is not valid YAML is read as a slide
// body, so the only error is [ErrNotDeck]: there is no "---" line, or the block
// after the first one is not a YAML mapping.
func Parse(src string) (*Document, error) {
	blocks := splitBlocks(src)
	if len(blocks) < 2 {
		return nil, ErrNotDeck
	}
	deck := &Document{Slides: []Slide{}}
	if unmarshal(blocks[1].text(), &deck.Config) != nil {
		return nil, ErrNotDeck
	}
	for _, raw := range walk(blocks) {
		var s Slide
		if raw.config != nil {
			// walk has already decoded this block without error.
			_ = unmarshal(raw.config.text(), &s.Config)
		}
		s.Crop = ResolveCrop(deck.Config.Crop, s.Config.Crop)
		parseBody(&s, raw.body.lines)
		deck.Slides = append(deck.Slides, s)
	}
	return deck, nil
}

func unmarshal(src string, dest any) error { return yaml.Unmarshal([]byte(src), dest) }

func joinLines(lines []line, idx []int) string {
	s := make([]string, len(idx))
	for i, n := range idx {
		s[i] = lines[n].text
	}
	return strings.TrimSpace(strings.Join(s, "\n"))
}

func parseBody(s *Slide, lines []line) {
	s.Nodes, s.Regions, s.Spotlights, s.Columns = []Node{}, []Region{}, []Spotlight{}, []Column{}
	fences, rest := scanBody(lines)
	for _, f := range fences {
		a := parseAttrs(strings.TrimPrefix(lines[f.open].text, ":::"+string(f.kind)))
		switch f.kind {
		case KindNode:
			step, _ := strconv.Atoi(a["step"])
			s.Nodes = append(s.Nodes, Node{X: a["x"], Y: a["y"], Rotate: a["rotate"],
				Width: a["width"], Align: a["align"], Step: step, Body: joinLines(lines, f.body)})
		case KindRegion:
			s.Regions = append(s.Regions, Region{X: a["x"], Y: a["y"], W: a["w"], H: a["h"],
				Grow: a["grow"], Rotate: a["rotate"]})
		case KindSpotlight:
			shape := a["shape"]
			if shape == "" {
				shape = "rect"
			}
			s.Spotlights = append(s.Spotlights, Spotlight{X: a["x"], Y: a["y"], W: a["w"], H: a["h"],
				Shape: shape, Rotate: a["rotate"]})
		}
	}
	lead := rest
	var cols [][]int
	for i, n := range rest {
		if !isColumnMarker(lines[n].text) {
			if len(cols) > 0 {
				cols[len(cols)-1] = append(cols[len(cols)-1], n)
			}
			continue
		}
		if len(cols) == 0 {
			lead = rest[:i]
		}
		cols = append(cols, []int{n})
	}
	s.Lead = joinLines(lines, lead)
	for _, c := range cols {
		level, heading := columnHeading(strings.TrimPrefix(lines[c[0]].text, "||"))
		s.Columns = append(s.Columns, Column{Heading: heading, Level: level, Body: joinLines(lines, c[1:])})
	}
}

// columnHeading splits the text after a "||" marker: "### Results" is level 3,
// "Results" is DefaultColumnLevel, "" or a lone "###" is no heading.
func columnHeading(after string) (level int, text string) {
	after = strings.TrimSpace(after)
	hashes := 0
	for hashes < len(after) && after[hashes] == '#' {
		hashes++
	}
	if hashes >= 1 && hashes <= 6 && (hashes == len(after) || after[hashes] == ' ' || after[hashes] == '\t') {
		text = strings.TrimSpace(after[hashes:])
		if text == "" {
			return 0, ""
		}
		return hashes, text
	}
	if after == "" {
		return 0, ""
	}
	return DefaultColumnLevel, after
}
