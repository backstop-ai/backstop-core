package packval

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSandboxRunStdout_StripsInheritedScopeHandoff (PLAN-ISSUE-234, CLM-014): a
// sandboxed pack child (a convert, a validator) never sees a BACKSTOP_SCOPE_* value
// inherited from the parent process, in native and external mode alike. The linux
// helper's filterHelperEnv is covered by build and inspection only on this host.
func TestSandboxRunStdout_StripsInheritedScopeHandoff(t *testing.T) {
	t.Setenv(ScopeModeEnvVar, "diff")
	t.Setenv(ScopeFileEnvVar, filepath.Join(os.TempDir(), "stale-scope"))
	t.Setenv("UNRELATED_KEEP", "kept")
	packDir := t.TempDir()
	script := filepath.Join(packDir, "print-env.sh")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nenv\n"), 0o755); err != nil {
		t.Fatalf("write script: %v", err)
	}
	for _, mode := range []SandboxMode{SandboxModeNative, SandboxModeExternal} {
		t.Run(string(mode), func(t *testing.T) {
			runner, err := NewSandboxRunner(mode)
			if err != nil {
				t.Fatalf("NewSandboxRunner: %v", err)
			}
			res, err := runner.RunStdout(script, nil, packDir, nil)
			if err != nil {
				t.Fatalf("RunStdout: %v", err)
			}
			env := "\n" + string(res.Output)
			for _, key := range []string{ScopeModeEnvVar, ScopeFileEnvVar} {
				if strings.Contains(env, "\n"+key+"=") {
					t.Errorf("inherited %s reached the sandboxed child", key)
				}
			}
			if !strings.Contains(env, "\nUNRELATED_KEEP=kept") {
				t.Error("an unrelated variable must still pass through")
			}
		})
	}
}
