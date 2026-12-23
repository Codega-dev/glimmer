package textinputshots

import "testing"

// TestVariantOutlinedDiffersFromLegacyOutlined guards textinput-variant-outlined
// against reusing the text of its twin, the textinput-outlined scene registered
// in scenes/scenes.go (Label Email, value user@example.com): identical text
// would render the two shots identically.
func TestVariantOutlinedDiffersFromLegacyOutlined(t *testing.T) {
	ti := shotOutlined().Make()
	if ti.Text() == "user@example.com" {
		t.Fatalf("textinput-variant-outlined must not reuse the text of its twin textinput-outlined in scenes/scenes.go: %q", ti.Text())
	}
}
