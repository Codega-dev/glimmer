package uml

import (
	"testing"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/theme"
)

func TestCard_BuildHeaderAndSections(t *testing.T) {
	c := Card{
		NodeID: "n",
		Header: "Hello",
		Sections: []Section{
			{Title: "fields", Rows: []core.Widget{
				inputs.NewLabel("r0", "row a"),
				inputs.NewLabel("r1", "row b"),
			}},
			{Title: "methods", Rows: []core.Widget{
				inputs.NewLabel("r2", "m a"),
			}, Collapsed: true},
		},
	}
	w := c.Build()
	if w == nil {
		t.Fatal("Build returned nil")
	}
	if hdr := core.FindByID(w, "uml_card_n_hdr"); hdr == nil {
		t.Fatal("expected header label uml_card_n_hdr to exist")
	}
	// Each section's body container is added even when Collapsed (it's
	// inside the Collapsible). Look up both bodies by id.
	if core.FindByID(w, "uml_card_n_body0") == nil {
		t.Fatal("expected body0 to exist")
	}
	if core.FindByID(w, "uml_card_n_body1") == nil {
		t.Fatal("expected body1 to exist")
	}
}

func TestCard_HeaderAccentPicksToken(t *testing.T) {
	tok := theme.Active().Tokens

	def := Card{NodeID: "d", Header: "Default", Accent: CardDefault}.Build()
	hdr := core.FindByID(def, "uml_card_d_hdr")
	if hdr == nil || hdr.Style() == nil || hdr.Style().BackgroundColor == nil {
		t.Fatal("default header missing background color")
	}
	if got := *hdr.Style().BackgroundColor; got != tok.Surface {
		t.Errorf("default header bg = %v, want Surface %v", got, tok.Surface)
	}

	prim := Card{NodeID: "p", Header: "Primary", Accent: CardPrimary}.Build()
	phdr := core.FindByID(prim, "uml_card_p_hdr")
	if phdr == nil || phdr.Style() == nil || phdr.Style().BackgroundColor == nil {
		t.Fatal("primary header missing background color")
	}
	if got := *phdr.Style().BackgroundColor; got != tok.Primary {
		t.Errorf("primary header bg = %v, want Primary %v", got, tok.Primary)
	}
}

func TestCard_EmptySectionsBuildSafely(t *testing.T) {
	c := Card{NodeID: "e", Header: "empty"}
	if w := c.Build(); w == nil {
		t.Fatal("Build with no sections returned nil")
	}
	c2 := Card{NodeID: "e2", Header: "h", Sections: []Section{{Title: "fields"}}}
	if w := c2.Build(); w == nil {
		t.Fatal("Build with empty rows returned nil")
	}
}

// TestCard_SubscribeHeaderCommitAndDeleted: subscribers make the header
// editable; Deletable shows the control and a click publishes.
func TestCard_SubscribeHeaderCommitAndDeleted(t *testing.T) {
	c := Card{NodeID: "s", Header: "h", Deletable: true}
	var committed string
	deleted := 0
	c.SubscribeHeaderCommit(func(s string) { committed = s })
	c.SubscribeDeleted(func() { deleted++ })
	w := c.Build()
	var ed *EditableLabel
	var del *inputs.Button
	var walk func(core.Widget)
	walk = func(n core.Widget) {
		switch x := n.(type) {
		case *EditableLabel:
			ed = x
		case *inputs.Button:
			del = x
		}
		for _, ch := range n.Children() {
			walk(ch)
		}
	}
	walk(w)
	if ed == nil || del == nil {
		t.Fatalf("want EditableLabel and delete button; got %v %v", ed, del)
	}
	ed.commit.Publish("new")
	if committed != "new" {
		t.Errorf("committed = %q", committed)
	}
	del.TriggerClick()
	if deleted != 1 {
		t.Errorf("deleted = %d", deleted)
	}
}

// TestCard_FlatHeaderContentReplacesTheName: a flat card with HeaderContent
// draws that widget in place of the centred name, under the stereotype when
// there is one; a card that is not flat ignores it.
func TestCard_FlatHeaderContentReplacesTheName(t *testing.T) {
	mine := inputs.NewLabel("mine", "custom")
	w := Card{NodeID: "n", Header: "plain", Flat: true, HeaderContent: mine, Stereotype: "<<x>>"}.Build()
	if core.FindByID(w, "mine") == nil {
		t.Error("the header content is not in the card")
	}
	if core.FindByID(w, "uml_card_n_hdr_text") != nil {
		t.Error("the plain name is drawn beside the header content")
	}
	if core.FindByID(w, "uml_card_n_hdr_text_stereotype") == nil {
		t.Error("the stereotype is gone")
	}
	other := Card{NodeID: "m", Header: "plain", HeaderContent: inputs.NewLabel("ignored", "x")}.Build()
	if core.FindByID(other, "ignored") != nil || core.FindByID(other, "uml_card_m_hdr") == nil {
		t.Error("a card that is not flat used the header content")
	}
}
