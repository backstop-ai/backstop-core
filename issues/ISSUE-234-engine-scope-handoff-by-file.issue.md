---
title: "Engine Scope Handoff By File"
schema_version: issue/v1

issue:
  id: ISSUE-234
  title: "Engine Scope Handoff By File"
  type: bug
  status: open
  created: "2026-11-03"

complexity:
  scope: contained
  uncertainty: known
  risk: moderate
---

# Engine Scope Handoff By File

## Problem

Since ISSUE-091, `runFindingsEngine` (`cmd/backstop/pack_gate.go`) appends the gate scope's file
list as arguments for every non-nil scope, including `--all`. `resolveGateScopeAll` walks every
non-hidden file, and that includes a flat (npm, yarn or bun) `node_modules`. In a repository like
that, `--all` hands a file-args engine more than ARG_MAX bytes. The exec fails with E2BIG, and the
gate reports a never-started engine (exit 2).

Reproduced at core `da1a8a7`: a throwaway consumer repo with a flat `node_modules` holding 20,000
extra files.
- A project-wide test engine: `gate --all` runs, exit 1, with ordinary findings.
- The same consumer with a diff-scoped prototype (file-args + producer): exit 2,
  "fork/exec …/test-produce.sh: argument list too long".

This hits any file-args engine, rule-fed ones included. A diff-scoped test selector cannot use file
args at all.

The scope list itself has more limits a selector cannot work around:
- `git diff --name-only` reports a rename by its NEW path only (`diff.renames` defaults on), so the
  deleted old path never reaches any dimension.
- `excludeTestdataPaths` drops `testdata` paths before an engine sees the list.
- Paths are git-quoted (`"caf\303\251.ts"`) unless `core.quotePath` is off.
- Deleted paths break file-args engines (verified 2026-11-03; tracked in ISSUE-235). The diff scope already includes
  deleted files (`git diff --name-only` lists them), and core appends `scope.Files` to every
  file-args engine's argv (`cmd/backstop/pack_gate.go`, `runFindingsEngine`, the non-project-wide
  branch). `semgrep --config r.yml --sarif a.go gone.go`, where `gone.go` does not exist, exits 2
  with "Invalid scanning root: gone.go" in `toolExecutionNotifications` and reports ZERO results,
  dropping a real finding in `a.go`. Core accepts a non-zero exit with a non-empty SARIF payload,
  so a diff that deletes a file silently blanks semgrep findings for the rest of the diff.
  `--no-renames` (Proposal item 2) makes this more frequent, because every rename's old path
  becomes a deleted path in scope.

## Proposal

1. A new optional engine key, `scope_handoff: file`.
   - It is valid only with `scope_kind: project-wide`. Manifest validation rejects it on any other
     `scope_kind`, and rejects unknown values.
   - It applies to findings and coverage engines alike (producer or plain command).
   - When it is set and the scope is non-nil, core:
     - writes the scope to a temp file outside the repository: NUL-separated, project-root-relative
       paths, the list UNFILTERED by `excludeTestdataPaths` (the engine decides what testdata means
       for it) and INCLUDING deleted paths;
     - runs the engine (or its producer) with `BACKSTOP_SCOPE_MODE` set to `diff`, `file` or `all`,
       and, for diff and file modes only, `BACKSTOP_SCOPE_FILE=<path>`. Under `all` the file is
       omitted, because the mode says everything;
     - appends no scope paths to argv, and otherwise shapes args as a project-wide engine does
       (`ProjectTarget` / self-targeting);
     - removes the temp file after the run.
   - A nil scope sets neither variable, and the engine runs exactly as today.
2. Compute scope paths with `git diff --name-only --no-renames -z --relative <base>` and
   `git ls-files --others --exclude-standard -z`, both run with cwd = project root, in bare,
   no-remote fallback and `--base` modes alike. Parse the output through a new NUL-splitting helper
   that keeps each path byte-exact (`gitLines`' `TrimSpace` stays for non-path output). Both sides of
   a rename then reach every dimension, paths arrive unquoted, and paths are project-root-relative.
   This is a general correctness fix: a renamed file's old path is a deletion today's scope hides
   from every dimension.

   Consequences for other checks (part of the same change):
   - `coverage_threshold`'s collapsed code-scope threshold selection
     (`pkg/gate/step_coverage.go`, `coverageSpecRelevantToCodeScope`) must ignore scope paths absent
     from disk. Otherwise a rename's old path selects the old directory's threshold.
   - `contract_signature` now evaluates a contract whose `File` is a renamed-away path. It fails as
     missing, the same as `--all`. This is an intended difference.
   - Baseline fixed-violation reporting now counts old-path entries as fixed. Reporting only.
   - `changedFilesAgainstOriginMain` (`cmd/backstop/gate.go`) must use the same rename-free,
     unquoted, root-relative listing.

   The handoff file keeps deleted paths. The argv filter for deleted and symlink paths is split out
   to ISSUE-235.
3. Separately, and optional: have `resolveGateScopeAll` skip pack-declared `dependency_dirs` (it
   already uses them for the artifact corpus). That shrinks the `--all` argv for every file-args
   engine. On its own it does not remove the limit.

## What the handoff closes

- **`gate --base` and CI checkouts.** Without the handoff, a pack-side selector has to rebuild
  renames and testdata changes from git against the bare-diff base. In a CI checkout `origin/main`
  is HEAD, so that view is empty while core's scope comes from `--base`. The pack therefore runs the
  full suite whenever a scope path is missing from its own diff. The handoff file carries the mode
  and core's own unfiltered, rename-free list for whatever base core used, so the selector needs no
  rename, testdata or base supplement (it still runs `git ls-files --error-unmatch` for the tracked
  opt-in check). `gate --base` and `--file` then scope correctly instead of falling back to full.
- **Projects in a subdirectory of the git repository.** `git diff --name-only` prints paths relative
  to the git TOPLEVEL, and `ls-files --others` prints them relative to the cwd. A backstop project
  rooted in a subdirectory today gets toplevel-relative paths, so `sub/tests/x.test.ts` resolves to
  `<root>/sub/sub/...`. Core should compute every scope path relative to the project root (Proposal
  item 2), for every dimension, not only the handoff. Until it does, the pack runs the full suite
  whenever `git rev-parse --show-prefix` is non-empty.

## Implementation note: -z and gitLines

Item 2's `-z` output must not go through `gitLines` unchanged. `gitLines` splits on newlines and
calls `strings.TrimSpace` on each line, which strips a real leading or trailing space from a path.
Split on NUL and keep each path byte-exact. Test:
`TestComputeGateScope_PathWithLeadingAndTrailingSpaces` (files named `" lead.ts"` and
`"trail.ts "`, in both bare and `--base` mode, reach the scope exactly).

## Known limitations

- The scope temp file is not removed if the gate is killed by a signal. It is a small file in the
  OS temp dir with the prefix `backstop-scope-`.
- `backstop pack test` runs engines with no gate scope, so a `scope_handoff` engine there gets
  neither `BACKSTOP_SCOPE_MODE` nor `BACKSTOP_SCOPE_FILE`.

## Compatibility

`pkg/pack/manifest.go` decodes with plain `yaml.Unmarshal` (non-strict), so an older core ignores
`scope_handoff`. A pack that declares `scope_kind: project-wide` + `scope_handoff: file` therefore
runs its full suite on an older core: a safe degrade, never a narrowed run.

## Pack follow-up

The pack-side change lives in the backstop-ai/typescript-toolchain repo: its test engine returns to
`scope_kind: project-wide` with `scope_handoff: file` and a producer that reads the mode and list
from the environment. That producer can drop its own git supplement (renames, testdata, base
agreement) once core ships items 1 and 2.

## Tests to add in core

- `TestRunFindingsEngine_ScopeHandoffFile_AllModeNoArgvPaths`: a fake runner records argv and env;
  under `--all` with 100k scope files, argv carries no scope paths, `BACKSTOP_SCOPE_MODE=all`, and
  `BACKSTOP_SCOPE_FILE` is unset.
- `TestRunFindingsEngine_ScopeHandoffFile_DiffModeListsUnfilteredScope`: the file holds every scope
  path, `testdata` and deleted ones included, NUL-separated; the env names it; it is gone after the
  run.
- `TestRunFindingsEngine_ScopeHandoffAbsent_Unchanged`: a binding without the key gets today's argv
  exactly (pins ISSUE-091 / ISSUE-040 behaviour).
- `TestRunFindingsEngine_NilScope_NoHandoffEnv`.
- `TestManifest_ScopeHandoffRequiresProjectWide`: `scope_handoff: file` on any other `scope_kind`,
  and any unknown value, is rejected.
- The argv filter test for deleted paths moved to ISSUE-235.
- `TestComputeGateScope_RenameCarriesBothPaths` and `TestComputeGateScope_NonASCIIPathUnquoted`
  (bare, no-remote fallback and `--base`).
- `TestComputeGateScope_PathWithLeadingAndTrailingSpaces` (see above).
- `TestComputeGateScope_ProjectInSubdirectory_PathsRootRelative`: a backstop project at `<repo>/sub`
  gets `tests/x.test.ts`, not `sub/tests/x.test.ts`, for changed and untracked files alike.
- An e2e that runs `gate --all` over a flat `node_modules` above ARG_MAX with a `scope_handoff: file`
  engine, and the engine starts.
