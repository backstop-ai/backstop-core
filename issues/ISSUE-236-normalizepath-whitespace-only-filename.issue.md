---
title: "NormalizePath Drops Whitespace Only Filenames"
schema_version: issue/v1

issue:
  id: ISSUE-236
  title: "NormalizePath Drops Whitespace Only Filenames"
  type: bug
  status: open
  created: "2026-11-05"

complexity:
  scope: contained
  uncertainty: known
  risk: safe
---

# NormalizePath Drops Whitespace Only Filenames

## Problem

`gate.NormalizePath` (`pkg/gate/scope.go`) returns `""` when `strings.TrimSpace(file) == ""`. That
emptiness check is meant to skip blank entries, but it also matches a real path whose name is only
whitespace, for example a file named `" "` or `"\t"`. Since ISSUE-234 the diff scope lists paths
byte-exact (NUL-separated, never trimmed), so such a file now reaches `newGateScope`, which drops it
from `GateScope.Files` and from the scope set. Every dimension then treats a changed file of that
name as out of scope: its findings are filtered out, and no engine is pointed at it.

The bug class: a normalization step that treats "contains only whitespace" as "empty". After
ISSUE-234 made paths byte-exact upstream, this is the one place that can still silently lose a real
changed path.

This predates ISSUE-234. It is rare: whitespace-only file names are unusual, but git allows them.

## Proposal

Treat only the truly empty string as empty in `NormalizePath`: `if file == ""`. Audit the other
callers of `NormalizePath`, which take paths from engine output and baselines, to confirm none
relies on the trim to discard padding. Where one does, trim at that caller instead.

## Tests

- `TestComputeGateScope_WhitespaceOnlyFileNameInScope`: a changed file named `" "` and an untracked
  file named `"\t"` both appear in `scope.Files`, and `Contains` matches them, in bare, no-remote and
  `--base` mode.
- `TestNormalizePath_EmptyStillEmpty`: `""` still normalizes to `""`.
