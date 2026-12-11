package inputs

import (
	"github.com/ricochet2200/glimmer/catalog"
	"github.com/ricochet2200/glimmer/core"
)

func init() {
	catalog.Register(catalog.Widget{
		Name:        "ChatTabs",
		Summary:     "Tabbed workspace of chat sessions; each tab is a Chat with a dismissible per-tab error banner and a + affordance for new sessions.",
		Category:    "inputs",
		Constructor: "NewChatTabs",
		Qualifier:   "inputs",
		Signals: []catalog.SignalEntry{
			{Name: "NewSession", ParamType: "*Chat"},
			{Name: "SessionClosed", ParamType: "ChatTabsClosed"},
			{Name: "ActiveChanged", ParamType: "*Chat"},
			{Name: "RenameRequested", ParamType: "*Chat"},
		},
		New: func(id string) core.Widget { return NewChatTabs(id) },
	})
	catalog.RegisterBuiltinVariant(catalog.Variant{
		Base:            "ChatTabs",
		Name:            "Default",
		Summary:         "Composes Chat instances in a closable tab strip and has no own look; style each session's Chat instead.",
		InspectorFields: []string{},
	})
}
