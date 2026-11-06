package gate

import (
	"context"
	"path/filepath"
	"testing"
)

// TestContractSignature_RenamedAwayFileIsEvaluated (PLAN-ISSUE-234 TASK-016,
// CLM-012, an intended difference): after a committed rename, the diff scope holds
// the OLD path too, so a contract still declared on that path is evaluated — and
// fails as missing, exactly as it does under --all — instead of being skipped as
// out of scope.
func TestContractSignature_RenamedAwayFileIsEvaluated(t *testing.T) {
	repo := t.TempDir()
	scopePathsRepo(t, repo, func() {
		writeFile(t, filepath.Join(repo, "old.go"), "package p\n\nfunc Exported() {}\n")
	})
	base := gitRevParse(t, repo, "HEAD")
	runGit(t, repo, "mv", "old.go", "new.go")
	runGit(t, repo, "commit", "-m", "rename")
	runGit(t, repo, "update-ref", "refs/remotes/origin/main", base)

	scope, err := ComputeGateScope(repo, GateScopeModeDiff, nil)
	if err != nil {
		t.Fatalf("ComputeGateScope: %v", err)
	}
	results := []ContractEngineResult{{
		Entry:   ContractEntry{File: "old.go", Name: "Exported", Kind: "function", Signature: "func Exported()"},
		Matched: false,
		Scanned: true,
	}}
	res := StepContractSignatureScopedFunc(results, scope)(context.Background())
	if len(res.Violations) != 1 || res.Violations[0].File != "old.go" {
		t.Errorf("the contract on the renamed-away old.go must be evaluated and fail, got %+v (scope %#v)", res.Violations, scope.Files)
	}

	// Control: a scope holding only new.go (what a rename-detecting scope produced)
	// skips the old.go entry, so the evaluation above is the scope's doing, not the
	// step ignoring its scope.
	newOnly := newGateScope(repo, GateScopeModeDiff, []string{"new.go"}, nil)
	if control := StepContractSignatureScopedFunc(results, newOnly)(context.Background()); len(control.Violations) != 0 {
		t.Errorf("with only new.go in scope the old.go contract must be skipped, got %+v", control.Violations)
	}
}
