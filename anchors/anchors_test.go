package anchors

import (
	"slices"
	"testing"
)

func TestSlug(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", ""},
		{"Tide tables", "tide-tables"},
		{"  Hello, World!  ", "hello-world"},
		{"API v2.0 (beta)", "api-v20-beta"},
		{"already-a-slug", "already-a-slug"},
		{"What's new?", "whats-new"},
		{"1+2=3", "123"},
		{"Ropes & Knots", "ropes--knots"},
		{"Multiple--Hyphens", "multiple--hyphens"},
		{"Trailing hyphen-", "trailing-hyphen-"},
		{"Many   spaces  here", "many---spaces--here"},
		{"Forward/slash", "forwardslash"},
		{`Backward\slash`, "backwardslash"},
		{"Under_score", "under_score"},
		{"Tab\tSpace", "tabspace"},
		{"Non\u00a0breaking", "nonbreaking"},
		{"Über uns", "über-uns"},
		{"ÉCOLE Française", "école-française"},
		{"Resumé", "resumé"},
		{"Добрый день", "добрый-день"},
		{"God is good: 神真美好", "god-is-good-神真美好"},
		{"٣ items", "٣-items"},
		{"🤝 Welcome", "-welcome"},
		{"👁️ Lookout", "-lookout"},
		{"🔥 Fire 🔥", "-fire-"},
		{"🤝", ""},
	} {
		got := Slug(c.in)
		if got != c.want {
			t.Errorf("Slug(%q) = %q, want %q", c.in, got, c.want)
		}
		if again := Slug(got); again != got {
			t.Errorf("Slug(%q) = %q: a slug changes when it is slugged", got, again)
		}
	}
}

func TestNamer(t *testing.T) {
	for _, c := range []struct{ in, want []string }{
		{in: []string{"Tides", "Tides", "tides!"}, want: []string{"tides", "tides-1", "tides-2"}},
		// The number a repeated heading would get is taken by one that has it in its text.
		{in: []string{"Pier", "Pier", "Pier 1"}, want: []string{"pier", "pier-1", "pier-1-1"}},
		{in: []string{"Pier", "Pier 1", "Pier"}, want: []string{"pier", "pier-1", "pier-2"}},
		{in: []string{"Über", "über", "Uber"}, want: []string{"über", "über-1", "uber"}},
		{in: []string{"🤝", "🤝", "-"}, want: []string{"", "", "-"}},
	} {
		var n Namer
		var got []string
		for _, h := range c.in {
			got = append(got, n.Name(h))
		}
		if !slices.Equal(got, c.want) {
			t.Errorf("%q: %q, want %q", c.in, got, c.want)
		}
	}
}
