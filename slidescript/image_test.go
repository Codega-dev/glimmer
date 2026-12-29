package slidescript

import "testing"

func TestImageName(t *testing.T) {
	for _, tc := range []struct {
		name, in, want string
		taken          []string
	}{
		{name: "slug and lower-case extension", in: "My Screenshot.PNG", want: "my-screenshot.png"},
		{name: "punctuation runs", in: "step 1 -- login!!.jpg", want: "step-1-login.jpg"},
		{name: "counter", in: "shot.png", want: "shot-2.png", taken: []string{"shot.png", "shot-1.png"}},
		{name: "no extension", in: "clipboard", want: "clipboard.png"},
		{name: "empty slug", in: "!!!.png", want: "image.png"},
		{name: "svg", in: "Diagram.SVG", want: "diagram.svg"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			taken := map[string]bool{}
			for _, n := range tc.taken {
				taken[n] = true
			}
			eq(t, ImageName(tc.in, taken), tc.want)
		})
	}
}

func TestImageMarkdown(t *testing.T) {
	name, md := ImageMarkdown("My Diagram.png", "image/png", nil)
	eq(t, []string{name, md}, []string{"my-diagram.png", "![my diagram](images/my-diagram.png)"})
	name, _ = ImageMarkdown("image.png", "image/png", nil)
	eq(t, name, "screenshot.png")
	name, _ = ImageMarkdown("", "image/jpeg", nil)
	eq(t, name, "screenshot.jpg")
	name, _ = ImageMarkdown("image.png", "image/png", map[string]bool{"screenshot.png": true})
	eq(t, name, "screenshot-1.png")
}

func TestImagePath(t *testing.T) {
	p, ok := ImagePath("![alt](images/shot.png)")
	eq(t, []any{p, ok}, []any{"images/shot.png", true})
	_, ok = ImagePath("just text")
	eq(t, ok, false)
}
