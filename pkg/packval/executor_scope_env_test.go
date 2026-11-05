package packval

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/backstop-ai/backstop-core/pkg/pack/engine"
)

// TestRunEngine_StripsInheritedScopeHandoff (PLAN-ISSUE-234 TASK-020, CLM-014): pack
// test runs engines with no gate scope, so a BACKSTOP_SCOPE_* value inherited from
// the parent process must never reach the child — on RunEngine and RunScaffoldTest
// alike. An unrelated variable still passes through.
func TestRunEngine_StripsInheritedScopeHandoff(t *testing.T) {
	t.Setenv(ScopeModeEnvVar, "diff")
	t.Setenv(ScopeFileEnvVar, filepath.Join(os.TempDir(), "stale-scope"))
	t.Setenv("UNRELATED_KEEP", "kept")
	record := func(t *testing.T, path string) string {
		t.Helper()
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("the child did not record its environment: %v", err)
		}
		return string(body)
	}
	check := func(t *testing.T, env string) {
		t.Helper()
		for _, key := range []string{ScopeModeEnvVar + "=", ScopeFileEnvVar + "="} {
			if strings.Contains(env, "\n"+key) || strings.HasPrefix(env, key) {
				t.Errorf("inherited %s reached the child", strings.TrimSuffix(key, "="))
			}
		}
		if !strings.Contains(env, "UNRELATED_KEEP=kept") {
			t.Error("an unrelated variable must still pass through")
		}
	}

	t.Run("RunEngine", func(t *testing.T) {
		packDir := convertFixturePackDir(t)
		envOut := filepath.Join(t.TempDir(), "env.txt")
		writeConvertFixtureScript(t, packDir, "produce.sh", "#!/bin/sh\nenv > '"+envOut+"'\n"+strings.TrimPrefix(producerSarifScript(1), "#!/bin/sh\n"))
		binding := engine.EngineBinding{Command: "must-not-run", Producer: "produce.sh"}
		if _, err := (&DefaultExecutor{}).RunEngine(packDir, binding, []string{"fixture.txt"}); err != nil {
			t.Fatalf("RunEngine: %v", err)
		}
		check(t, record(t, envOut))
	})

	t.Run("RunScaffoldTest", func(t *testing.T) {
		packDir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(packDir, "scaffold"), 0o755); err != nil {
			t.Fatal(err)
		}
		envOut := filepath.Join(t.TempDir(), "env.txt")
		if _, err := (&DefaultExecutor{}).RunScaffoldTest(packDir, "scaffold", "env > '"+envOut+"'"); err != nil {
			t.Fatalf("RunScaffoldTest: %v", err)
		}
		check(t, record(t, envOut))
	})
}
