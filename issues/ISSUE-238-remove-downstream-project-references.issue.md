---
title: "Remove Downstream Project References"
schema_version: issue/v1

issue:
  id: ISSUE-238
  title: "Remove Downstream Project References"
  type: policy-violation
  status: ready
  created: "2026-12-05"

complexity:
  scope: contained
  uncertainty: known
  risk: safe

verification:
  level: unit
  coverage_threshold: 90
  test_command: "./bin/backstop gate --all"

implementation:
  summary: >
    On main: replace the private org coordinate on line 10 of
    pkg/recipe/testdata/captured/CAPTURE-SOURCE-create.md with
    "a downstream project" while preserving the bclabs-portal project name,
    ~/src/projects/bclabs-portal path, and the sha256-verified capture-payload
    fixture files byte-for-byte. On unmerged branches: add new fast-forward
    commits that remove references in ISSUE-237 (branch issue-incremental-gates,
    commit 736ac05) and ISSUE-205 (branches sharing commit f689867) plus the
    inherited CAPTURE-SOURCE-create.md line 10 on each, without force-pushing,
    rewriting history, or deleting branches. At repo root: add
    downstream_privacy_test.go (package backstopcore_test) with a tree-walking
    scanner that constructs all forbidden patterns programmatically from neutral
    fragments, and two tests — one asserting zero violations in the live tree,
    one asserting the scanner catches case/separator variants — so the guard is
    permanently self-enforcing.
  package: github.com/backstop-ai/backstop-core

requirements:
  - id: REQ-001
    text: >
      On main, pkg/recipe/testdata/captured/CAPTURE-SOURCE-create.md line 10 must
      not contain the private org coordinate (the GitHub organization slug for a
      downstream project). The replacement must use the phrase "a downstream
      project" in place of the org-qualified repo path while leaving the
      bclabs-portal project name, the ~/src/projects/bclabs-portal local path, and
      all sha256-verified capture-payload fixture files under
      pkg/recipe/testdata/captured/create/ and merge/ byte-for-byte unchanged.
      After the fix, zero references to the downstream project name or its private
      org coordinate may remain anywhere in the main-branch tree.
  - id: REQ-002
    text: >
      The unmerged remote branches issue-incremental-gates (carrying ISSUE-237 at
      commit 736ac05) and the two branches whose current tip is commit f689867 —
      the legacy unmerged POC base branch whose name embeds the downstream project
      -poc prefix, and issue-190-restore-canonical-homepage — must be cleaned of
      downstream project and private org coordinate references via new commits
      that fast-forward those branch tips. No force-push, no history rewrite, and
      no branch deletion is permitted. Any branch whose name itself encodes a
      forbidden string and cannot be cleaned without deletion approval must be
      explicitly reported and excluded from automated cleanup.
  - id: REQ-003
    text: >
      A new file downstream_privacy_test.go in package backstopcore_test at the
      repo root must define scanTreeForDownstreamProjectRefs(root string)
      ([]string, error) and two tests: TestPublicRepo_NoDownstreamProjectReferences,
      which walks the live tree skipping .git, .backstop, bin, dist, and
      node_modules and asserts zero matches; and
      TestPublicRepo_DownstreamPrivacyScannerCatchesVariants, which asserts the
      scanner catches case and separator variants of the downstream project name,
      the -poc slug, and the private org coordinate. Forbidden patterns must be
      constructed programmatically from neutral fragments so that zero forbidden
      literals appear in downstream_privacy_test.go itself. The strings
      bclabs-portal and "a downstream project" must not produce false positives.
  - id: REQ-004
    text: >
      Public-repo hygiene governs the artifact corpus itself. ISSUE-238,
      PLAN-ISSUE-238, downstream_privacy_test.go, CAPTURE-SOURCE-create.md after
      its fix, and every new commit message, branch name, and PR description
      introduced by this remediation must contain zero forbidden tokens — the
      downstream project name, the -poc slug, and the private org coordinate.
      Because TestPublicRepo_NoDownstreamProjectReferences walks issues/, plans/,
      specs/, bundles/, directives/, adrs/, docs/, sources, and fixtures, that test
      transitively enforces REQ-004 on every new artifact file once REQ-003 lands.

claims:
  - id: CLM-001
    requirement: REQ-001
    text: >
      After the CAPTURE-SOURCE-create.md fix lands on main, the live tree walk
      performed by scanTreeForDownstreamProjectRefs from the repo root returns
      zero offending paths, and bclabs-portal, ~/src/projects/bclabs-portal, and
      all sha256-verified fixture files under pkg/recipe/testdata/captured/ are
      byte-for-byte unchanged.
    tests:
      - TestPublicRepo_NoDownstreamProjectReferences
  - id: CLM-002
    requirement: REQ-002
    text: >
      After the cleanup commits land on issue-incremental-gates and the two
      f689867-tip branches, a per-branch tree walk finds zero downstream project
      or private org coordinate references in ISSUE-237, ISSUE-205, and
      CAPTURE-SOURCE-create.md on each respective branch. Any branch whose name
      itself encodes a forbidden string is reported in evidence and excluded from
      automated cleanup without deletion authorization.
    tests:
      - TestPublicRepo_NoDownstreamProjectReferences
      - TestPublicRepo_DownstreamPrivacyScannerCatchesVariants
  - id: CLM-003
    requirement: REQ-003
    text: >
      downstream_privacy_test.go compiles in package backstopcore_test, exports
      scanTreeForDownstreamProjectRefs with the specified signature, and both
      tests pass: TestPublicRepo_NoDownstreamProjectReferences returns zero
      offenders on the clean tree, and
      TestPublicRepo_DownstreamPrivacyScannerCatchesVariants confirms the scanner
      rejects case/separator variants of the downstream project name and the
      private org coordinate while allowing bclabs-portal and "a downstream
      project" without false positives. Zero forbidden literals appear in
      downstream_privacy_test.go itself.
    tests:
      - TestPublicRepo_NoDownstreamProjectReferences
      - TestPublicRepo_DownstreamPrivacyScannerCatchesVariants
  - id: CLM-004
    requirement: REQ-004
    text: >
      The live-tree walk TestPublicRepo_NoDownstreamProjectReferences passes green
      on the final state of main inclusive of ISSUE-238, PLAN-ISSUE-238, and
      downstream_privacy_test.go, confirming the artifact corpus itself carries
      zero forbidden tokens.
    tests:
      - TestPublicRepo_NoDownstreamProjectReferences

contracts:
  - file: downstream_privacy_test.go
    provides:
      - name: scanTreeForDownstreamProjectRefs
        kind: function
        signature: "func scanTreeForDownstreamProjectRefs(root string) ([]string, error)"
  - file: pkg/recipe/testdata/captured/CAPTURE-SOURCE-create.md
    consumes:
      - source: downstream_privacy_test.go
        name: scanTreeForDownstreamProjectRefs
        kind: function
---

# Remove Downstream Project References

## Problem

An audit across `main` and all local/remote branches found references to a
downstream project and its private GitHub organization coordinate embedded in
tracked files:

**On `main`:** `pkg/recipe/testdata/captured/CAPTURE-SOURCE-create.md` line 10
contains the private org-qualified repo path (the organization coordinate for a
downstream project alongside its bclabs-portal project name). The sha256-verified
fixture payloads under `pkg/recipe/testdata/captured/create/` and `merge/` are
unaffected — only the prose capture-origin note on line 10 carries the violation.

**On unmerged branch `issue-incremental-gates` (commit `736ac05`):**
`issues/ISSUE-237-incremental-gates-reuse-checks-by-read-inputs.issue.md` contains
five references to a downstream project and its private org repo across lines 25,
78, 80, 83, and 84, plus inherits the `CAPTURE-SOURCE-create.md` line 10 violation
from its pre-fix `main` base.

**On unmerged branches sharing tip commit `f689867`** — the legacy unmerged POC
base branch whose name embeds the downstream project `-poc` prefix, and
`issue-190-restore-canonical-homepage` which points to the same tip —
`issues/ISSUE-205-gate-all-scans-gitignored-artifacts.issue.md` line 58 names a
private org design-system pack alongside `typography-restraint` and
`palette-adherence`, plus inherits the `CAPTURE-SOURCE-create.md` line 10
violation.

**Excluded:** `origin/cursor/annotate-issue-090-tag-lag-ae3e` (PR #46) is cleaned
separately and is not in scope here. Other stale merged or closed PR branches only
inherit the `CAPTURE-SOURCE-create.md` line 10 violation from pre-fix `main` and
are not pushed to unrequested.

There is no permanent regression guard. Without a scanner in the test suite, a
future commit or artifact can re-introduce a forbidden reference with no automated
catch.

## Solution

Three coordinated changes:

1. **Fix `main`:** Replace the private org coordinate on line 10 of
   `pkg/recipe/testdata/captured/CAPTURE-SOURCE-create.md` with the phrase
   "a downstream project", preserving the standalone `bclabs-portal` name and
   `~/src/projects/bclabs-portal` path and leaving all sha256-verified fixture
   files byte-for-byte unchanged.

2. **Fix unmerged branches:** Add new fast-forward commits to
   `issue-incremental-gates` (cleaning ISSUE-237 lines 25, 78, 80, 83, 84 and
   `CAPTURE-SOURCE-create.md`) and to the two `f689867`-tip branches (cleaning
   ISSUE-205 line 58 and `CAPTURE-SOURCE-create.md`). No force-push, history
   rewrite, or branch deletion. The branch whose name itself embeds the forbidden
   string must be reported and excluded from automated name changes — only its
   file content is cleaned via a new commit on the existing branch.

3. **Add regression guard:** Introduce `downstream_privacy_test.go` at the repo
   root (`package backstopcore_test`) with `scanTreeForDownstreamProjectRefs` and
   tests `TestPublicRepo_NoDownstreamProjectReferences` and
   `TestPublicRepo_DownstreamPrivacyScannerCatchesVariants`. The scanner constructs
   all forbidden patterns from neutral fragments — zero forbidden literals appear in
   the test file itself — and allows `bclabs-portal` and `"a downstream project"`
   without false positives.

## Verification

`TestPublicRepo_NoDownstreamProjectReferences` must fail before the fix (live tree
has violations) and pass after (zero matches returned), walking all files except
`.git`, `.backstop`, `bin`, `dist`, and `node_modules`.

`TestPublicRepo_DownstreamPrivacyScannerCatchesVariants` must pass, asserting the
scanner catches at minimum: the canonical mixed-case form, the all-lowercase form,
the hyphen-separated form, the `-poc` slug appended, and the bare private org
coordinate — while `bclabs-portal` and `"a downstream project"` yield no false
positives.

Both tests live in `downstream_privacy_test.go` and carry zero forbidden literals;
the scanner itself provides the falsifier.

Authoritative acceptance is `./bin/backstop gate --all`.

## References

- `pkg/recipe/testdata/captured/CAPTURE-SOURCE-create.md` line 10 — capture-origin
  note containing the private org coordinate (violation on `main`).
- `issues/ISSUE-237-incremental-gates-reuse-checks-by-read-inputs.issue.md`
  lines 25, 78, 80, 83, 84 on branch `issue-incremental-gates` commit `736ac05`.
- `issues/ISSUE-205-gate-all-scans-gitignored-artifacts.issue.md` line 58 on the
  two branches sharing commit `f689867`.
- `module_path_test.go` — existing root-package tree-walk guard (`package
  backstopcore_test`); the new scanner follows the same structural pattern.
- `downstream_privacy_test.go` — new file (to be created); provides
  `scanTreeForDownstreamProjectRefs`.

## Existence-in-world Check

All 50 remote branches and all `refs/tags/backstop/issue/*` tags were checked.
ISSUE-237 exists on the unmerged branch `issue-incremental-gates` (the file
carrying the violations); tag `backstop/issue/237` is reserved and ID 237 was
therefore skipped. ISSUE-238 is the next free ID: `backstop/issue/238` was
reserved atomically by the scaffold command and no other artifact file uses it.

No open issue in `issues/` owns this remediation. No bundle charter in `bundles/`
names public-repo hygiene cleanup as in-scope work. The violations are live
evidence from the audit; this issue is the first artifact to claim them.
