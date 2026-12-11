package inputs

// Build lays out this widget's initial child tree. It declares structure
// only — sessions mirror the live open-session list (NewSession with
// computed ids), so membership stays data-driven in Go (NewSession in
// chat_tabs.go). Build establishes the static tab shell and its product
// chrome (closable tabs, the "+" new-session affordance); subscriptions
// live in wire() (chat_tabs.go).
//
// The "+" is product behaviour here (new session), not designer chrome — the
// tabs opt in with ShowAddButton so the gate keeps rendering it.
func (chatTabs *ChatTabs) Build() {
	chatTabs.SetStretch(1, 1)
	_tabs := NewTabView(chatTabs.ID() + ".tabs")
	_tabs.Closable = true
	_tabs.ShowAddButton = true
	chatTabs.AddChild(_tabs)
}
