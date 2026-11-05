package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/backstop-ai/backstop-core/pkg/check"
	"github.com/backstop-ai/backstop-core/pkg/gate"
	"github.com/backstop-ai/backstop-core/pkg/pack"
	"github.com/backstop-ai/backstop-core/pkg/pack/engine"
	"github.com/backstop-ai/backstop-core/pkg/packval"
)

// Environment variables a scope_handoff: file engine reads (ISSUE-234), named once
// in pkg/packval so the gate and pack test strip the same names.
const (
	scopeModeEnvVar = packval.ScopeModeEnvVar
	scopeFileEnvVar = packval.ScopeFileEnvVar
)

// applyScopeHandoff returns the runner an engine runs on, and a cleanup to defer.
//
// An engine that declares scope_handoff: file receives the gate scope in its
// environment instead of as argv paths, so its command line never grows with the
// scope (a flat dependency tree under --all exceeds ARG_MAX as argv) and it sees
// the list exactly as core computed it:
//
//   - BACKSTOP_SCOPE_MODE is the scope mode: diff, file or all;
//   - for diff and file, BACKSTOP_SCOPE_FILE names a temp file OUTSIDE the project
//     holding every scope path, project-root-relative, each followed by one NUL
//     byte — UNFILTERED: testdata and deleted paths are included, because what
//     they mean is the engine's decision. Under all there is no file: the mode
//     says everything.
//
// With no declaration, or a nil scope (a caller that computed none), the runner is
// returned unchanged and nothing is written: the engine runs exactly as before.
//
// A runner that cannot extend its environment is a fail-loud error: the engine is
// never run without the scope it declared it needs.
func applyScopeHandoff(manifest *pack.Manifest, binding engine.EngineBinding, scope *gate.GateScope, runner check.CommandRunner) (check.CommandRunner, func(), error) {
	noop := func() {}
	if binding.ScopeHandoff == engine.ScopeHandoffNone || scope == nil {
		return runner, noop, nil
	}
	extender, ok := runner.(check.EnvExtender)
	if !ok {
		return nil, noop, fmt.Errorf("pack %s engine %q declares scope_handoff: %s, but its runner cannot carry environment variables; refusing to run it without its scope", manifest.NormalizedName, binding.Command, binding.ScopeHandoff)
	}
	extra := []string{scopeModeEnvVar + "=" + string(scope.Mode)}
	if scope.Mode == gate.GateScopeModeAll {
		return extender.WithExtraEnv(extra...), noop, nil
	}

	file, err := os.CreateTemp("", "backstop-scope-*")
	if err != nil {
		return nil, noop, fmt.Errorf("pack %s engine %q: creating the scope handoff file: %w", manifest.NormalizedName, binding.Command, err)
	}
	cleanup := func() { _ = os.Remove(file.Name()) }
	var body []byte
	for _, path := range scope.Files {
		body = append(body, path...)
		body = append(body, 0)
	}
	_, writeErr := file.Write(body)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		cleanup()
		return nil, noop, fmt.Errorf("pack %s engine %q: writing the scope handoff file: %w", manifest.NormalizedName, binding.Command, err)
	}
	extra = append(extra, scopeFileEnvVar+"="+file.Name())
	return extender.WithExtraEnv(extra...), cleanup, nil
}
