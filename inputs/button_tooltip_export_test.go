package inputs

import "testing"

// ButtonHostedTip exposes the tooltip a Button hosts (nil when it hosts none)
// to the external button_tooltip tests, without widening the package API.
func ButtonHostedTip(b *Button) *ToolTip { return b.Label.overflow.tip }

// ButtonLabelDropped reports whether the button's last draw ellipsized its
// label, so a truncation test can prove its precondition.
func ButtonLabelDropped(b *Button) bool { return b.Label.overflow.droppedNow() }

// PlainFaceTheme installs the label matrix's bare theme. Its button labels
// paint in the plain UI face, the path that ellipsizes (a themed typography
// attr takes the rich-text path, which never truncates).
func PlainFaceTheme(t *testing.T) { matrixTheme(t) }
