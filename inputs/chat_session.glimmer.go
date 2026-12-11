package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/theme"
)

// Build lays out one tab's body: the dismissible error banner stacked over
// the body slot, Space(2) apart. It declares structure only. The banner is a
// NotificationList in its stack layout showing one message, hidden until
// showError raises it; a hidden child takes no space and no gap, so a
// healthy session is all body. The body slot holds the tab's content, which
// wire fills (the built-in bare Chat, or the session factory's widget); it
// stretches both ways and takes whatever the banner leaves. wire()
// (chat_tabs.go) resolves the banner by id and subscribes its close.
func (chatSession *chatSession) Build() {
	chatSession.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(theme.GapUnitDefault)))
	chatSession.SetStretch(1, 1)
	_error := NewNotificationList(chatSession.ID() + ".error")
	_error.SetVisible(false)
	_error.MaxVisible = 1
	chatSession.AddChild(_error)
	_body := NewContainer(chatSession.ID() + ".body")
	catalog.ApplyVariant(_body, "Container", "Plain")
	_body.SetLayout(layout.NewVerticalLayout(theme.Active().Tokens.Space(0)))
	_body.SetStretch(1, 1)
	chatSession.AddChild(_body)
}
