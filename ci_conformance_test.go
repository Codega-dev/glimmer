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
)

// TestCIClonesSiblingsFromGoMod enforces the CI rule: the workflow finds its
// sibling modules from go.mod instead of a committed list, so every job that
// runs Go calls .github/clone-siblings.sh; neither the workflow nor the script
// carries a secret or a token; and no sibling name named by go.mod is written
// in the workflow.
func TestCIClonesSiblingsFromGoMod(t *testing.T) {
	workflowPath := filepath.Join(".github", "workflows", "ci.yml")
	scriptPath := filepath.Join(".github", "clone-siblings.sh")

	workflowRaw, err := os.ReadFile(workflowPath)
	if err != nil {
		t.Fatalf("read %s: %v", workflowPath, err)
	}
	scriptRaw, err := os.ReadFile(scriptPath)
	if err != nil {
		t.Fatalf("read %s: %v", scriptPath, err)
	}
	workflow := string(workflowRaw)
	script := string(scriptRaw)

	for name, text := range map[string]string{workflowPath: workflow, scriptPath: script} {
		if strings.Contains(text, "secrets.") {
			t.Errorf("%s contains secrets.; CI takes no secret", name)
		}
		if strings.Contains(text, "token:") {
			t.Errorf("%s contains token:; CI uses no token", name)
		}
	}

	goMod, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}
	for _, m := range ciSiblingReplace.FindAllStringSubmatch(string(goMod), -1) {
		name := strings.SplitN(m[1], "/", 2)[0]
		if name == "" {
			continue
		}
		if strings.Contains(workflow, name) {
			t.Errorf("%s names sibling repository %q; the sibling list belongs to go.mod", workflowPath, name)
		}
	}

	var wf struct {
		Jobs map[string]struct {
			Steps []struct {
				Run string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(workflowRaw, &wf); err != nil {
		t.Fatalf("parse %s: %v", workflowPath, err)
	}
	if len(wf.Jobs) == 0 {
		t.Fatalf("%s declares no jobs", workflowPath)
	}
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
			t.Errorf("job %q runs Go but does not call .github/clone-siblings.sh", jobName)
		}
	}
	if checked == 0 {
		t.Errorf("%s declares no job that runs Go", workflowPath)
	}
}
