package inputs

import (
	"github.com/ricochet2200/glimmer/theme"
)

// UseCellVariant shrinks the field when the Tree mounts it as a cell: a
// Medium field fills the default row and touches both dividers, so the
// in-cell density contract renders fields Small (owner decision
// 2026-12-07). An explicit Small or Large is the author's choice and is
// kept — Medium is the zero value and reads as unset.
//
// **invariant:** UseCellVariant is idempotent — Small stays Small, Large
// stays Large.
func (n *NumberInput) UseCellVariant() {
	if n.Size() == theme.TextInputSizeMedium {
		n.SetSize(theme.TextInputSizeSmall)
	}
}
