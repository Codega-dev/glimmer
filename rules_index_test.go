package glimmer_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// gateRule is one named conformance rule: the gate test and its helper
// tests, where it applies, and how many old violations its backlog lists
// (the index shows only whether that number is above zero).
type gateRule struct {
	Name     string
	Severity string   // always "Blocking" today
	Scope    []string // Go package patterns from the workspace root
	Tests    []string // every Test function that belongs to the rule; Tests[0] is the gate
	Page     string   // link target as written in the index
	Backlog  func() int
}
