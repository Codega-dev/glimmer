// llmchat-demo opens one window holding a Chat bound to an
// OpenAI-compatible server via llmchat.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/ricochet2200/glimmer/core"
	"github.com/ricochet2200/glimmer/inputs"
	"github.com/ricochet2200/glimmer/layout"
	"github.com/ricochet2200/glimmer/llmchat"
	"github.com/ricochet2200/glimmer/mainwindow"
	"github.com/ricochet2200/glimmer/theme"
	"github.com/ricochet2200/glimmer/themes"
)

func main() {
	url := flag.String("url", "", "base URL before /chat/completions (required)")
	key := flag.String("key", "", "bearer token")
	model := flag.String("model", "", "default model id")
	flag.Parse()
	if *url == "" {
		log.Fatal("-url is required")
	}
	theme.SetTheme(themes.Dark())

	client := llmchat.NewClient(*url)
	if *key != "" {
		client.SetBearer(*key)
	}
	if models, err := client.Models(context.Background()); err == nil {
		_ = models
	}
	sess := llmchat.NewSession(client)
	if *model != "" {
		sess.SetDefaultModel(*model)
	}

	chat := inputs.NewChat("chat")
	if models, err := client.Models(context.Background()); err == nil {
		chat.SetModels(models)
	}
	sess.SetApprover(chat)
	chat.SetService(sess)

	root := core.NewBaseWidget("root")
	root.SetLayout(layout.NewVerticalLayout(0))
	root.AddChild(chat)

	mw := mainwindow.NewMainWindow(root)
	if err := mainwindow.NewGame(mw).Run("llmchat demo", 900, 700); err != nil {
		log.Fatal(err)
	}
}
