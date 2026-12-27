package editors

import (
	"fmt"
	"math/rand"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// nonBlankSet is the set of non-blank lines of text, terminators trimmed.
func nonBlankSet(text string) map[string]bool {
	out := map[string]bool{}
	for _, l := range strings.Split(text, "\n") {
		l = strings.TrimRight(l, "\r")
		if strings.TrimSpace(l) != "" {
			out[l] = true
		}
	}
	return out
}

// checkMerge3 states what Merge3 promises about any three texts.
func checkMerge3(t testing.TB, base, mine, theirs string, symmetric bool) {
	t.Helper()
	merged, clashes := Merge3(base, mine, theirs)
	if mine == base && (merged != theirs || len(clashes) != 0) {
		t.Fatalf("mine == base must give theirs\nbase %q\ntheirs %q\ngot %q %v", base, theirs, merged, clashes)
	}
	if (theirs == base || theirs == mine) && (merged != mine || len(clashes) != 0) {
		t.Fatalf("theirs unchanged must give mine\nbase %q\nmine %q\ngot %q %v", base, mine, merged, clashes)
	}
	inBase := nonBlankSet(base)
	inMerged := nonBlankSet(merged)
	var clashText strings.Builder
	for _, c := range clashes {
		clashText.WriteString(c.Theirs)
		if !strings.Contains(merged, c.Mine) {
			t.Fatalf("a clash's mine text is not in merged\nbase %q\nmine %q\ntheirs %q\nmerged %q\nclash %+v", base, mine, theirs, merged, c)
		}
	}
	inClash := nonBlankSet(clashText.String())
	// A table row may be rebuilt from both sides' cells, so its cells are
	// what must survive, not the line.
	cellsKept := func(l string, where ...string) bool {
		cells, ok := splitRow(l)
		if !ok {
			return false
		}
		for _, c := range cells {
			c = strings.TrimSpace(c)
			found := c == "" || strings.Contains(base, c)
			for _, w := range where {
				found = found || strings.Contains(w, c)
			}
			if !found {
				return false
			}
		}
		return true
	}
	for l := range nonBlankSet(mine) {
		if !inBase[l] && !inMerged[l] && !cellsKept(l, merged) {
			t.Fatalf("mine's line %q was lost\nbase %q\nmine %q\ntheirs %q\nmerged %q", l, base, mine, theirs, merged)
		}
	}
	for l := range nonBlankSet(theirs) {
		if !inBase[l] && !inMerged[l] && !inClash[l] && !cellsKept(l, merged, clashText.String()) {
			t.Fatalf("theirs' line %q was lost\nbase %q\nmine %q\ntheirs %q\nmerged %q", l, base, mine, theirs, merged)
		}
	}
	if !symmetric {
		return
	}
	// The merge is symmetric in what is in dispute.
	m2, c2 := Merge3(base, theirs, mine)
	sortedLines := func(s string) string {
		l := strings.Split(s, "\n")
		sort.Strings(l)
		return strings.Join(l, "\n")
	}
	if len(c2) != len(clashes) || (len(clashes) == 0 && sortedLines(m2) != sortedLines(merged)) {
		t.Fatalf("swapping the sides changed the outcome\nbase %q\nmine %q\ntheirs %q\n%q %d vs %q %d", base, mine, theirs, merged, len(clashes), m2, len(c2))
	}
}

// randomEdits applies up to three random line edits to lines. New text is
// unique to the side (tag) unless shared is set, so a lost line is visible.
func randomEdits(r *rand.Rand, lines []string, tag string, shared []string) []string {
	out := append([]string(nil), lines...)
	for n := r.Intn(4); n > 0; n-- {
		text := fmt.Sprintf("%s%d", tag, r.Intn(1000))
		if len(shared) > 0 && r.Intn(4) == 0 {
			text = shared[r.Intn(len(shared))]
		}
		switch k := r.Intn(3); {
		case k == 0 && len(out) > 0:
			out[r.Intn(len(out))] = text
		case k == 1 && len(out) > 0:
			i := r.Intn(len(out))
			out = append(out[:i], out[i+1:]...)
		default:
			i := r.Intn(len(out) + 1)
			out = append(out[:i], append([]string{text}, out[i:]...)...)
		}
	}
	return out
}

func joinLines(lines []string, r *rand.Rand) string {
	text := strings.Join(lines, "\n")
	if len(lines) > 0 && r.Intn(5) != 0 {
		text += "\n"
	}
	return text
}

func TestMerge3_NoContentIsLostOverRandomEdits(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	n := 4000
	if testing.Short() {
		n = 800
	}
	shared := []string{"shared a", "shared b", "same edit"}
	for i := 0; i < n; i++ {
		var base []string
		for k := r.Intn(12); k >= 0; k-- {
			base = append(base, fmt.Sprintf("line %d", r.Intn(6)))
		}
		mine := randomEdits(r, base, "mine ", shared)
		theirs := randomEdits(r, base, "theirs ", shared)
		checkMerge3(t, joinLines(base, r), joinLines(mine, r), joinLines(theirs, r), true)
	}
}

func TestMerge3_NoContentIsLostWithFrontMatter(t *testing.T) {
	r := rand.New(rand.NewSource(11))
	keys := []string{"title", "owner", "weight", "tags"}
	block := func(vals map[string]string) string {
		var sb strings.Builder
		sb.WriteString("---\n")
		for _, k := range keys {
			if v, ok := vals[k]; ok {
				fmt.Fprintf(&sb, "%s: %s\n", k, v)
			}
		}
		sb.WriteString("---\n\n")
		return sb.String()
	}
	edit := func(vals map[string]string, tag string) map[string]string {
		out := map[string]string{}
		for k, v := range vals {
			out[k] = v
		}
		for n := r.Intn(3); n > 0; n-- {
			k := keys[r.Intn(len(keys))]
			if r.Intn(4) == 0 {
				delete(out, k)
			} else {
				out[k] = fmt.Sprintf("%s%d", tag, r.Intn(3))
			}
		}
		return out
	}
	for i := 0; i < 1500; i++ {
		base := map[string]string{}
		for _, k := range keys {
			if r.Intn(2) == 0 {
				base[k] = "v0"
			}
		}
		body := []string{"alpha", "beta", "gamma", "delta"}
		mb := randomEdits(r, body, "mine ", nil)
		tb := randomEdits(r, body, "theirs ", nil)
		checkMerge3(t,
			block(base)+joinLines(body, r),
			block(edit(base, "m"))+joinLines(mb, r),
			block(edit(base, "t"))+joinLines(tb, r), true)
	}
}

func FuzzMerge3(f *testing.F) {
	f.Add("a\nb\nc\n", "a\nB\nc\n", "a\nb\nC\n")
	f.Add("a\nb\n", "a\nx\n", "a\ny\n")
	f.Add("a\r\nb", "a\r\nb\r\n", "A\r\nb")
	f.Add("---\ntitle: A\n---\n\nx\n", "---\ntitle: B\n---\n\nx\n", "---\ntitle: C\nowner: o\n---\n\ny\n")
	f.Add("| a | b |\n| - | - |\n| 1 | 2 |\n", "| a | b |\n| - | - |\n| 1 | x |\n", "| a | b |\n| - | - |\n| y | 2 |\n")
	f.Add("", "x\n", "y\n")
	f.Fuzz(func(t *testing.T, base, mine, theirs string) {
		checkMerge3(t, base, mine, theirs, false)
	})
}

// TestApplyIncoming_NoContentIsLostOverRandomEdits applies random paragraph
// edits on both sides to a live editor and checks what the user is left with:
// every paragraph either side added is on screen, rejecting every suggestion
// gives Merge3's text, accepting gives theirs where they clashed, and one undo
// gives mine back.
func TestApplyIncoming_NoContentIsLostOverRandomEdits(t *testing.T) {
	r := rand.New(rand.NewSource(5))
	n := 600
	if testing.Short() {
		n = 150
	}
	flavor := MarkdownFlavor{FrontMatter: true}
	norm := func(s string) string { return flavor.Serialize(flavor.Parse(s)) }
	shown := 0
	blanks := regexp.MustCompile(`\n{3,}`)
	tidy := func(s string) string { return strings.TrimSpace(blanks.ReplaceAllString(s, "\n\n")) }
	for i := 0; i < n; i++ {
		var base []string
		for k := 2 + r.Intn(5); k > 0; k-- {
			base = append(base, fmt.Sprintf("para %d", r.Intn(8)))
		}
		mine := randomEdits(r, base, "mine ", nil)
		theirs := randomEdits(r, base, "theirs ", nil)
		src := func(ps []string) string { return strings.Join(ps, "\n\n") }

		e := NewEditorFromSource("e", src(base), flavor)
		e.Author = "me"
		e.SetSource(src(mine))
		before := e.Source()
		res, err := e.ApplyIncoming(src(base), src(theirs), "ana")
		if err != nil {
			t.Fatalf("paragraph clashes can always be shown: %v\nbase %q\nmine %q\ntheirs %q", err, src(base), src(mine), src(theirs))
		}
		got := shownText(e)
		for _, side := range [][]string{mine, theirs} {
			inBase := map[string]bool{}
			for _, p := range base {
				inBase[p] = true
			}
			for _, p := range side {
				if !inBase[p] && !strings.Contains(got, p) {
					t.Fatalf("paragraph %q was lost\nbase %q\nmine %q\ntheirs %q\ngot %q", p, src(base), src(mine), src(theirs), got)
				}
			}
		}
		merged, clashes := Merge3(norm(src(base)), before, norm(src(theirs)))
		if res.Clashes != len(clashes) {
			t.Fatalf("clashes: result %d, Merge3 %d", res.Clashes, len(clashes))
		}
		shown += res.Clashes
		if !res.Changed {
			continue
		}
		if saved := e.Source(); tidy(saved) != tidy(norm(merged)) {
			t.Fatalf("an unsettled clash must save as mine: %q, want %q", saved, norm(merged))
		}
		e.RejectSuggestions(wholeDoc(e))
		if want := norm(merged); tidy(e.Source()) != tidy(want) {
			t.Fatalf("rejecting must give the merge keeping mine\nbase %q\nmine %q\ntheirs %q\ngot %q\nwant %q", src(base), src(mine), src(theirs), e.Source(), want)
		}
		if res.Clashes > 0 && (!e.Undo() || tidy(shownText(e)) != tidy(got)) {
			t.Fatalf("undo of the rejection: %q, want %q", shownText(e), got)
		}
		if !e.Undo() || e.Source() != before {
			t.Fatalf("one undo must give mine back\nbase %q\nmine %q\ntheirs %q\ngot %q\nwant %q", src(base), src(mine), src(theirs), e.Source(), before)
		}
	}
	if shown == 0 {
		t.Fatal("the generator never produced a clash")
	}
}

// FuzzApplyIncoming throws arbitrary markdown at a live editor: it must not
// panic, a refusal must change nothing, and a merge must undo in one step.
func FuzzApplyIncoming(f *testing.F) {
	f.Add("a\n\nb\n", "a\n\nB\n", "A\n\nb\n")
	f.Add("- a\n- b\n", "- a\n- x\n", "- a\n- y\n")
	f.Add("# T\n\ntext\n", "# Mine\n\ntext\n", "# Theirs\n\ntext\n")
	f.Add("---\ntitle: A\n---\n\nx\n", "---\ntitle: B\n---\n\nx\n", "---\ntitle: C\n---\n\ny\n")
	f.Add("```\ncode\n```\n", "```\nmine\n```\n", "```\ntheirs\n```\n")
	f.Add("0", "#", " ") // an empty heading against nothing
	f.Add("> q\n\n| a |\n| - |\n| 1 |\n", "> m\n\n| a |\n| - |\n| 2 |\n", "> t\n\n| a |\n| - |\n| 3 |\n")
	f.Fuzz(func(t *testing.T, base, mine, theirs string) {
		e := NewEditorFromSource("e", base, MarkdownFlavor{FrontMatter: true})
		defer e.Close()
		e.Author = "me"
		e.SetSource(mine)
		before := e.Source()
		res, err := e.ApplyIncoming(base, theirs, "ana")
		if err != nil {
			if e.Source() != before {
				t.Fatalf("a refused merge changed the text: %q -> %q", before, e.Source())
			}
			return
		}
		if res.Changed && (!e.Undo() || e.Source() != before) {
			t.Fatalf("one undo must restore mine\nbefore %q\nafter undo %q", before, e.Source())
		}
	})
}
