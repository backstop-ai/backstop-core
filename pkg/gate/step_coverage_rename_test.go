package gate

import (
	"os"
	"path/filepath"
	"testing"
)

// TestCoverageThreshold_RenamedFileUsesNewDirectoryThreshold (PLAN-ISSUE-234
// TASK-016, CLM-011): a rename-free scope holds a renamed file's OLD path, which is
// gone from disk. It must not select the old directory's threshold: a file moved
// from a (95) to b (80) is held to 80. Without a project root the selection is
// unchanged.
func TestCoverageThreshold_RenamedFileUsesNewDirectoryThreshold(t *testing.T) {
	specs := []SpecVerification{
		{SpecID: "SPEC-A", CoverageThreshold: 95, ImplementationPackage: "a"},
		{SpecID: "SPEC-B", CoverageThreshold: 80, ImplementationPackage: "b"},
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "b"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "b", "x.go"), "package b\n")
	scope := &GateScope{Mode: GateScopeModeDiff, Files: []string{"a/x.go", "b/x.go"}, ProjectRoot: root}

	sel := coverageThresholdsForScope(specs, scope, 90)
	if !sel.CollapsedCodeScope || sel.MaxThreshold != 80 {
		t.Errorf("selection = %+v, want the collapsed new-directory threshold 80", sel)
	}

	noRoot := &GateScope{Mode: GateScopeModeDiff, Files: []string{"a/x.go", "b/x.go"}}
	if sel := coverageThresholdsForScope(specs, noRoot, 90); sel.MaxThreshold != 95 {
		t.Errorf("without a project root the selection must be unchanged (95), got %+v", sel)
	}
}
