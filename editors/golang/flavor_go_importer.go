//go:build !js

package golang

import (
	"context"
	"errors"
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// exportFiles remembers, per import path, where the go command put that
// package's export data, or that it could not say.
//
// **invariant:** an import path the go command could not resolve is remembered
// as unresolved, so a document that imports it costs one `go list` for the
// life of the process and not one per validation.
var exportFiles struct {
	mu    sync.Mutex
	files map[string]string
	fails map[string]error
}

// analyzerImporter returns the importer the analyzers' type-check resolves
// imports with. It reads each package's export data from the file `go list
// -export` names.
//
// go/importer.Default finds the standard library through the GOROOT compiled
// into the running binary. A binary built with -trimpath has none, so every
// import failed there, the type-check produced no types, and each analyzer
// that needs them reported nothing without saying why. The go command always
// knows its own GOROOT, so asking it works for either kind of build.
//
// **invariant:** the result does not depend on how the running binary was
// built, only on a go command being on PATH.
func analyzerImporter(fset *token.FileSet) types.Importer {
	return importer.ForCompiler(fset, "gc", exportData)
}

// exportData opens the export data of the package at path. It is the lookup
// function of analyzerImporter.
func exportData(path string) (io.ReadCloser, error) {
	exportFiles.mu.Lock()
	file, known := exportFiles.files[path]
	fail := exportFiles.fails[path]
	exportFiles.mu.Unlock()
	if fail != nil {
		return nil, fail
	}
	if known {
		// The build cache may have dropped the file since it was named;
		// then ask again below.
		if f, err := os.Open(file); err == nil {
			return f, nil
		}
	}
	file, err := listExport(path)
	exportFiles.mu.Lock()
	defer exportFiles.mu.Unlock()
	if exportFiles.files == nil {
		exportFiles.files = map[string]string{}
		exportFiles.fails = map[string]error{}
	}
	if err != nil {
		exportFiles.fails[path] = err
		return nil, err
	}
	exportFiles.files[path] = file
	return os.Open(file)
}

// listExportCommand is the program listExport runs. Tests replace it with a
// command that blocks.
var listExportCommand = "go"

// listExportTimeout bounds one listExport call. Tests shorten it.
var listExportTimeout = 30 * time.Second

// listExport asks the go command where the export data of path is, building
// it into the build cache when it is not there yet.
//
// It runs in the system temp directory, outside every module: an editor
// buffer is one file with no module of its own, so only the standard library
// resolves, and the go command can never be asked to rewrite the go.mod of
// whatever directory the application was started in.
//
// The command is bounded by listExportTimeout: a hung toolchain download, a
// locked build cache or a go wrapper waiting for input would otherwise block
// the validation worker forever. GOPROXY=off and GOTOOLCHAIN=local keep it from
// reaching the network. The error of a failed call is remembered by exportData,
// so a path that times out is not asked about again.
func listExport(path string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), listExportTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, listExportCommand, "list", "-export", "-f", "{{.Export}}", "--", path)
	cmd.Dir = os.TempDir()
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOTOOLCHAIN=local")
	// A child holding the output pipe open would keep Output waiting after
	// the kill; WaitDelay closes it.
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("go list -export %s timed out after %s", path, listExportTimeout)
		}
		return "", err
	}
	file := strings.TrimSpace(string(out))
	if file == "" {
		return "", errors.New("go list named no export data for " + path)
	}
	return file, nil
}
