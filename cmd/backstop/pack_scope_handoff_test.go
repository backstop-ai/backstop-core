package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/backstop-ai/backstop-core/pkg/check"
	"github.com/backstop-ai/backstop-core/pkg/gate"
	"github.com/backstop-ai/backstop-core/pkg/pack"
	"github.com/backstop-ai/backstop-core/pkg/pack/engine"
	"github.com/backstop-ai/backstop-core/pkg/packval"
)

// pack_scope_handoff_test.go (PLAN-ISSUE-234 TASK-009): an engine that declares
// scope_handoff: file gets the gate scope in its environment — mode, and for diff
// and file a NUL-terminated, unfiltered list in a temp file outside the project —
// never as argv paths, on the findings and coverage paths, producer and plain
// branch alike. Nothing changes for an engine without the key or for a nil scope.

// handoffCall is one recorded engine invocation.
type handoffCall struct {
	name        string
	args        []string
	env         []string
	scopeFile   string
	scopeBytes  []byte
	scopeExists bool
}

// handoffRecord is shared by an extendingRunner and every runner it extends.
type handoffRecord struct {
	calls       []handoffCall
	extendCalls int
}

// extendingRunner is a CommandRunner that can extend its environment
// (check.EnvExtender). RunStdout records the call and, when BACKSTOP_SCOPE_FILE is
// set, reads that file at call time.
type extendingRunner struct {
	rec     *handoffRecord
	env     []string
	payload []byte
}

func newExtendingRunner(payload string) *extendingRunner {
	return &extendingRunner{rec: &handoffRecord{}, payload: []byte(payload)}
}

func (r *extendingRunner) Run(context.Context, string, ...string) ([]byte, error) { return nil, nil }

func (r *extendingRunner) RunStdout(_ context.Context, name string, args ...string) ([]byte, error) {
	call := handoffCall{name: name, args: append([]string(nil), args...), env: append([]string(nil), r.env...)}
	if path, ok := envLookup(r.env, scopeFileEnvVar); ok {
		call.scopeFile = path
		if body, err := os.ReadFile(path); err == nil {
			call.scopeBytes = body
			call.scopeExists = true
		}
	}
	r.rec.calls = append(r.rec.calls, call)
	return r.payload, nil
}

func (r *extendingRunner) WithExtraEnv(extra ...string) check.CommandRunner {
	r.rec.extendCalls++
	return &extendingRunner{rec: r.rec, env: append(append([]string(nil), r.env...), extra...), payload: r.payload}
}

// plainOnlyRunner implements check.CommandRunner but NOT check.EnvExtender.
type plainOnlyRunner struct {
	calls   int
	payload []byte
}

func (r *plainOnlyRunner) Run(context.Context, string, ...string) ([]byte, error) { return nil, nil }

func (r *plainOnlyRunner) RunStdout(context.Context, string, ...string) ([]byte, error) {
	r.calls++
	return r.payload, nil
}

func envLookup(env []string, key string) (string, bool) {
	for _, entry := range env {
		if k, v, ok := strings.Cut(entry, "="); ok && k == key {
			return v, true
		}
	}
	return "", false
}

// handoffFindingsPack is producerFindingsPack with scope_handoff: file declared;
// withProducer false drops the producer, so the plain command runs.
func handoffFindingsPack(t *testing.T, withProducer bool, mutate func(*engine.EngineBinding)) (string, *pack.Manifest, engine.EngineBinding) {
	t.Helper()
	packsDir, manifest := producerFindingsPack(t, "scripts/produce.sh", func(b *engine.EngineBinding) {
		b.ScopeHandoff = engine.ScopeHandoffFile
		if !withProducer {
			b.Producer = ""
		}
		if mutate != nil {
			mutate(b)
		}
	})
	return packsDir, manifest, manifest.Engines["acme-producer"].Binding
}

func runHandoffFindings(t *testing.T, packsDir string, manifest *pack.Manifest, binding engine.EngineBinding, projectRoot string, scope *gate.GateScope, runner check.CommandRunner) error {
	t.Helper()
	packRoot := filepath.Join(packsDir, filepath.FromSlash(manifest.NormalizedName))
	_, err := runFindingsEngine(manifest, packRoot, projectRoot, scope, binding, manifest.Content.Ruleset.Rules, runner)
	return err
}

func branches() []struct {
	name     string
	producer bool
} {
	return []struct {
		name     string
		producer bool
	}{{"producer", true}, {"plain", false}}
}

func TestRunFindingsEngine_ScopeHandoffFile_AllModeNoArgvPaths(t *testing.T) {
	files := make([]string, 100000)
	for i := range files {
		files[i] = fmt.Sprintf("node_modules/pkg-%06d/lib/index.js", i)
	}
	for _, br := range branches() {
		for _, target := range []string{"", "./..."} {
			t.Run(fmt.Sprintf("%s target=%q", br.name, target), func(t *testing.T) {
				packsDir, manifest, binding := handoffFindingsPack(t, br.producer, func(b *engine.EngineBinding) { b.ProjectTarget = target })
				projectRoot := t.TempDir()
				runner := newExtendingRunner(emptySarif)
				scope := &gate.GateScope{Mode: gate.GateScopeModeAll, Files: files, ProjectRoot: projectRoot}
				if err := runHandoffFindings(t, packsDir, manifest, binding, projectRoot, scope, runner); err != nil {
					t.Fatalf("runFindingsEngine: %v", err)
				}
				if len(runner.rec.calls) != 1 {
					t.Fatalf("want one invocation, got %d", len(runner.rec.calls))
				}
				call := runner.rec.calls[0]
				want := []string{"--plain"}
				if target != "" {
					want = append(want, target)
				}
				if !reflect.DeepEqual(call.args, want) {
					t.Errorf("argv = %v (len %d), want the project-wide shape %v", call.args[:min(len(call.args), 5)], len(call.args), want)
				}
				if v, _ := envLookup(call.env, scopeModeEnvVar); v != "all" {
					t.Errorf("%s = %q, want all", scopeModeEnvVar, v)
				}
				if _, ok := envLookup(call.env, scopeFileEnvVar); ok {
					t.Errorf("%s must be unset under all", scopeFileEnvVar)
				}
			})
		}
	}
}

func TestRunFindingsEngine_ScopeHandoffFile_DiffModeListsUnfilteredScope(t *testing.T) {
	for _, br := range branches() {
		for _, mode := range []gate.GateScopeMode{gate.GateScopeModeDiff, gate.GateScopeModeFile} {
			t.Run(fmt.Sprintf("%s %s", br.name, mode), func(t *testing.T) {
				packsDir, manifest, binding := handoffFindingsPack(t, br.producer, nil)
				projectRoot := t.TempDir()
				writeFileStr(t, filepath.Join(projectRoot, "real.go"), "package p\n")
				runner := newExtendingRunner(emptySarif)
				scope := &gate.GateScope{Mode: mode, Files: []string{"real.go", "pkg/testdata/fixture.go", "gone.go"}, ProjectRoot: projectRoot}
				if err := runHandoffFindings(t, packsDir, manifest, binding, projectRoot, scope, runner); err != nil {
					t.Fatalf("runFindingsEngine: %v", err)
				}
				call := runner.rec.calls[0]
				if v, _ := envLookup(call.env, scopeModeEnvVar); v != string(mode) {
					t.Errorf("%s = %q, want %s", scopeModeEnvVar, v, mode)
				}
				if !call.scopeExists {
					t.Fatalf("%s must name a readable file during the run, env %v", scopeFileEnvVar, call.env)
				}
				if want := "real.go\x00pkg/testdata/fixture.go\x00gone.go\x00"; string(call.scopeBytes) != want {
					t.Errorf("scope file = %q, want %q (NUL-terminated, unfiltered, in order)", call.scopeBytes, want)
				}
				if rel, err := filepath.Rel(projectRoot, call.scopeFile); err == nil && !strings.HasPrefix(rel, "..") {
					t.Errorf("scope file %s must lie outside the project %s", call.scopeFile, projectRoot)
				}
				if !reflect.DeepEqual(call.args, []string{"--plain"}) {
					t.Errorf("argv = %v, want [--plain] (no scope paths)", call.args)
				}
				if _, err := os.Stat(call.scopeFile); !os.IsNotExist(err) {
					t.Errorf("scope file %s must be removed after the run (stat err %v)", call.scopeFile, err)
				}
			})
		}
		t.Run(br.name+" empty diff", func(t *testing.T) {
			packsDir, manifest, binding := handoffFindingsPack(t, br.producer, nil)
			projectRoot := t.TempDir()
			runner := newExtendingRunner(emptySarif)
			if err := runHandoffFindings(t, packsDir, manifest, binding, projectRoot, diffScope(projectRoot), runner); err != nil {
				t.Fatalf("runFindingsEngine: %v", err)
			}
			call := runner.rec.calls[0]
			if !call.scopeExists || len(call.scopeBytes) != 0 {
				t.Errorf("an empty diff must hand over an existing, empty file; exists=%v bytes=%q", call.scopeExists, call.scopeBytes)
			}
		})
	}
}

func TestRunFindingsEngine_ScopeHandoffAbsent_Unchanged(t *testing.T) {
	t.Run("file-args", func(t *testing.T) {
		manifests, packsDir := semgrepScopeManifest(t)
		projectRoot := t.TempDir()
		writeFileStr(t, filepath.Join(projectRoot, "a.go"), "package p\n")
		mkDirAll(t, filepath.Join(projectRoot, "pkg", "testdata"))
		writeFileStr(t, filepath.Join(projectRoot, "pkg", "testdata", "x.go"), "package p\n")
		writeFileStr(t, filepath.Join(projectRoot, "b.go"), "package p\n")
		rec := &scopeTargetRunner{}
		if _, err := dispatchPackEngines(manifests, packsDir, projectRoot, diffScope(projectRoot, "a.go", "pkg/testdata/x.go", "b.go"), rec); err != nil {
			t.Fatalf("dispatchPackEngines: %v", err)
		}
		if len(rec.calls) != 1 {
			t.Fatalf("want one invocation, got %d", len(rec.calls))
		}
		binding := resolveEngineRegistry(manifests[0])["semgrep"]
		name, want := splitCommand(binding.Command)
		rulePath := filepath.Join(packsDir, "org", "pack", "semgrep", "rule.yml")
		want = append(want, "--config", rulePath, "a.go", "b.go")
		if rec.calls[0].name != name || !reflect.DeepEqual(rec.calls[0].args, want) {
			t.Errorf("invocation = %s %v, want %s %v", rec.calls[0].name, rec.calls[0].args, name, want)
		}
		// The same dispatch on a runner that could carry env: it is never extended,
		// so no BACKSTOP_SCOPE_* entry reaches the child.
		ext := newExtendingRunner(`{"version":"2.1.0","runs":[]}`)
		if _, err := dispatchPackEngines(manifests, packsDir, projectRoot, diffScope(projectRoot, "a.go", "pkg/testdata/x.go", "b.go"), ext); err != nil {
			t.Fatalf("dispatchPackEngines: %v", err)
		}
		if ext.rec.extendCalls != 0 {
			t.Errorf("a file-args engine without scope_handoff must not have its environment extended (%d calls)", ext.rec.extendCalls)
		}
		for _, call := range ext.rec.calls {
			for _, entry := range call.env {
				if strings.HasPrefix(entry, "BACKSTOP_SCOPE_") {
					t.Errorf("unexpected scope env %q reached the child", entry)
				}
			}
		}
	})
	t.Run("project-wide", func(t *testing.T) {
		packsDir, manifest := producerFindingsPack(t, "", func(b *engine.EngineBinding) { b.ProjectTarget = "./..." })
		binding := manifest.Engines["acme-producer"].Binding
		projectRoot := t.TempDir()
		runner := newExtendingRunner(emptySarif)
		if err := runHandoffFindings(t, packsDir, manifest, binding, projectRoot, diffScope(projectRoot, "a.go"), runner); err != nil {
			t.Fatalf("runFindingsEngine: %v", err)
		}
		if runner.rec.extendCalls != 0 {
			t.Errorf("an engine without scope_handoff must not have its environment extended (%d calls)", runner.rec.extendCalls)
		}
		call := runner.rec.calls[0]
		if call.name != "must-not-run" || !reflect.DeepEqual(call.args, []string{"--plain", "./..."}) {
			t.Errorf("invocation = %s %v, want must-not-run [--plain ./...]", call.name, call.args)
		}
		for _, entry := range call.env {
			if strings.HasPrefix(entry, "BACKSTOP_SCOPE_") {
				t.Errorf("unexpected scope env %q", entry)
			}
		}
	})
}

func scopeTempFiles(t *testing.T) []string {
	t.Helper()
	matches, err := filepath.Glob(filepath.Join(os.TempDir(), "backstop-scope-*"))
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	return matches
}

func TestRunFindingsEngine_NilScope_NoHandoffEnv(t *testing.T) {
	packsDir, manifest, binding := handoffFindingsPack(t, true, nil)
	projectRoot := t.TempDir()
	before := scopeTempFiles(t)

	plain := &plainOnlyRunner{payload: []byte(emptySarif)}
	if err := runHandoffFindings(t, packsDir, manifest, binding, projectRoot, nil, plain); err != nil {
		t.Fatalf("a nil scope must run on a non-extending runner: %v", err)
	}
	if plain.calls != 1 {
		t.Errorf("want one invocation, got %d", plain.calls)
	}
	ext := newExtendingRunner(emptySarif)
	if err := runHandoffFindings(t, packsDir, manifest, binding, projectRoot, nil, ext); err != nil {
		t.Fatalf("runFindingsEngine: %v", err)
	}
	if ext.rec.extendCalls != 0 {
		t.Errorf("a nil scope must not extend the environment (%d calls)", ext.rec.extendCalls)
	}
	if after := scopeTempFiles(t); !reflect.DeepEqual(before, after) {
		t.Errorf("a nil scope must create no scope file: before %v after %v", before, after)
	}
}

func TestRunFindingsEngine_ScopeHandoff_RunnerWithoutEnvFailsLoud(t *testing.T) {
	packsDir, manifest, binding := handoffFindingsPack(t, true, nil)
	projectRoot := t.TempDir()
	plain := &plainOnlyRunner{payload: []byte(emptySarif)}
	err := runHandoffFindings(t, packsDir, manifest, binding, projectRoot, diffScope(projectRoot, "a.go"), plain)
	if err == nil {
		t.Fatal("a scope_handoff engine on a runner that cannot carry env must fail loud")
	}
	for _, want := range []string{manifest.NormalizedName, binding.Command} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q must name %q", err, want)
		}
	}
	if plain.calls != 0 {
		t.Errorf("the engine must never be invoked, got %d calls", plain.calls)
	}

	t.Run("coverage", func(t *testing.T) {
		packRoot, covManifest, covBinding := handoffCoveragePack(t, true)
		plain := &plainOnlyRunner{payload: []byte("{}")}
		sandbox := nativeSandbox(t)
		_, _, err := runCoverageEngineWithEvidence(covManifest, packRoot, t.TempDir(), diffScope(projectRoot, "a.go"), covBinding, nil, plain, sandbox)
		if err == nil || !strings.Contains(err.Error(), covManifest.NormalizedName) {
			t.Errorf("coverage: want a loud error naming the pack, got %v", err)
		}
		if plain.calls != 0 {
			t.Errorf("coverage: the engine must never be invoked, got %d calls", plain.calls)
		}
	})
}

// handoffCoveragePack writes an acme/coverage pack root with a producer and a
// convert that emits an empty coverage-records document.
func handoffCoveragePack(t *testing.T, withProducer bool) (string, *pack.Manifest, engine.EngineBinding) {
	t.Helper()
	packRoot := t.TempDir()
	mkDirAll(t, filepath.Join(packRoot, "scripts"))
	writeExecutableScript(t, filepath.Join(packRoot, "scripts", "produce.sh"), "#!/bin/sh\n# producer stub (the fake runner intercepts the exec)\n")
	writeExecutableScript(t, filepath.Join(packRoot, "scripts", "convert.sh"), "#!/bin/sh\ncat >/dev/null\necho '[]'\n")
	binding := engine.EngineBinding{
		Command:      "cov-tool --run",
		InputMode:    engine.InputModeNone,
		ScopeKind:    engine.ScopeKindProjectWide,
		ScopeHandoff: engine.ScopeHandoffFile,
		Convert:      "scripts/convert.sh",
		GateType:     engine.GateTypeCoverage,
	}
	if withProducer {
		binding.Producer = "scripts/produce.sh"
	}
	manifest := &pack.Manifest{
		NormalizedName: "acme/coverage",
		Engines:        map[string]pack.EngineSpec{"acme-cov": {Binding: binding}},
		Content: pack.Content{Ruleset: pack.Ruleset{Rules: []pack.Rule{
			{ID: "cov", Engine: "acme-cov", Standard: "x"},
		}}},
	}
	return packRoot, manifest, binding
}

func nativeSandbox(t *testing.T) packval.SandboxRunner {
	t.Helper()
	sandbox, err := packval.NewSandboxRunner(packval.SandboxModeNative)
	if err != nil {
		t.Fatalf("native sandbox: %v", err)
	}
	return sandbox
}

func TestRunCoverageEngine_ScopeHandoffFile_SetsEnv(t *testing.T) {
	for _, br := range branches() {
		t.Run(br.name+" diff", func(t *testing.T) {
			packRoot, manifest, binding := handoffCoveragePack(t, br.producer)
			projectRoot := t.TempDir()
			runner := newExtendingRunner("{}")
			scope := diffScope(projectRoot, "src/a.ts", "gone.ts")
			if _, _, err := runCoverageEngineWithEvidence(manifest, packRoot, projectRoot, scope, binding, nil, runner, nativeSandbox(t)); err != nil {
				t.Fatalf("runCoverageEngineWithEvidence: %v", err)
			}
			call := runner.rec.calls[0]
			if v, _ := envLookup(call.env, scopeModeEnvVar); v != "diff" {
				t.Errorf("%s = %q, want diff", scopeModeEnvVar, v)
			}
			if !call.scopeExists || string(call.scopeBytes) != "src/a.ts\x00gone.ts\x00" {
				t.Errorf("scope file exists=%v bytes=%q", call.scopeExists, call.scopeBytes)
			}
			if _, err := os.Stat(call.scopeFile); !os.IsNotExist(err) {
				t.Errorf("scope file must be removed after the run (stat err %v)", err)
			}
		})
		t.Run(br.name+" all", func(t *testing.T) {
			packRoot, manifest, binding := handoffCoveragePack(t, br.producer)
			projectRoot := t.TempDir()
			runner := newExtendingRunner("{}")
			scope := &gate.GateScope{Mode: gate.GateScopeModeAll, Files: []string{"a.ts"}, ProjectRoot: projectRoot}
			if _, _, err := runCoverageEngineWithEvidence(manifest, packRoot, projectRoot, scope, binding, nil, runner, nativeSandbox(t)); err != nil {
				t.Fatalf("runCoverageEngineWithEvidence: %v", err)
			}
			call := runner.rec.calls[0]
			if v, _ := envLookup(call.env, scopeModeEnvVar); v != "all" {
				t.Errorf("%s = %q, want all", scopeModeEnvVar, v)
			}
			if _, ok := envLookup(call.env, scopeFileEnvVar); ok {
				t.Errorf("%s must be unset under all", scopeFileEnvVar)
			}
		})
	}
	t.Run("through dispatchPackCoverage", func(t *testing.T) {
		packRoot, manifest, _ := handoffCoveragePack(t, true)
		packsDir := t.TempDir()
		target := filepath.Join(packsDir, "acme", "coverage")
		mkDirAll(t, filepath.Dir(target))
		if err := os.Rename(packRoot, target); err != nil {
			t.Fatalf("move pack root: %v", err)
		}
		projectRoot := t.TempDir()
		runner := newExtendingRunner("{}")
		if _, err := dispatchPackCoverageWithEvidence([]*pack.Manifest{manifest}, packsDir, projectRoot, diffScope(projectRoot, "src/a.ts"), runner, nativeSandbox(t)); err != nil {
			t.Fatalf("dispatchPackCoverageWithEvidence: %v", err)
		}
		if len(runner.rec.calls) != 1 || string(runner.rec.calls[0].scopeBytes) != "src/a.ts\x00" {
			t.Errorf("the dispatch must hand the scope to the coverage engine, calls %+v", runner.rec.calls)
		}
	})
}

// TestRunFindingsEngine_ScopeHandoff_TempFileFailureFailsLoud: when the scope file
// cannot be created, dispatch fails loud naming the pack and engine, and the engine
// is never invoked without its scope.
func TestRunFindingsEngine_ScopeHandoff_TempFileFailureFailsLoud(t *testing.T) {
	packsDir, manifest, binding := handoffFindingsPack(t, true, nil)
	projectRoot := t.TempDir()
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "does-not-exist"))
	runner := newExtendingRunner(emptySarif)
	err := runHandoffFindings(t, packsDir, manifest, binding, projectRoot, diffScope(projectRoot, "a.go"), runner)
	if err == nil || !strings.Contains(err.Error(), "scope handoff file") || !strings.Contains(err.Error(), manifest.NormalizedName) {
		t.Fatalf("want a loud scope-file error naming the pack, got %v", err)
	}
	if len(runner.rec.calls) != 0 {
		t.Errorf("the engine must never be invoked, got %d calls", len(runner.rec.calls))
	}
}
