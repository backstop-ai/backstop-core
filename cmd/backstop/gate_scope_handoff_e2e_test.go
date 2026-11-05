package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGate_ScopeHandoff_AllModeAboveArgMaxStarts (PLAN-ISSUE-234 TASK-011,
// CLM-009), through the real CLI: `gate --all` over a project whose --all file list
// exceeds min(ARG_MAX, 2 MiB) bytes starts a scope_handoff: file engine, and the
// engine sees BACKSTOP_SCOPE_MODE=all with no scope file. (That no scope path
// reaches argv is CLM-003's unit test.)
//
// The fixture pack is SYNTHETIC (`acme/handoff`); its producer emits one SARIF
// result whose message echoes the two environment variables it received.
func TestGate_ScopeHandoff_AllModeAboveArgMaxStarts(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string, mode os.FileMode) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("mkdir for %s: %v", rel, err)
		}
		if err := os.WriteFile(p, []byte(body), mode); err != nil {
			t.Fatalf("write %s: %v", rel, err)
		}
	}

	write("backstop.yml", "project: scope-handoff-e2e\npacks:\n  acme/handoff: \"1.0.0\"\n", 0o644)
	write("backstop.lock", `packs:
  acme/handoff:
    name: acme/handoff
    version: 1.0.0
    source_type: local
    local_path: .backstop/packs/acme/handoff
    install_date: "2026-11-03T00:00:00Z"
`, 0o644)
	if err := os.MkdirAll(filepath.Join(root, "specs"), 0o755); err != nil {
		t.Fatalf("mkdir specs: %v", err)
	}
	write(".backstop/packs/acme/handoff/pack.yml", `name: acme/handoff
version: 1.0.0
language: generic
archetype: enforcement
description: Synthetic pack whose engine takes the gate scope through scope_handoff.
engines:
  acme-scan:
    command: true
    producer: scripts/report-scope.sh
    input_mode: none
    scope_kind: project-wide
    scope_handoff: file
    exempt_from_scope_filter: true
    category: mechanism
    gate_type: findings
content:
  ruleset:
    version: 1.0.0
    rules:
      - id: acme-scan-rule
        standard: inline standard text
        risk_class: correctness
        engine: acme-scan
        category: mechanism
`, 0o644)
	write(".backstop/packs/acme/handoff/scripts/report-scope.sh", `#!/bin/sh
printf '{"version":"2.1.0","runs":[{"results":[{"ruleId":"acme-scope","level":"warning","message":{"text":"MODE=%s FILE=%s"},"locations":[{"physicalLocation":{"artifactLocation":{"uri":"backstop.yml"},"region":{"startLine":1}}}]}]}]}' "$BACKSTOP_SCOPE_MODE" "${BACKSTOP_SCOPE_FILE:-unset}"
`, 0o755)

	// A flat dependency tree whose joined path bytes exceed 2 MiB, and so exceed
	// min(ARG_MAX, 2 MiB) on any host: above the argument limit wherever that limit
	// is ordinary, and still a bounded fixture where it is huge or unlimited.
	const required = 2 << 20
	dir := filepath.Join(root, "node_modules", "flat")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir node_modules: %v", err)
	}
	padding := strings.Repeat("a", 180)
	total := 0
	for i := 0; total <= required+64*1024; i++ {
		name := fmt.Sprintf("module-%s-%07d.js", padding, i)
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatalf("write dependency file: %v", err)
		}
		total += len("node_modules/flat/"+name) + 1
	}
	if total <= required {
		t.Fatalf("fixture path bytes %d do not exceed the required %d", total, required)
	}

	stdout, stderr, _ := runGateCommand(t, root, "--all")
	combined := stdout + stderr
	for _, bad := range []string{"never started", "argument list too long"} {
		if strings.Contains(combined, bad) {
			t.Fatalf("the scope_handoff engine did not start (%q):\n%s", bad, tail(combined, 2000))
		}
	}
	if !strings.Contains(combined, "MODE=all FILE=unset") {
		t.Errorf("the engine must run with BACKSTOP_SCOPE_MODE=all and no scope file:\n%s", tail(combined, 2000))
	}
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}
