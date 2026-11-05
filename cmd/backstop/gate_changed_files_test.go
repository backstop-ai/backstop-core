package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// gate_changed_files_test.go (PLAN-ISSUE-234 TASK-018, CLM-013 and CLM-014).

func changedFilesGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// TestChangedFilesAgainstOriginMain_RenameFreeUnquotedRootRelative: the list that
// feeds rule-set seeding, the backstop.yml / .backstop/packs/ check and baseline
// ChangedFiles holds both sides of a committed rename, an unquoted non-ASCII path,
// and paths relative to a project rooted in a subdirectory of its repository.
func TestChangedFilesAgainstOriginMain_RenameFreeUnquotedRootRelative(t *testing.T) {
	repo := t.TempDir()
	root := filepath.Join(repo, "sub")
	mkDirAll(t, root)
	changedFilesGit(t, repo, "init", "-q")
	changedFilesGit(t, repo, "config", "core.quotePath", "true")
	changedFilesGit(t, repo, "checkout", "-q", "-b", "main")
	writeFileStr(t, filepath.Join(root, "old.go"), "package p\n\nfunc A() {}\nfunc B() {}\n")
	writeFileStr(t, filepath.Join(root, "café.go"), "package p\n")
	writeFileStr(t, filepath.Join(repo, "outside.go"), "package p\n")
	changedFilesGit(t, repo, "add", "-A")
	changedFilesGit(t, repo, "commit", "-q", "-m", "base")
	changedFilesGit(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
	changedFilesGit(t, repo, "mv", "sub/old.go", "sub/new.go")
	writeFileStr(t, filepath.Join(root, "café.go"), "package p\n\nvar changed = 1\n")
	writeFileStr(t, filepath.Join(repo, "outside.go"), "package p\n\nvar changed = 1\n")
	changedFilesGit(t, repo, "add", "-A")
	changedFilesGit(t, repo, "commit", "-q", "-m", "change")

	got, err := changedFilesAgainstOriginMain(root)
	if err != nil {
		t.Fatalf("changedFilesAgainstOriginMain: %v", err)
	}
	sort.Strings(got)
	if want := []string{"café.go", "new.go", "old.go"}; !reflect.DeepEqual(got, want) {
		t.Errorf("changed files = %#v, want %#v", got, want)
	}
}

// TestPackChildEnvironment_StripsInheritedScopeHandoff (CLM-014): a scope handoff
// value inherited from a parent process never reaches a pack child; only core sets
// it, per engine.
func TestPackChildEnvironment_StripsInheritedScopeHandoff(t *testing.T) {
	t.Setenv("BACKSTOP_SCOPE_MODE", "diff")
	t.Setenv("BACKSTOP_SCOPE_FILE", filepath.Join(os.TempDir(), "stale-scope"))
	t.Setenv("UNRELATED_KEEP", "kept")
	env := packChildEnvironment()
	for _, entry := range env {
		if strings.HasPrefix(entry, "BACKSTOP_SCOPE_MODE=") || strings.HasPrefix(entry, "BACKSTOP_SCOPE_FILE=") {
			t.Errorf("inherited %q reached the pack child environment", entry)
		}
	}
	found := false
	for _, entry := range env {
		if entry == "UNRELATED_KEEP=kept" {
			found = true
		}
	}
	if !found {
		t.Error("an unrelated variable must still pass through")
	}
}
