package inputs

import (
	"image/color"
	"strings"
	"testing"
	"time"

	"github.com/ricochet2200/glimmer/canvas"
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/render"
	"github.com/ricochet2200/glimmer/theme"
)

// feedNow is the fixed clock of the feed tests.
var feedNow = time.Date(2026, 11, 27, 16, 0, 0, 0, time.UTC)

// feedAgo is the unix time d before feedNow.
func feedAgo(d time.Duration) int64 { return feedNow.Add(-d).Unix() }

// forFeedThemes runs fn once on a light and once on a dark token set, with the
// fixed clock installed.
func forFeedThemes(t *testing.T, fn func(t *testing.T, tok theme.Tokens)) {
	t.Helper()
	sets := map[string]theme.Tokens{
		"light": {
			SpacingBase: 4, Surface: color.RGBA{0xff, 0xff, 0xff, 0xff}, SurfaceHigh: color.RGBA{0xee, 0xee, 0xee, 0xff},
			OnSurface: color.RGBA{A: 0xff}, OnSurfaceVariant: color.RGBA{0x60, 0x60, 0x60, 0xff},
			OutlineVariant: color.RGBA{0xc0, 0x20, 0x20, 0xff},
		},
		"dark": {
			SpacingBase: 4, Surface: color.RGBA{0x10, 0x10, 0x10, 0xff}, SurfaceHigh: color.RGBA{0x30, 0x30, 0x30, 0xff},
			OnSurface: color.RGBA{0xff, 0xff, 0xff, 0xff}, OnSurfaceVariant: color.RGBA{0xb0, 0xb0, 0xb0, 0xff},
			OutlineVariant: color.RGBA{0x20, 0xc0, 0x20, 0xff},
		},
	}
	for name, tok := range sets {
		tok := tok
		tok.BaseFontSize = 18
		tok.UITextStyles[theme.UITextStyleBody] = theme.TextStyle{Rem: 0.875, FontSize: 16, LineHeight: 20}
		tok.UITextStyles[theme.UITextStyleStrong] = theme.TextStyle{Rem: 0.875, FontSize: 16, LineHeight: 20, Weight: 700}
		tok.UITextStyles[theme.UITextStyleLabel] = theme.TextStyle{Rem: 0.8125, FontSize: 15, LineHeight: 19}
		tok.UITextStyles[theme.UITextStyleCaption] = theme.TextStyle{Rem: 0.75, FontSize: 14, LineHeight: 18}
		t.Run(name, func(t *testing.T) {
			prev, prevNow := theme.Active(), timelineNow
			theme.SetTheme(&theme.Theme{Tokens: tok})
			timelineNow = func() time.Time { return feedNow }
			t.Cleanup(func() { theme.SetTheme(prev); timelineNow = prevNow })
			fn(t, theme.Active().Tokens)
		})
	}
}

// newFeed builds a Feed timeline of events laid out w wide.
func newFeed(events []TimelineEvent, w int) *Timeline {
	tl := NewTimeline("feed")
	tl.SetVariant(TimelineFeed)
	tl.SetEvents(events)
	sz := tl.Measure(render.Constraints{MaxW: w, MaxH: 2000})
	tl.Layout(render.Rect{X: 0, Y: 0, W: w, H: sz.H})
	return tl
}

// findLabel is the first Label under w (depth first) whose text is text.
func findLabel(w core.Widget, text string) *Label {
	if l, ok := w.(*Label); ok && l.Text == text {
		return l
	}
	for _, ch := range w.Children() {
		if l := findLabel(ch, text); l != nil {
			return l
		}
	}
	return nil
}

// findContainer is the first Container under w whose id contains part.
func findContainer(w core.Widget, part string) *Container {
	if c, ok := w.(*Container); ok && strings.Contains(c.ID(), part) {
		return c
	}
	for _, ch := range w.Children() {
		if c := findContainer(ch, part); c != nil {
			return c
		}
	}
	return nil
}

func hasAvatar(w core.Widget) bool {
	if _, ok := w.(*Avatar); ok {
		return true
	}
	for _, ch := range w.Children() {
		if hasAvatar(ch) {
			return true
		}
	}
	return false
}

func TestEventLineRuns(t *testing.T) {
	full := eventLine(TimelineEvent{Actor: "Ada", Action: "commented on", Target: "ENG-142", Title: "(edited)"})
	want := []textRun{
		{"Ada", TextPartStrong}, {"commented on", TextPartBody}, {"ENG-142", TextPartStrong}, {"(edited)", TextPartBody},
	}
	if len(full) != len(want) {
		t.Fatalf("runs = %v, want %v", full, want)
	}
	for i := range want {
		if full[i] != want[i] {
			t.Errorf("run %d = %v, want %v", i, full[i], want[i])
		}
	}
	short := eventLine(TimelineEvent{Actor: "Ada", Title: "Opened"})
	if len(short) != 2 || short[0] != (textRun{"Ada", TextPartStrong}) || short[1] != (textRun{"Opened", TextPartBody}) {
		t.Errorf("no Action/Target: runs = %v, want Strong Actor then Body Title", short)
	}
}

func TestFeedStrongRunsAreBold(t *testing.T) {
	forFeedThemes(t, func(t *testing.T, _ theme.Tokens) {
		tl := newFeed([]TimelineEvent{{ID: "a", Actor: "Ada", Action: "commented on", Target: "ENG-142", Timestamp: feedAgo(time.Hour)}}, 600)
		for _, s := range []string{"Ada", "ENG-142"} {
			l := findLabel(tl, s)
			if l == nil {
				t.Fatalf("no run %q", s)
			}
			if w := feedLabelWeight(l); w != render.WeightBold {
				t.Errorf("%q weight = %d, want bold %d", s, w, render.WeightBold)
			}
		}
		if l := findLabel(tl, "commented on"); l == nil || feedLabelWeight(l) == render.WeightBold {
			t.Errorf("action run missing or bold")
		}
	})
}

func TestFeedGroupsByDay(t *testing.T) {
	forFeedThemes(t, func(t *testing.T, _ theme.Tokens) {
		tl := newFeed([]TimelineEvent{
			{ID: "a", Actor: "A", Title: "x", Timestamp: feedAgo(2 * time.Hour)},
			{ID: "b", Actor: "B", Title: "x", Timestamp: feedAgo(3 * time.Hour)},
			{ID: "c", Actor: "C", Title: "x", Timestamp: feedAgo(26 * time.Hour)},
			{ID: "d", Actor: "D", Title: "x", Timestamp: feedAgo(28 * time.Hour)},
			{ID: "e", Actor: "E", Title: "x", Timestamp: feedAgo(9 * 24 * time.Hour)},
		}, 600)
		kids := tl.Children()
		if len(kids) != 8 {
			t.Fatalf("children = %d, want 3 headers + 5 rows", len(kids))
		}
		for i, want := range map[int]string{0: "Today", 3: "Yesterday", 6: "Nov 18"} {
			h, ok := kids[i].(*Label)
			if !ok || h.Text != want {
				t.Errorf("child %d = %T %v, want header %q", i, kids[i], kids[i], want)
			}
		}
		for _, i := range []int{1, 2, 4, 5, 7} {
			if _, ok := kids[i].(*Container); !ok {
				t.Errorf("child %d = %T, want a row Container", i, kids[i])
			}
		}
		if tl.Count() != 5 {
			t.Errorf("Count() = %d, want 5", tl.Count())
		}
	})
}

func TestRelativeTime(t *testing.T) {
	for _, c := range []struct {
		ago  time.Duration
		want string
	}{
		{20 * time.Second, "just now"},
		{5 * time.Minute, "5m ago"},
		{2 * time.Hour, "2h ago"},
		{30 * time.Hour, "1d ago"},
		{6 * 24 * time.Hour, "6d ago"},
		{8 * 24 * time.Hour, "Nov 19"},
	} {
		if got := feedRelativeTime(feedNow, feedNow.Add(-c.ago)); got != c.want {
			t.Errorf("%v ago = %q, want %q", c.ago, got, c.want)
		}
	}
	if got := feedRelativeTime(feedNow, time.Date(2025, 3, 2, 9, 0, 0, 0, time.UTC)); got != "Mar 2, 2025" {
		t.Errorf("other year = %q, want %q", got, "Mar 2, 2025")
	}
}

func TestFeedTimeTooltip(t *testing.T) {
	forFeedThemes(t, func(t *testing.T, _ theme.Tokens) {
		tl := newFeed([]TimelineEvent{{ID: "a", Actor: "Ada", Title: "x", Timestamp: feedAgo(2 * time.Hour)}}, 600)
		when := findLabel(tl, "· 2h ago")
		if when == nil {
			t.Fatal("no relative time Label")
		}
		var tip *ToolTip
		for _, ch := range when.Children() {
			if tt, ok := ch.(*ToolTip); ok {
				tip = tt
			}
		}
		if tip == nil {
			t.Fatal("the time Label hosts no tooltip")
		}
		if want := "Nov 27, 2026, 2:00 PM"; tip.Text != want {
			t.Errorf("tooltip = %q, want %q", tip.Text, want)
		}
	})
}

func TestSystemEventIsDot(t *testing.T) {
	for _, v := range []TimelineVariant{TimelineFeed, TimelineCompact} {
		v := v
		forFeedThemes(t, func(t *testing.T, tok theme.Tokens) {
			tl := NewTimeline("sys")
			tl.SetVariant(v)
			tl.SetEvents([]TimelineEvent{{ID: "s", Actor: "System", Title: "Deployed", Timestamp: feedAgo(time.Hour), Kind: TimelineSystem}})
			tl.Layout(render.Rect{X: 0, Y: 0, W: 400, H: 100})
			row := tl.Children()[len(tl.Children())-1]
			if hasAvatar(row) {
				t.Fatal("system row has an Avatar")
			}
			marker := row.Children()[0]
			mb := marker.Bounds()
			s := canvas.NewCPUSurface(400, 100)
			tl.Draw(s)
			d := tok.Space(2)
			cx, cy := float64(mb.X)+float64(mb.W)/2, float64(mb.Y)+float64(mb.H)/2
			inked := 0
			for y := mb.Y; y < mb.Y+mb.H; y++ {
				for x := mb.X; x < mb.X+mb.W; x++ {
					if s.Image().RGBAAt(x, y).A == 0 {
						continue
					}
					inked++
					dx, dy := float64(x)+0.5-cx, float64(y)+0.5-cy
					if r := float64(d)/2 + 1; dx*dx+dy*dy > r*r {
						t.Errorf("ink at (%d,%d) is outside the Space(2) dot", x, y)
					}
				}
			}
			if inked == 0 {
				t.Error("the marker column drew no dot")
			}
		})
	}
}

func near(a, b color.RGBA) bool {
	d := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	return d(a.R, b.R) <= 3 && d(a.G, b.G) <= 3 && d(a.B, b.B) <= 3
}

func TestFeedRailThroughMarkers(t *testing.T) {
	forFeedThemes(t, func(t *testing.T, tok theme.Tokens) {
		tl := newFeed([]TimelineEvent{
			{ID: "a", Actor: "Ada", Title: "x", Body: "A body.", Timestamp: feedAgo(2 * time.Hour)},
			{ID: "b", Actor: "System", Title: "y", Timestamp: feedAgo(3 * time.Hour), Kind: TimelineSystem},
			{ID: "c", Actor: "Cy", Title: "z", Timestamp: feedAgo(26 * time.Hour)},
		}, 400)
		s := canvas.NewCPUSurface(400, tl.Bounds().H)
		tl.Draw(s)
		kids := tl.Children() // Today, a, b, Yesterday, c
		if len(kids) != 5 {
			t.Fatalf("children = %d, want 5", len(kids))
		}
		a, b := kids[1].Bounds(), kids[2].Bounds()
		x := a.X + 24/2 - 1
		top := a.Y + 24 + tok.Space(1)
		bot := b.Y // the dot's top less the inset
		mid := (top + bot) / 2
		if bot <= top {
			t.Fatalf("no room between the markers: %d..%d", top, bot)
		}
		if got := s.Image().RGBAAt(x, mid); !near(got, tok.OutlineVariant) {
			t.Errorf("rail pixel between two markers of one group = %v, want OutlineVariant %v", got, tok.OutlineVariant)
		}
		// Just below the second group's last marker, above the Yesterday
		// header, an unbroken rail would run on; the header breaks it.
		if got := s.Image().RGBAAt(x, b.Y+b.H+2); got.A != 0 {
			t.Errorf("pixel beside a group header = %v, want the ground", got)
		}
	})
}

func TestFeedBodyBox(t *testing.T) {
	forFeedThemes(t, func(t *testing.T, tok theme.Tokens) {
		tl := newFeed([]TimelineEvent{{ID: "a", Actor: "Ada", Action: "commented on", Target: "ENG-1", Body: "Short note.", Timestamp: feedAgo(time.Hour)}}, 600)
		box := findContainer(tl, ".box.")
		if box == nil {
			t.Fatal("no body box")
		}
		if got := box.Fill.Resolve(tok); got != tok.SurfaceHigh {
			t.Errorf("box fill = %v, want SurfaceHigh %v", got, tok.SurfaceHigh)
		}
		if box.Fill.Token != theme.ColorSurfaceHigh {
			t.Errorf("box fill is not the SurfaceHigh token: %+v", box.Fill)
		}
		p := box.EffectivePadding()
		if p.Top != p.Bottom || p.Left != p.Right || p.Top == 0 {
			t.Errorf("box padding = %+v, want equal and non-zero", p)
		}
		txt := findLabel(tl, "Short note.")
		if txt == nil {
			t.Fatal("no body text")
		}
		if max := txt.Measure(render.Constraints{}).W + p.Left + p.Right; box.Bounds().W > max {
			t.Errorf("box is %d wide, want at most its text plus padding %d", box.Bounds().W, max)
		}
	})
}

func TestFeedTimeNeverTruncates(t *testing.T) {
	forFeedThemes(t, func(t *testing.T, _ theme.Tokens) {
		const target = "ENG-142-a-very-long-target-name-that-cannot-fit"
		tl := newFeed([]TimelineEvent{{ID: "a", Actor: "Ada Lovelace", Action: "commented on", Target: target, Timestamp: feedAgo(2 * time.Hour)}}, 260)
		last := findLabel(tl, target)
		when := findLabel(tl, "· 2h ago")
		if last == nil || when == nil {
			t.Fatal("missing target run or time")
		}
		if last.Bounds().W >= last.Measure(render.Constraints{}).W {
			t.Errorf("trailing run is %d wide, want narrower than natural %d (ellipsized)", last.Bounds().W, last.Measure(render.Constraints{}).W)
		}
		if when.Bounds().W != when.Measure(render.Constraints{}).W {
			t.Errorf("time is %d wide, want its natural %d", when.Bounds().W, when.Measure(render.Constraints{}).W)
		}
	})
}

func TestFeedVariantRegistered(t *testing.T) {
	tl := NewTimeline("v")
	if err := catalog.ApplyVariant(tl, "Timeline", "Feed"); err != nil {
		t.Fatal(err)
	}
	if tl.Variant() != TimelineFeed {
		t.Errorf("Variant = %v, want TimelineFeed", tl.Variant())
	}
}

// feedLabelWeight is the weight l paints at.
func feedLabelWeight(l *Label) int {
	if a := l.effectiveAttr(); a != nil {
		return a.Weight
	}
	return 0
}
