// Package orderlines is a designed glimmer file example: a sales-order page
// built by OrderLines.Build in order_lines.glimmer.go, whose only hand
// behaviour (order_lines.go) is bindData, bindConditions and save. It is the
// exemplar for "Behaviour in a designed file"
// (docs/kb/glimmer-files-and-catalog.md).
//
// **invariant:** OrderLines exposes no hand behaviour in order_lines.go beyond
// the data source and its generated codec (bindData), the one field
// condition (bindConditions) and the save action (ValidateAll then record);
// every per-widget fact — column Editors, Required, ValidationMessage,
// the hidden discount-code — is a typed field set in Build.
package orderlines
