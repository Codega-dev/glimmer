package editors

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ricochet2200/glimmer/print"
)

// calloutLabelOf is the label a callout box shows, "" for no label.
func calloutLabelOf(n Node) string {
	c, ok := n.(*calloutNode)
	if !ok || len(c.Children()) == 0 {
		return ""
	}
	if label, _ := c.Children()[0].Attr(calloutLabelAttr).(bool); !label {
		return ""
	}
	return blockSourceText(c.Children()[0])
}

// TestPrintCallouts reads the five kinds in both spellings, leaves another
// quotation alone, prints the words a caller gives, and cuts a callout that is
// longer than a sheet into closed boxes with one label.
func TestPrintCallouts(t *testing.T) {
	kinds := []struct{ word, label string }{
		{"NOTE", "Note"}, {"TIP", "Tip"}, {"IMPORTANT", "Important"}, {"WARNING", "Warning"}, {"CAUTION", "Caution"},
	}
	fills := map[string]bool{}
	for _, k := range kinds {
		spellings := map[string]string{
			"mark":         "> [!" + k.word + "]\n> body text\n",
			"mark, lower":  "> [!" + strings.ToLower(k.word) + "] body text\n",
			"bold":         "> **" + k.label + "**\n> body text\n",
			"bold, colon":  "> **" + k.label + ":** body text\n",
			"bold, colon2": "> **" + strings.ToUpper(k.word) + "**: body text\n",
			"bold, same":   "> **" + k.label + "** body text\n",
			"bold, apart":  "> **" + k.label + "**\n>\n> body text\n",
		}
		for name, src := range spellings {
			node := paperPages(t, src, 400, 300)[0][0]
			if got := calloutLabelOf(node); got != k.label {
				t.Errorf("%s %s: label %q, want %q", k.label, name, got, k.label)
				continue
			}
			if got := words(node.Children()[1:]...); got != "body text" {
				t.Errorf("%s %s: text %q, want %q", k.label, name, got, "body text")
			}
		}
		fills[k.label+": "+colourKey(paperPages(t, spellings["mark"], 400, 300)[0][0])] = true
	}
	if len(fills) != len(kinds) {
		t.Errorf("kinds share looks: %v", fills)
	}

	t.Run("a bold word alone is a callout, and a quotation is not", func(t *testing.T) {
		pages := paperPages(t, "> **Warning**\n\n> **Warnings** are not one\n\n> Just a quotation\n\n> [!INFO]\n> unknown\n", 400, 400)
		nodes := pages[0]
		if len(nodes) != 4 {
			t.Fatalf("blocks = %d, want 4", len(nodes))
		}
		if calloutLabelOf(nodes[0]) != "Warning" || len(nodes[0].Children()) != 1 {
			t.Errorf("the bold word alone: label %q with %d blocks", calloutLabelOf(nodes[0]), len(nodes[0].Children()))
		}
		for i, n := range nodes[1:] {
			c, ok := n.(*ContainerNode)
			if !ok || c.ChromeKind() != "blockquote" {
				t.Errorf("quotation %d prints as %T, want the bar", i+1, n)
			}
		}
	})

	t.Run("a caller's words", func(t *testing.T) {
		fl := printFlavor()
		opts := PrintOptions{Name: "p", Callouts: CalloutLabels{Warning: "Achtung"}}
		blocks := PrintBlocks(fl.Parse("> [!WARNING]\n> one\n\n> [!NOTE]\n> two\n"), fl, opts)
		var got []string
		for _, pg := range print.Paginate(blocks, nil, 400, 400) {
			for _, it := range pg.Items {
				got = append(got, calloutLabelOf(it.Widget.(*printBlock).node))
			}
		}
		if strings.Join(got, ",") != "Achtung,Note" {
			t.Errorf("labels = %v, want Achtung and the English Note", got)
		}
	})

	t.Run("one longer than a sheet", func(t *testing.T) {
		body := strings.Repeat("a line of the callout<br>", 80)
		pages := paperPages(t, "> [!CAUTION]\n> "+strings.ReplaceAll(body, "<br>", "\n>\n> ")+"end\n", 400, 260)
		if len(pages) < 3 {
			t.Fatalf("sheets = %d, want it cut over several", len(pages))
		}
		labels, lines := 0, 0
		for i, p := range pages {
			c, ok := p[0].(*calloutNode)
			if !ok {
				t.Fatalf("sheet %d starts with %T, want a box", i+1, p[0])
			}
			if calloutLabelOf(c) != "" {
				labels++
				if i != 0 {
					t.Errorf("sheet %d has the label", i+1)
				}
			}
			if c.Chrome == nil {
				t.Errorf("sheet %d's part has no box", i+1)
			}
			lines += strings.Count(words(c), "a line of the callout")
		}
		if labels != 1 || lines != 80 {
			t.Errorf("labels = %d, lines = %d; want 1 and 80", labels, lines)
		}
	})

	t.Run("the label stays with its text", func(t *testing.T) {
		// A tall picture that cannot be cut after the label: the label moves.
		src := "text\n\n> [!NOTE]\n> ![p](40x150)\n"
		pages := paperPages(t, src, 400, 190)
		for i, p := range pages {
			for _, n := range p {
				if c, ok := n.(*calloutNode); ok && len(c.Children()) == 1 {
					t.Errorf("sheet %d ends with a label alone", i+1)
				}
			}
		}
	})
}

// colourKey names how a callout looks: its fill and ink.
func colourKey(n Node) string {
	c := n.(*calloutNode).Chrome.(calloutChrome)
	return fmt.Sprint(c.fill, c.ink)
}

// TestPrintCalloutsAfterAnIcon: an icon before the word stays in the label, what
// the author added to the word stays with it, and after a warning icon a bold word
// of any language is a warning's label.
func TestPrintCalloutsAfterAnIcon(t *testing.T) {
	const icon = "![Warning](icon:warning)"
	for src, want := range map[string]string{
		"> " + icon + " **CAUTION**\n> body text\n":                  "Caution",
		"> **" + icon + " CAUTION:** body text\n":                    "Caution",
		"> " + icon + " **WARNING (Power supply):** body text\n":     "Warning (Power supply)",
		"> " + icon + " **ATTENZIONE**: body text\n":                 "ATTENZIONE",
		"> **" + icon + " Avertissement\u00a0:** body text\n":        "Avertissement",
		"> **NOTE (read first)** body text\n":                        "Note (read first)",
		"> " + icon + " **" + strings.Repeat("long ", 20) + "** x\n": "",
		"> " + icon + " body text\n":                                 "",
		"> ![Menu](icon:menu) **Open** the menu\n":                   "",
	} {
		node := paperPages(t, src, 400, 300)[0][0]
		if got := strings.TrimSpace(strings.ReplaceAll(calloutLabelOf(node), "\ufffc", "")); got != want {
			t.Errorf("%q: label %q, want %q", src, got, want)
			continue
		}
		if want == "" {
			continue
		}
		if got := words(node.Children()[1:]...); got != "body text" {
			t.Errorf("%q: text %q, want %q", src, got, "body text")
		}
		if hasIcon := iconNameOf(node.Children()[0].Children()[0]) == "warning"; hasIcon != strings.Contains(src, "icon:") {
			t.Errorf("%q: the label shows the icon: %v", src, hasIcon)
		}
	}
	fl := printFlavor()
	blocks := PrintBlocks(fl.Parse("> **Achtung:** eins\n"), fl, PrintOptions{Name: "p", Callouts: CalloutLabels{Caution: "Achtung"}})
	if got := calloutLabelOf(print.Paginate(blocks, nil, 400, 400)[0].Items[0].Widget.(*printBlock).node); got != "Achtung" {
		t.Errorf("the caller's own label makes %q, want a callout", got)
	}
}
