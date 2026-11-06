package packval

import (
	"os"
	"path/filepath"
	"testing"
)

// phase1_scope_handoff_test.go (PLAN-ISSUE-234 TASK-002, CLM-001). packval decodes
// engines straight into engine.EngineBinding, so the project-wide requirement is
// checked by phase1-structural through the shared engine.ValidateScopeHandoff, and
// an unknown value fails the decode.

// shP1PackDir writes a minimal enforcement pack whose engine `tool` carries the
// given scope_kind and scope_handoff lines, and returns its dir.
func shP1PackDir(t *testing.T, scopeKindLine, handoffLine string) string {
	t.Helper()
	dir := t.TempDir()
	engineBlock := "  tool:\n    command: grep -rn -H -I\n    input_mode: none\n    gate_type: findings\n    exempt_from_scope_filter: true\n"
	for _, line := range []string{scopeKindLine, handoffLine} {
		if line != "" {
			engineBlock += "    " + line + "\n"
		}
	}
	body := `name: acme/scope-handoff
version: 1.0.0
language: generic
archetype: enforcement
description: ISSUE-234 phase1 fixture
engines:
` + engineBlock + `content:
  ruleset:
    version: 1.0.0
    rules:
      - id: marker
        engine: tool
        risk_class: correctness
`
	if err := os.WriteFile(filepath.Join(dir, "pack.yml"), []byte(body), 0o644); err != nil {
		t.Fatalf("write pack.yml: %v", err)
	}
	return dir
}

// TestPhase1_ScopeHandoffRequiresProjectWide (CLM-001, supporting).
func TestPhase1_ScopeHandoffRequiresProjectWide(t *testing.T) {
	t.Run("file-args + file", func(t *testing.T) {
		res := NewPipeline(shP1PackDir(t, "scope_kind: file-args", "scope_handoff: file"), PipelineOptions{Mode: "check"}).Run()
		p1 := secP1Phase(t, res, "phase1-structural")
		named := false
		for _, e := range p1.Errors {
			if e.Check == "engine-scope-handoff" && e.ManifestPath == "engines.tool.scope_handoff" {
				named = true
			}
		}
		if p1.Status != "fail" || !named {
			t.Errorf("want a failing phase1 with an engine-scope-handoff error at engines.tool.scope_handoff, got %q %+v", p1.Status, p1.Errors)
		}
	})
	t.Run("project-wide + file", func(t *testing.T) {
		res := NewPipeline(shP1PackDir(t, "scope_kind: project-wide", "scope_handoff: file"), PipelineOptions{Mode: "check"}).Run()
		p1 := secP1Phase(t, res, "phase1-structural")
		for _, e := range p1.Errors {
			if e.Check == "engine-scope-handoff" {
				t.Errorf("project-wide + file must not raise engine-scope-handoff, got %+v", e)
			}
		}
		if p1.Checks != 7 {
			t.Errorf("phase1-structural reports %d checks, want 7 (engine-scope-handoff added)", p1.Checks)
		}
	})
	t.Run("validator-driven engine + file", func(t *testing.T) {
		dir := t.TempDir()
		body := `name: acme/scope-handoff
version: 1.0.0
language: generic
archetype: enforcement
description: ISSUE-234 phase1 fixture
engines:
  tool:
    command: ""
    input_mode: none
    scope_kind: project-wide
    scope_handoff: file
    gate_type: findings
content:
  ruleset:
    version: 1.0.0
    rules:
      - id: marker
        engine: tool
        risk_class: correctness
`
		if err := os.WriteFile(filepath.Join(dir, "pack.yml"), []byte(body), 0o644); err != nil {
			t.Fatalf("write pack.yml: %v", err)
		}
		p1 := secP1Phase(t, NewPipeline(dir, PipelineOptions{Mode: "check"}).Run(), "phase1-structural")
		named := false
		for _, e := range p1.Errors {
			if e.Check == "engine-scope-handoff" && e.ManifestPath == "engines.tool.scope_handoff" {
				named = true
			}
		}
		if p1.Status != "fail" || !named {
			t.Errorf("a validator-driven engine must reject scope_handoff, got %q %+v", p1.Status, p1.Errors)
		}
	})
	t.Run("unknown value", func(t *testing.T) {
		res := NewPipeline(shP1PackDir(t, "scope_kind: project-wide", "scope_handoff: bogus"), PipelineOptions{Mode: "check"}).Run()
		p1 := secP1Phase(t, res, "phase1-structural")
		if p1.Status != "fail" || len(p1.Errors) == 0 || p1.Errors[0].Check != "parse-manifest" {
			t.Errorf("an unknown scope_handoff must be a parse-manifest error, got %+v", p1)
		}
	})
}
