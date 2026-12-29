package glimmer_test

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

var (
	ciSiblingReplace = regexp.MustCompile(`(?m)^\s*replace\s+\S+\s*=>\s*\.\./([^\s]+)`)
	ciGoCommand      = regexp.MustCompile(`\bgo\s+(build|vet|test|install|mod|run|list|env)\b`)
	tinygoDocVersion = regexp.MustCompile(`TinyGo \*\*([0-9]+\.[0-9]+\.[0-9]+)\*\*`)
	hexSHA256        = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// ciWorkflow is the slice of a workflow the conformance tests inspect.
type ciWorkflow struct {
	Jobs map[string]struct {
		Env   map[string]any `yaml:"env"`
		Steps []struct {
			Run  string `yaml:"run"`
			Uses string `yaml:"uses"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

func parseCIWorkflow(t *testing.T, path string) (ciWorkflow, []byte) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var wf ciWorkflow
	if err := yaml.Unmarshal(raw, &wf); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	if len(wf.Jobs) == 0 {
		t.Fatalf("%s declares no jobs", path)
	}
	return wf, raw
}

func checkCIWorkflowClean(t *testing.T, path string, raw []byte) {
	t.Helper()
	text := string(raw)
	if strings.Contains(text, "secrets.") {
		t.Errorf("%s contains secrets.; CI takes no secret", path)
	}
	if strings.Contains(text, "token:") {
		t.Errorf("%s contains token:; CI uses no token", path)
	}
	goMod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	for _, m := range ciSiblingReplace.FindAllStringSubmatch(string(goMod), -1) {
		name := strings.SplitN(m[1], "/", 2)[0]
		if name != "" && strings.Contains(text, name) {
			t.Errorf("%s names sibling repository %q; the sibling list belongs to go.mod", path, name)
		}
	}
}

func checkGoJobsCloneSiblings(t *testing.T, path string, wf ciWorkflow) {
	t.Helper()
	checked := 0
	for jobName, job := range wf.Jobs {
		runsGo, callsScript := false, false
		for _, step := range job.Steps {
			if ciGoCommand.MatchString(step.Run) {
				runsGo = true
			}
			if strings.Contains(step.Run, ".github/clone-siblings.sh") {
				callsScript = true
			}
		}
		if !runsGo {
			continue
		}
		checked++
		if !callsScript {
			t.Errorf("job %q in %s runs Go but does not call .github/clone-siblings.sh", jobName, path)
		}
	}
	if checked == 0 {
		t.Errorf("%s declares no job that runs Go", path)
	}
}

// TestCIClonesSiblingsFromGoMod enforces the CI rule: the workflow finds its
// sibling modules from go.mod instead of a committed list, so every job that
// runs Go calls .github/clone-siblings.sh; neither the workflow nor the script
// carries a secret or a token; and no sibling name named by go.mod is written
// in the workflow.
func TestCIClonesSiblingsFromGoMod(t *testing.T) {
	workflowPath := filepath.Join(".github", "workflows", "ci.yml")
	scriptPath := filepath.Join(".github", "clone-siblings.sh")

	wf, workflowRaw := parseCIWorkflow(t, workflowPath)
	scriptRaw, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatalf("read %s: %v", scriptPath, err)
	}
	checkCIWorkflowClean(t, workflowPath, workflowRaw)
	checkCIWorkflowClean(t, scriptPath, scriptRaw)
	checkGoJobsCloneSiblings(t, workflowPath, wf)
}

// TestCIBuildsWithTinyGo holds ci.yml to a job that runs the TinyGo build test
// with TinyGo installed: the test skips where TinyGo is missing, so without
// this job nothing would run it. The version is the one docs/kb/tinygo.md
// names, and its download is checked against a SHA-256.
func TestCIBuildsWithTinyGo(t *testing.T) {
	workflowPath := filepath.Join(".github", "workflows", "ci.yml")
	wf, _ := parseCIWorkflow(t, workflowPath)

	doc, err := os.ReadFile(filepath.Join("docs", "kb", "tinygo.md"))
	if err != nil {
		t.Fatalf("read docs/kb/tinygo.md: %v", err)
	}
	m := tinygoDocVersion.FindStringSubmatch(string(doc))
	if m == nil {
		t.Fatal("docs/kb/tinygo.md names no TinyGo version")
	}
	job, ok := wf.Jobs["tinygo"]
	if !ok {
		t.Fatalf("%s has no tinygo job", workflowPath)
	}
	if v := job.Env["TINYGO_VERSION"]; v != m[1] {
		t.Errorf("%s installs TinyGo %v, docs/kb/tinygo.md names %s", workflowPath, v, m[1])
	}
	if sha, _ := job.Env["TINYGO_SHA256"].(string); !hexSHA256.MatchString(sha) {
		t.Errorf("%s does not pin a SHA-256 for the TinyGo download (got %q)", workflowPath, sha)
	}
	var run strings.Builder
	for _, step := range job.Steps {
		run.WriteString(step.Run + "\n")
	}
	// "tinygo version" fails the job when the install did not take, where the
	// test alone would skip and pass.
	for _, want := range []string{"sha256sum -c", "tinygo version", "./tests/tinygo/"} {
		if !strings.Contains(run.String(), want) {
			t.Errorf("the tinygo job in %s does not run %q", workflowPath, want)
		}
	}
}
