package check

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"strings"
)

// CommandRunner abstracts external command execution so executors are
// unit-testable against fixture output without shelling out to live tools.
//
// pkg/check must not depend on pkg/gate, so this is a local equivalent of the
// CommandRunner / ExecCommandRunner pair in pkg/gate/step_coverage.go.
type CommandRunner interface {
	// Run returns combined stdout+stderr, used by the build/test executors
	// whose violation messages may legitimately include stderr.
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
	// RunStdout returns ONLY stdout, uncontaminated by stderr (REQ-009). The
	// engine dispatch SARIF path uses it so a tool's stderr banner/progress
	// cannot corrupt the SARIF bytes on stdout.
	RunStdout(ctx context.Context, name string, args ...string) ([]byte, error)
}

// ExecCommandRunner is a CommandRunner that uses os/exec to run commands. Dir
// is set to Options.ProjectDir by callers so go build / go test resolve the
// project's module, mirroring pkg/gate/step_coverage.go without the gate
// dependency.
type ExecCommandRunner struct {
	Dir string   // working directory for commands
	Env []string // environment for commands; nil inherits the parent environment
}

// EnvExtender is a CommandRunner that can hand out a copy of itself whose children
// see extra environment entries. Engine dispatch uses it to deliver an engine's
// declared scope handoff (ISSUE-234); a runner that cannot do this must never run
// such an engine without its scope.
type EnvExtender interface {
	WithExtraEnv(extra ...string) CommandRunner
}

// WithExtraEnv returns a NEW runner with the same Dir whose environment is the base
// (a copy of Env, or the parent environment when Env is nil) with every entry whose
// key an extra entry names removed, followed by the extras — so a value core sets
// is the only one the child sees. The receiver is never modified.
func (r *ExecCommandRunner) WithExtraEnv(extra ...string) CommandRunner {
	base := r.Env
	if base == nil {
		base = os.Environ()
	}
	keys := make([]string, 0, len(extra))
	for _, entry := range extra {
		key, _, _ := strings.Cut(entry, "=")
		keys = append(keys, key)
	}
	env := append(WithoutEnvironment(base, keys...), extra...)
	return &ExecCommandRunner{Dir: r.Dir, Env: env}
}

// WithoutEnvironment returns a fresh environment with every entry whose key
// exactly matches one of names removed. Unrelated entries retain their order.
func WithoutEnvironment(environment []string, names ...string) []string {
	excluded := make(map[string]struct{}, len(names))
	for _, name := range names {
		excluded[name] = struct{}{}
	}

	kept := make([]string, 0, len(environment))
	for _, entry := range environment {
		name, _, _ := strings.Cut(entry, "=")
		if _, remove := excluded[name]; remove {
			continue
		}
		kept = append(kept, entry)
	}
	return kept
}

// Run executes the named command with args and returns combined output. A
// cancelled or expired context aborts the underlying process via
// exec.CommandContext, so the engine's timeout-violation path fires.
func (r *ExecCommandRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	// name/args are the declared engine command from a verified pack manifest
	// (not user input); running it dynamically is this runner's whole purpose.
	// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command
	cmd := exec.CommandContext(ctx, name, args...)
	if r.Dir != "" {
		cmd.Dir = r.Dir
	}
	cmd.Env = r.Env
	return cmd.CombinedOutput()
}

// RunStdout executes the named command and returns ONLY its stdout, captured
// via an explicit stdout buffer so stderr cannot interleave into the bytes
// (REQ-009 / CLM-028). On a non-zero exit it returns the stdout captured so far
// alongside the error so the caller can attribute the failure to the engine's
// output. The existing Run (CombinedOutput) method is intentionally left
// untouched for the build/test executors (Review Question 5).
func (r *ExecCommandRunner) RunStdout(ctx context.Context, name string, args ...string) ([]byte, error) {
	// See Run: declared engine command from a verified manifest, not user input.
	// nosemgrep: go.lang.security.audit.dangerous-exec-command.dangerous-exec-command
	cmd := exec.CommandContext(ctx, name, args...)
	if r.Dir != "" {
		cmd.Dir = r.Dir
	}
	cmd.Env = r.Env
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	err := cmd.Run()
	return stdout.Bytes(), err
}
