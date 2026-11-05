package gate

import (
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

// scope_paths_test.go (PLAN-ISSUE-234 TASK-004, CLM-008). Every diff-mode path
// that lists changed files — bare with an origin/main merge-base, the no-remote
// local-changes fallback, and an explicit --base — must report both sides of a
// rename, unquoted non-ASCII paths, byte-exact paths, and paths relative to the
// project root.

// scopePathsRepo initializes a git repository at repo with core.quotePath forced on
// (so a machine whose global config turns it off cannot make the quoting test pass
// vacuously), commits whatever setup writes, and returns.
func scopePathsRepo(t *testing.T, repo string, setup func()) {
	t.Helper()
	runGit(t, repo, "init")
	runGit(t, repo, "config", "user.email", "test@example.com")
	runGit(t, repo, "config", "user.name", "Test User")
	runGit(t, repo, "config", "core.quotePath", "true")
	runGit(t, repo, "checkout", "-b", "main")
	setup()
	runGit(t, repo, "add", "-A")
	runGit(t, repo, "commit", "-m", "base")
}

// scopeInEveryDiffMode computes the diff scope of root (the project root inside
// repo) three ways over the same uncommitted changes and hands each to check. The
// remote-branch mode runs last because it creates refs/remotes/origin/main.
func scopeInEveryDiffMode(t *testing.T, repo, root string, check func(t *testing.T, scope *GateScope)) {
	t.Helper()
	t.Run("no remote", func(t *testing.T) {
		scope, err := ComputeGateScope(root, GateScopeModeDiff, nil)
		if err != nil {
			t.Fatalf("ComputeGateScope: %v", err)
		}
		check(t, scope)
	})
	t.Run("explicit base", func(t *testing.T) {
		scope, err := ComputeGateScopeWithBase(root, GateScopeModeDiff, nil, "HEAD")
		if err != nil {
			t.Fatalf("ComputeGateScopeWithBase: %v", err)
		}
		check(t, scope)
	})
	t.Run("remote merge-base", func(t *testing.T) {
		runGit(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
		scope, err := ComputeGateScope(root, GateScopeModeDiff, nil)
		if err != nil {
			t.Fatalf("ComputeGateScope: %v", err)
		}
		if len(scope.Warnings) != 0 {
			t.Fatalf("expected the merge-base path (no warning), got %#v", scope.Warnings)
		}
		check(t, scope)
	})
}

func sortedFiles(scope *GateScope) []string {
	files := append([]string(nil), scope.Files...)
	sort.Strings(files)
	return files
}

func TestComputeGateScope_RenameCarriesBothPaths(t *testing.T) {
	repo := t.TempDir()
	scopePathsRepo(t, repo, func() {
		writeFile(t, filepath.Join(repo, "old.ts"), "export const value = 1\nexport const other = 2\n")
	})
	runGit(t, repo, "mv", "old.ts", "new.ts")
	bothSides := func(t *testing.T, scope *GateScope) {
		for _, want := range []string{"old.ts", "new.ts"} {
			if !scope.Contains(want) {
				t.Errorf("a rename must put %s in scope, got %#v", want, scope.Files)
			}
		}
	}
	t.Run("staged", func(t *testing.T) { scopeInEveryDiffMode(t, repo, repo, bothSides) })

	// A COMMITTED rename, seen through a merge-base and through --base.
	committed := t.TempDir()
	scopePathsRepo(t, committed, func() {
		writeFile(t, filepath.Join(committed, "old.ts"), "export const value = 1\nexport const other = 2\n")
	})
	base := gitRevParse(t, committed, "HEAD")
	runGit(t, committed, "mv", "old.ts", "new.ts")
	runGit(t, committed, "commit", "-m", "rename")
	t.Run("committed, explicit base", func(t *testing.T) {
		scope, err := ComputeGateScopeWithBase(committed, GateScopeModeDiff, nil, base)
		if err != nil {
			t.Fatalf("ComputeGateScopeWithBase: %v", err)
		}
		bothSides(t, scope)
	})
	t.Run("committed, remote merge-base", func(t *testing.T) {
		runGit(t, committed, "update-ref", "refs/remotes/origin/main", base)
		scope, err := ComputeGateScope(committed, GateScopeModeDiff, nil)
		if err != nil {
			t.Fatalf("ComputeGateScope: %v", err)
		}
		bothSides(t, scope)
	})
}

func TestComputeGateScope_NonASCIIPathUnquoted(t *testing.T) {
	repo := t.TempDir()
	scopePathsRepo(t, repo, func() {
		writeFile(t, filepath.Join(repo, "café.ts"), "export const a = 1\n")
	})
	writeFile(t, filepath.Join(repo, "café.ts"), "export const a = 2\n")
	writeFile(t, filepath.Join(repo, "naïve.ts"), "export const b = 1\n")
	scopeInEveryDiffMode(t, repo, repo, func(t *testing.T, scope *GateScope) {
		if got, want := sortedFiles(scope), []string{"café.ts", "naïve.ts"}; !reflect.DeepEqual(got, want) {
			t.Errorf("scope.Files = %#v, want %#v (unquoted UTF-8)", got, want)
		}
		if !scope.Contains("café.ts") || !scope.Contains("naïve.ts") {
			t.Errorf("Contains must match the unquoted paths, got %#v", scope.Files)
		}
	})
}

func TestComputeGateScope_PathWithLeadingAndTrailingSpaces(t *testing.T) {
	repo := t.TempDir()
	scopePathsRepo(t, repo, func() {
		writeFile(t, filepath.Join(repo, " lead.ts"), "export const a = 1\n")
	})
	writeFile(t, filepath.Join(repo, " lead.ts"), "export const a = 2\n")
	writeFile(t, filepath.Join(repo, "trail.ts "), "export const b = 1\n")
	scopeInEveryDiffMode(t, repo, repo, func(t *testing.T, scope *GateScope) {
		if got, want := sortedFiles(scope), []string{" lead.ts", "trail.ts "}; !reflect.DeepEqual(got, want) {
			t.Errorf("scope.Files = %#v, want %#v (byte-exact)", got, want)
		}
		if !scope.Contains(" lead.ts") || !scope.Contains("trail.ts ") {
			t.Errorf("Contains must match the byte-exact paths, got %#v", scope.Files)
		}
	})
}

func TestComputeGateScope_ProjectInSubdirectory_PathsRootRelative(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "sub")
	scopePathsRepo(t, repo, func() {
		if err := os.MkdirAll(filepath.Join(root, "tests"), 0o755); err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(root, "tests", "x.test.ts"), "export {}\n")
		writeFile(t, filepath.Join(repo, "outside.ts"), "export {}\n")
	})
	writeFile(t, filepath.Join(root, "tests", "x.test.ts"), "export const changed = 1\n")
	writeFile(t, filepath.Join(root, "tests", "y.test.ts"), "export {}\n")
	writeFile(t, filepath.Join(repo, "outside.ts"), "export const changed = 1\n")
	scopeInEveryDiffMode(t, repo, root, func(t *testing.T, scope *GateScope) {
		if got, want := sortedFiles(scope), []string{"tests/x.test.ts", "tests/y.test.ts"}; !reflect.DeepEqual(got, want) {
			t.Errorf("scope.Files = %#v, want %#v (project-root-relative, nothing outside the root)", got, want)
		}
	})
}

// TestDiffPathsSince_RenameFreeAndFailsLoudOutsideARepository: the exported listing
// other callers use (changedFilesAgainstOriginMain) follows the scope's own rules,
// and a git failure is returned, never an empty list.
func TestDiffPathsSince_RenameFreeAndFailsLoudOutsideARepository(t *testing.T) {
	repo := t.TempDir()
	scopePathsRepo(t, repo, func() {
		writeFile(t, filepath.Join(repo, "old.ts"), "export const value = 1\nexport const other = 2\n")
	})
	runGit(t, repo, "mv", "old.ts", "new.ts")
	got, err := DiffPathsSince(repo, "HEAD")
	if err != nil {
		t.Fatalf("DiffPathsSince: %v", err)
	}
	sort.Strings(got)
	if want := []string{"new.ts", "old.ts"}; !reflect.DeepEqual(got, want) {
		t.Errorf("DiffPathsSince = %#v, want %#v", got, want)
	}
	if paths, err := DiffPathsSince(t.TempDir(), "HEAD"); err == nil {
		t.Errorf("outside a repository DiffPathsSince must fail, got %#v", paths)
	}
}
