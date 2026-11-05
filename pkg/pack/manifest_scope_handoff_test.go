package pack_test

import (
	"strings"
	"testing"

	"github.com/backstop-ai/backstop-core/pkg/pack"
	"github.com/backstop-ai/backstop-core/pkg/pack/engine"
)

// manifest_scope_handoff_test.go (PLAN-ISSUE-234 TASK-002, CLM-001). The manifests
// are YAML TEXT driven through the production pack.ParseManifestFile.

// shEnginesYAML returns a pack.yml whose single engine `tool` carries the given
// scope_kind and scope_handoff lines (an empty line leaves that key out).
func shEnginesYAML(scopeKindLine, handoffLine string) string {
	block := "engines:\n  tool:\n    command: grep -rn -H -I\n    input_mode: none\n    gate_type: findings\n"
	for _, line := range []string{scopeKindLine, handoffLine} {
		if line != "" {
			block += "    " + line + "\n"
		}
	}
	return enginesPackYAML(block)
}

// TestManifest_ScopeHandoffRequiresProjectWide: scope_handoff: file resolves on a
// project-wide engine; on any other scope_kind, or with an unknown value, the
// manifest fails to parse with an error naming the engine and the key.
func TestManifest_ScopeHandoffRequiresProjectWide(t *testing.T) {
	t.Run("project-wide + file", func(t *testing.T) {
		m, err := pack.ParseManifestFile(writePackYAML(t, shEnginesYAML("scope_kind: project-wide", "scope_handoff: file")))
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		if got := m.Engines["tool"].Binding.ScopeHandoff; got != engine.ScopeHandoffFile {
			t.Errorf("Binding.ScopeHandoff = %q, want %q", got, engine.ScopeHandoffFile)
		}
	})
	for _, tc := range []struct{ name, kind, handoff string }{
		{"file-args + file", "scope_kind: file-args", "scope_handoff: file"},
		{"omitted scope_kind + file", "", "scope_handoff: file"},
		{"project-wide + bogus", "scope_kind: project-wide", "scope_handoff: bogus"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := pack.ParseManifestFile(writePackYAML(t, shEnginesYAML(tc.kind, tc.handoff)))
			if err == nil {
				t.Fatalf("must be a parse error, got binding %+v", m.Engines["tool"].Binding)
			}
			for _, want := range []string{`engine "tool"`, "scope_handoff"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("parse error must contain %q, got %q", want, err)
				}
			}
		})
	}
	t.Run("validator-driven engine (no command) + file", func(t *testing.T) {
		body := enginesPackYAML("engines:\n  tool:\n    command: \"\"\n    input_mode: none\n    scope_kind: project-wide\n    scope_handoff: file\n    gate_type: findings\n")
		if _, err := pack.ParseManifestFile(writePackYAML(t, body)); err == nil || !strings.Contains(err.Error(), "scope_handoff") {
			t.Errorf("a validator-driven engine must reject scope_handoff, got %v", err)
		}
	})
	t.Run("no key", func(t *testing.T) {
		m, err := pack.ParseManifestFile(writePackYAML(t, shEnginesYAML("scope_kind: project-wide", "")))
		if err != nil {
			t.Fatalf("parse: %v", err)
		}
		if got := m.Engines["tool"].Binding.ScopeHandoff; got != engine.ScopeHandoffNone {
			t.Errorf("Binding.ScopeHandoff = %q, want none", got)
		}
	})
}
