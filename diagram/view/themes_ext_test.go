package view_test

import (
	"github.com/ricochet2200/glimmer/diagram/view"
	"github.com/ricochet2200/glimmer/themes"
)

// init gives the in-package tests the themes they cannot import themselves:
// themes imports editors, and editors imports this package.
func init() { view.SetThemes(themes.Light, themes.Dark) }
