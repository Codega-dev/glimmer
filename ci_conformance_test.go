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
	On   map[string]any `yaml:"on"`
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

// TestTinyGoWorkflowRules holds .github/workflows/tinygo.yml to the same
// rules as ci.yml, plus the TinyGo job's own: weekly and by hand, never on a
// push; no secret or token; Go jobs clone siblings from go.mod; the TinyGo
// version matches docs/kb/tinygo.md and its download is SHA-256 checked;
// the job builds with TinyGo, opens the page in headless Chrome with
// software WebGL, fails on a console panic, judges the screenshot with
// cmd/wasm-frame-check, and uploads the screenshot, console log and wasm
// size as artifacts.
func TestTinyGoWorkflowRules(t *testing.T) {
	workflowPath := filepath.Join(".github", "workflows", "tinygo.yml")
	wf, raw := parseCIWorkflow(t, workflowPath)
	text := string(raw)

	if _, ok := wf.On["push"]; ok {
		t.Errorf("%s triggers on push; the TinyGo job runs weekly and by hand only", workflowPath)
	}
	if _, ok := wf.On["schedule"]; !ok {
		t.Errorf("%s has no schedule trigger; the TinyGo job runs weekly", workflowPath)
	}
	if _, ok := wf.On["workflow_dispatch"]; !ok {
		t.Errorf("%s has no workflow_dispatch trigger; the TinyGo job runs by hand", workflowPath)
	}
	checkCIWorkflowClean(t, workflowPath, raw)
	checkGoJobsCloneSiblings(t, workflowPath, wf)

	doc, err := os.ReadFile(filepath.Join("docs", "kb", "tinygo.md"))
	if err != nil {
		t.Fatalf("read docs/kb/tinygo.md: %v", err)
	}
	m := tinygoDocVersion.FindStringSubmatch(string(doc))
	if m == nil {
		t.Fatal("docs/kb/tinygo.md names no TinyGo version")
	}
	pinned := false
	var sha string
	for _, job := range wf.Jobs {
		if v, ok := job.Env["TINYGO_VERSION"]; ok && v == m[1] {
			pinned = true
		}
		if s, ok := job.Env["TINYGO_SHA256"]; ok {
			sha, _ = s.(string)
		}
	}
	if !pinned {
		t.Errorf("%s does not pin TinyGo version %s from docs/kb/tinygo.md", workflowPath, m[1])
	}
	if !hexSHA256.MatchString(sha) {
		t.Errorf("%s does not pin a SHA-256 for the TinyGo download (got %q)", workflowPath, sha)
	}
	if !strings.Contains(text, "sha256sum -c") {
		t.Errorf("%s does not check the TinyGo download against its SHA-256", workflowPath)
	}
	if !strings.Contains(text, "tinygo build -target wasm") {
		t.Errorf("%s does not build the showcase with TinyGo", workflowPath)
	}
	if !strings.Contains(text, "wasm_exec.js") {
		t.Errorf("%s does not serve TinyGo's wasm_exec.js", workflowPath)
	}
	driverRaw, err := os.ReadFile(filepath.Join(".github", "tinygo", "run-headless.mjs"))
	if err != nil {
		t.Fatalf("read .github/tinygo/run-headless.mjs: %v", err)
	}
	for _, flag := range []string{"--use-gl=angle", "--use-angle=swiftshader-webgl", "--enable-unsafe-swiftshader"} {
		if !strings.Contains(string(driverRaw), flag) {
			t.Errorf(".github/tinygo/run-headless.mjs is missing the headless WebGL flag %s", flag)
		}
	}
	if !strings.Contains(text, "panic") {
		t.Errorf("%s does not fail on a console panic", workflowPath)
	}
	if !strings.Contains(text, "cmd/wasm-frame-check") {
		t.Errorf("%s does not judge the screenshot with cmd/wasm-frame-check", workflowPath)
	}
	for _, artifact := range []string{"screenshot.png", "console.log", "wasm-size"} {
		if !strings.Contains(text, artifact) {
			t.Errorf("%s does not upload %s as an artifact", workflowPath, artifact)
		}
	}
	if !strings.Contains(text, "upload-artifact") {
		t.Errorf("%s does not upload artifacts", workflowPath)
	}
}
