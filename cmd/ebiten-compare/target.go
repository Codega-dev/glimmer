// target.go parses the command line's `path@version` arguments and locates
// the glimmer checkout this program builds from.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// target is one module version to build gpu-parity against: the module path
// and the version, split at the LAST '@' (a version never contains one, and a
// module path may).
type target struct {
	Path    string
	Version string
}

func (t target) String() string { return t.Path + "@" + t.Version }

// parseTargets validates at least two `path@version` arguments. Two is the
// minimum that makes a comparison: one version alone has nothing to be
// compared with.
func parseTargets(args []string) ([]target, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("need at least two path@version arguments, got %d", len(args))
	}
	out := make([]target, 0, len(args))
	for _, a := range args {
		i := strings.LastIndex(a, "@")
		if i <= 0 || i == len(a)-1 {
			return nil, fmt.Errorf("%q is not path@version", a)
		}
		out = append(out, target{Path: a[:i], Version: a[i+1:]})
	}
	return out, nil
}

// moduleRoot returns the directory of the glimmer module: the nearest
// ancestor of the working directory that holds a go.mod naming this module.
// Nothing here depends on where the binary sits, so the command works the same
// under `go run` from the root and from a subdirectory.
func moduleRoot() (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for dir := wd; ; dir = filepath.Dir(dir) {
		data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && strings.Contains(string(data), "module "+modulePath) {
			return dir, nil
		}
		if filepath.Dir(dir) == dir {
			return "", fmt.Errorf("no go.mod for %s above %s", modulePath, wd)
		}
	}
}

// modulePath is the glimmer module this command lives in.
const modulePath = "github.com/ricochet2200/glimmer"
