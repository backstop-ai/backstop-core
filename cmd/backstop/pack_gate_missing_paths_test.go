package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/backstop-ai/backstop-core/pkg/gate"
)

// TestRunFindingsEngine_FileArgs_DropsMissingAndSymlinkPaths (PLAN-ISSUE-235
// TASK-001, CLM-001..003): while at least one real path remains, a file-args
// engine's argv carries no scope path that is missing from disk or is a symlink
// (valid or dangling) — handed one, semgrep fails the whole invocation with zero
// results for the real files. Directories stay. When nothing would remain, the
// list is passed unchanged (today's behaviour): never empty, never the project root.
// Only argv is filtered: the engine always runs and scope.Files is untouched.
func TestRunFindingsEngine_FileArgs_DropsMissingAndSymlinkPaths(t *testing.T) {
	// dispatch runs the semgrep manifest over scope and returns the recorded scan
	// targets, after asserting the invariants every subtest shares.
	dispatch := func(t *testing.T, projectRoot string, scope *gate.GateScope) ([]string, *scopeTargetRunner) {
		t.Helper()
		manifests, packsDir := semgrepScopeManifest(t)
		before := append([]string(nil), scope.Files...)
		rec := &scopeTargetRunner{}
		violations, err := dispatchPackEngines(manifests, packsDir, projectRoot, scope, rec)
		if err != nil {
			t.Fatalf("dispatchPackEngines: %v", err)
		}
		for _, v := range violations {
			if strings.HasPrefix(v.Rule, "backstop/gate/") {
				t.Errorf("no dispatch advisory is emitted (the engine runs; nothing is skipped), got %#v", v)
			}
		}
		if !reflect.DeepEqual(scope.Files, before) {
			t.Errorf("dispatch must not change scope.Files: before %v, after %v", before, scope.Files)
		}
		return rec.scanTargets(t), rec
	}
	symlink := func(t *testing.T, target, link string) {
		t.Helper()
		if err := os.Symlink(target, link); err != nil {
			t.Fatalf("symlink: %v", err)
		}
	}

	t.Run("mixed", func(t *testing.T) {
		projectRoot := t.TempDir()
		writeFileStr(t, filepath.Join(projectRoot, "a.go"), "package p\n")
		if got, _ := dispatch(t, projectRoot, diffScope(projectRoot, "a.go", "gone.go")); !reflect.DeepEqual(got, []string{"a.go"}) {
			t.Errorf("scan targets = %v, want [a.go] (gone.go is not on disk)", got)
		}
	})

	t.Run("symlinks dropped, directory kept", func(t *testing.T) {
		projectRoot := t.TempDir()
		writeFileStr(t, filepath.Join(projectRoot, "a.go"), "package p\n")
		writeFileStr(t, filepath.Join(projectRoot, "b.go"), "package p\n")
		mkDirAll(t, filepath.Join(projectRoot, "vendored"))
		symlink(t, "b.go", filepath.Join(projectRoot, "valid-link.go"))
		symlink(t, "missing-target.go", filepath.Join(projectRoot, "dangling-link.go"))
		scope := diffScope(projectRoot, "a.go", "valid-link.go", "dangling-link.go", "vendored")
		if got, _ := dispatch(t, projectRoot, scope); !reflect.DeepEqual(got, []string{"a.go", "vendored"}) {
			t.Errorf("scan targets = %v, want [a.go vendored] (symlinks dropped, the directory kept)", got)
		}
	})

	t.Run("nothing would remain: the list is passed unchanged", func(t *testing.T) {
		projectRoot := t.TempDir()
		writeFileStr(t, filepath.Join(projectRoot, "b.go"), "package p\n")
		symlink(t, "b.go", filepath.Join(projectRoot, "valid-link.go"))
		symlink(t, "missing-target.go", filepath.Join(projectRoot, "dangling-link.go"))
		got, rec := dispatch(t, projectRoot, diffScope(projectRoot, "gone.go", "valid-link.go", "dangling-link.go"))
		if !reflect.DeepEqual(got, []string{"gone.go", "valid-link.go", "dangling-link.go"}) {
			t.Errorf("scan targets = %v, want the scope unchanged (an empty target list would scan the working directory)", got)
		}
		for _, arg := range rec.calls[0].args {
			if arg == projectRoot {
				t.Errorf("the project root must never become a target (anti-fallback); args %v", rec.calls[0].args)
			}
		}
	})

	t.Run("testdata", func(t *testing.T) {
		t.Run("existing testdata path is still dropped", func(t *testing.T) {
			projectRoot := t.TempDir()
			mkDirAll(t, filepath.Join(projectRoot, "pkg", "testdata"))
			writeFileStr(t, filepath.Join(projectRoot, "pkg", "testdata", "fixture.go"), "package p\n")
			writeFileStr(t, filepath.Join(projectRoot, "pkg", "real.go"), "package p\n")
			if got, _ := dispatch(t, projectRoot, diffScope(projectRoot, "pkg/testdata/fixture.go", "pkg/real.go")); !reflect.DeepEqual(got, []string{"pkg/real.go"}) {
				t.Errorf("scan targets = %v, want [pkg/real.go]", got)
			}
		})
		t.Run("ordering: testdata first, then the unscannable rule", func(t *testing.T) {
			// excludeTestdataPaths drops pkg/testdata/x.go first; gone.go alone is then
			// all-unscannable and passes unchanged. The reverse order would keep the
			// testdata file, then drop it, and leave [].
			projectRoot := t.TempDir()
			mkDirAll(t, filepath.Join(projectRoot, "pkg", "testdata"))
			writeFileStr(t, filepath.Join(projectRoot, "pkg", "testdata", "x.go"), "package p\n")
			if got, _ := dispatch(t, projectRoot, diffScope(projectRoot, "pkg/testdata/x.go", "gone.go")); !reflect.DeepEqual(got, []string{"gone.go"}) {
				t.Errorf("scan targets = %v, want exactly [gone.go]", got)
			}
		})
	})
}
