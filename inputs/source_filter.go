package inputs

import "github.com/ricochet2200/glimmer/data"

// filterSource is FilterSource's return shape: filtered paging from
// data.FilterRows plus the inner source's column layout, so a Tree bound
// to it renders exactly as it would against the unfiltered source.
type filterSource struct {
	data.PagedSource[Row]
	inner DataSource
}

func (f *filterSource) Columns() []TreeColumn { return f.inner.Columns() }

// FilterSource returns a clause-filtered view of src (data.MatchRow
// semantics — AND across clauses, matched against each Row's Record). The
// row-source counterpart of a server query's filter push-down: the widget
// can't tell a filtered function source from a smaller one.
func FilterSource(src DataSource, clauses ...data.RowClause) DataSource {
	return &filterSource{PagedSource: data.FilterRows(src, clauses...), inner: src}
}
