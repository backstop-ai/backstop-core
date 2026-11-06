---
title: "File Args Argv Missing And Symlink Paths"
schema_version: issue/v1

issue:
  id: ISSUE-235
  title: "File Args Argv Missing And Symlink Paths"
  type: bug
  status: open
  created: "2026-11-03"

complexity:
  scope: contained
  uncertainty: known
  risk: moderate
---

# File Args Argv Missing And Symlink Paths

## Problem

Core appends the diff scope's files to every file-args engine's argv (`cmd/backstop/pack_gate.go`,
`runFindingsEngine`, the non-project-wide branch, after `excludeTestdataPaths`). The diff scope
already includes deleted files (`git diff --name-only` lists them), and it can include symlinks.
Neither is a valid scan target for every tool.

Verified 2026-11-03 with semgrep 1.156.0, ast-grep 0.43.0 and BSD grep 2.6.0. In each probe
`a.go` holds one finding and the command line carries one extra target:

| tool (as packs invoke it) | extra = missing file | extra = symlink to a real file | extra = dangling symlink |
| --- | --- | --- | --- |
| `semgrep --sarif --quiet --config` | exit 2, 0 results, notification "Invalid scanning root: gone.go" | exit 2, 0 results ("... is a symbolic link. Semgrep skips symbolic links") | exit 2, 0 results |
| `ast-grep scan --json --config` | exit 1, finding kept | finding kept, link target scanned too | finding kept |
| `ast-grep run --json --pattern` | exit 0, finding kept | kept, link target scanned too | kept |
| `grep -rn -H -I -e` | exit 2, finding kept | exit 0, link skipped | exit 0 |

Core accepts a non-zero exit with a non-empty SARIF payload. For semgrep, a diff that deletes a
file, or a diff with a symlink in scope, therefore silently blanks every semgrep finding for the
whole diff: a silent green that exists today. A rename-free scope (ISSUE-234, Proposal item 2)
makes it more frequent, because every rename's old path becomes a deleted path in scope.

## Proposal

In that argv branch, after `excludeTestdataPaths`, narrow the list to the scannable paths: those
whose `os.Lstat` succeeds and that are not symlinks (no `ModeSymlink`).

- Directories are kept. A contract absence scope may be a directory.
- Narrow-only: the list is narrowed only when at least one scannable path remains. If every path
  would be dropped, the list is passed unchanged, exactly as today. There is nothing real to find,
  and an empty target list would make the tool scan its whole working directory.
- No skip, no advisory and no new warning. The engine is dispatched as today; only its target list
  narrows. An already-empty list still appends nothing, and the project root is never a target.
- Only argv is filtered. `GateScope.Files` and every other dimension are unchanged.

## Residual

- A changed symlink is no longer scanned through the link while a real file remains in scope. Its
  target is scanned when the target itself is in scope.
- When every scoped path is missing or a symlink, the list is passed as before, so semgrep still
  reports zero results for that engine. There is nothing real to find in that case.
- grep's exit 2 on a missing path is accepted today because its payload is non-empty. After the fix
  it no longer happens.

## Tests

- `TestRunFindingsEngine_FileArgs_DropsMissingAndSymlinkPaths`:
  - a mixed scope keeps only the on-disk, non-symlink paths, in order;
  - a valid symlink and a dangling symlink are both dropped, and a directory is kept;
  - a scope where nothing would remain is passed unchanged, never the project root;
  - an existing `testdata` path is still dropped.

## Relationship

Split out of ISSUE-234, where it was Proposal item 3. It is a separate silent-green bug and ships
in the same commit series.
