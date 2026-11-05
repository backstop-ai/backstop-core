package check

import (
	"context"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

// TestExecCommandRunner_WithExtraEnv (PLAN-ISSUE-234 TASK-003, CLM-002): the
// extended runner's children see the base environment (Env, or the parent's when
// Env is nil) plus the extras, an extra replaces an inherited entry of the same
// key, Dir carries over, and the original runner is never changed.
func TestExecCommandRunner_WithExtraEnv(t *testing.T) {
	// The production runner can carry an engine's scope handoff.
	if _, ok := CommandRunner(&ExecCommandRunner{}).(EnvExtender); !ok {
		t.Fatal("*ExecCommandRunner must implement EnvExtender")
	}
	if runtime.GOOS == "windows" {
		t.Skip("shell fixture is POSIX-only")
	}
	print := func(t *testing.T, r CommandRunner, script string) string {
		t.Helper()
		out, err := r.RunStdout(context.Background(), "/bin/sh", "-c", script)
		if err != nil {
			t.Fatalf("run: %v", err)
		}
		return string(out)
	}

	t.Run("explicit Env plus extras", func(t *testing.T) {
		base := &ExecCommandRunner{Env: []string{"KEEP=base"}}
		ext := base.WithExtraEnv("EXTRA_ONE=1", "EXTRA_TWO=2")
		if got := print(t, ext, `printf '%s|%s|%s|%s' "$KEEP" "$EXTRA_ONE" "$EXTRA_TWO" "${RUNNER_INHERITED-unset}"`); got != "base|1|2|unset" {
			t.Errorf("child env = %q, want base|1|2|unset", got)
		}
	})

	t.Run("nil Env inherits the parent", func(t *testing.T) {
		t.Setenv("RUNNER_INHERITED", "parent")
		ext := (&ExecCommandRunner{}).WithExtraEnv("EXTRA_ONE=1")
		if got := print(t, ext, `printf '%s|%s' "$RUNNER_INHERITED" "$EXTRA_ONE"`); got != "parent|1" {
			t.Errorf("child env = %q, want parent|1", got)
		}
	})

	t.Run("extra replaces an inherited key", func(t *testing.T) {
		t.Setenv("BACKSTOP_SCOPE_MODE", "stale")
		ext := (&ExecCommandRunner{Env: []string{"BACKSTOP_SCOPE_MODE=also-stale"}}).WithExtraEnv("BACKSTOP_SCOPE_MODE=diff")
		got := print(t, ext, `env | grep -c '^BACKSTOP_SCOPE_MODE=' | tr -d ' '; printf '%s' "$BACKSTOP_SCOPE_MODE"`)
		if got != "1\ndiff" {
			t.Errorf("child sees %q, want exactly one BACKSTOP_SCOPE_MODE=diff", got)
		}
		inheritedExt := (&ExecCommandRunner{}).WithExtraEnv("BACKSTOP_SCOPE_MODE=all")
		if got := print(t, inheritedExt, `env | grep -c '^BACKSTOP_SCOPE_MODE=' | tr -d ' '; printf '%s' "$BACKSTOP_SCOPE_MODE"`); got != "1\nall" {
			t.Errorf("nil-Env child sees %q, want exactly one BACKSTOP_SCOPE_MODE=all", got)
		}
	})

	t.Run("original runner unchanged", func(t *testing.T) {
		env := []string{"KEEP=base"}
		base := &ExecCommandRunner{Env: env}
		_ = base.WithExtraEnv("EXTRA_ONE=1")
		if !reflect.DeepEqual(base.Env, []string{"KEEP=base"}) || !reflect.DeepEqual(env, []string{"KEEP=base"}) {
			t.Errorf("original Env mutated: %#v", base.Env)
		}
		if got := print(t, base, `printf '%s' "${EXTRA_ONE-unset}"`); got != "unset" {
			t.Errorf("original runner's child sees EXTRA_ONE=%q", got)
		}
		nilBase := &ExecCommandRunner{}
		_ = nilBase.WithExtraEnv("EXTRA_ONE=1")
		if nilBase.Env != nil {
			t.Errorf("nil Env became %#v", nilBase.Env)
		}
	})

	t.Run("Dir carries over", func(t *testing.T) {
		dir := t.TempDir()
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil {
			t.Fatalf("resolve temp dir: %v", err)
		}
		ext := (&ExecCommandRunner{Dir: dir}).WithExtraEnv("EXTRA_ONE=1")
		if got := print(t, ext, `printf '%s' "$PWD"`); got != resolved {
			t.Errorf("child cwd = %q, want %q", got, resolved)
		}
	})
}
