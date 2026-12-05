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
    "a downstream project" while preserving bclabs-portal, bclabs-brief-builder,
    ~/src/projects/bclabs-portal, and all sha256-verified capture-payload fixture
    files byte-for-byte. On unmerged branches: add separate new fast-forward
    commits to each of the three affected branch tips — issue-incremental-gates
    (736ac05, cleaning ISSUE-237 and CAPTURE-SOURCE-create.md),
    issue-190-restore-canonical-homepage (f689867, cleaning ISSUE-205 and
    CAPTURE-SOURCE-create.md), and the legacy unmerged POC base branch whose name
    embeds the downstream project -poc prefix (also at f689867, cleaned by a
    separate commit); no force-push, history rewrite, or branch deletion; the
    legacy -poc-named branch is reported but not renamed without founder approval;
    all three cleanup commit SHAs recorded in evidence. At repo root: add
    downstream_privacy_test.go (package backstopcore_test) with
    scanTreeForDownstreamProjectRefs and three tests —
    TestPublicRepo_NoDownstreamProjectReferences,
    TestPublicRepo_CaptureSourceCreateCleanAndFixturesIntact, and
    TestPublicRepo_DownstreamPrivacyScannerCatchesVariants — scanner patterns
    constructed from neutral fragments with zero forbidden literals in the test
    file itself.
  package: github.com/backstop-ai/backstop-core

requirements:
  - id: REQ-001
    text: >
      On main, pkg/recipe/testdata/captured/CAPTURE-SOURCE-create.md line 10 must
      not contain the private org coordinate (the GitHub organization slug
      constructed from "bc" + "labs" + "-ai"). The replacement must use the phrase
      "a downstream project" in place of the org-qualified repo path while
      preserving the standalone bclabs-portal project name, the
      ~/src/projects/bclabs-portal local path, any bclabs-brief-builder
      references, and all sha256-verified capture-payload fixture files under
      pkg/recipe/testdata/captured/create/ and merge/ byte-for-byte unchanged.
      Only the downstream project name (constructed from "third" + optional
      separator + "shift" and its variants), the -poc slug, and the private org
      coordinate are forbidden; bclabs-portal and bclabs-brief-builder are
      legitimate public fixtures and must not be altered.
  - id: REQ-002
    text: >
      Three unmerged remote branches must have their file content cleaned via
      separate new fast-forward commits, one per branch: (1) branch
      issue-incremental-gates (ISSUE-237 at commit 736ac05) — scrub the downstream
      project name and private org coordinate from
      issues/ISSUE-237-incremental-gates-reuse-checks-by-read-inputs.issue.md
      lines 25, 78, 80, 83, and 84, and from
      pkg/recipe/testdata/captured/CAPTURE-SOURCE-create.md line 10; (2) branch
      issue-190-restore-canonical-homepage (tip commit f689867) — scrub
      issues/ISSUE-205-gate-all-scans-gitignored-artifacts.issue.md line 58 and
      CAPTURE-SOURCE-create.md line 10; (3) the legacy unmerged POC base branch
      whose name embeds the downstream project -poc prefix (also at tip commit
      f689867) — scrub ISSUE-205 line 58 and CAPTURE-SOURCE-create.md line 10 via
      a separate new commit on that branch. No force-push, history rewrite, or
      branch deletion is permitted. Renaming or deleting the legacy branch whose
      name itself embeds the -poc slug requires explicit founder approval and is
      excluded from automated scope; that branch name must be reported out-of-repo
      only (in the session summary and coordinator response, never in any tracked
      repository artifact or plan notes); tracked artifacts and plan notes refer to
      it only by neutral description plus its cleaned tip SHA so REQ-004 and
      TestPublicRepo_NoDownstreamProjectReferences stay green. All three cleanup
      commit SHAs are recorded in final evidence.
  - id: REQ-003
    text: >
      A new file downstream_privacy_test.go in package backstopcore_test at the
      repo root must define scanTreeForDownstreamProjectRefs(root string)
      ([]string, error) and three tests. The scanner detects two forbidden pattern
      families, constructed programmatically from neutral fragments so that zero
      forbidden literals appear in downstream_privacy_test.go itself: (a)
      case-insensitive match of the downstream project name constructed from
      "third" + optional separator matching [ _.-]? + "shift", catching
      mixed-case, lowercase, hyphenated, spaced, and dotted variants including
      -poc-suffixed slugs; (b) case-insensitive match of the private org
      coordinate constructed from "bc" + "labs" + "-ai". The following strings
      must not produce false positives: bclabs-portal, bclabs-brief-builder,
      "a downstream project", "third-party", and "bitshift". The tree walk must
      use root-anchored relative-path skips on exactly these top-level names:
      .git, .backstop, bin, dist, node_modules, cover.out, gate-report.json, and
      ast-grep.zip — so a nested directory sharing a basename (such as
      cmd/backstop/testdata/go-toolchain/.backstop/) is NOT skipped, matching the
      root-anchored rule established in module_path_test.go. The three mandated
      tests are: TestPublicRepo_NoDownstreamProjectReferences (live tree walk on
      main, asserts zero offenders); TestPublicRepo_CaptureSourceCreateCleanAndFixturesIntact
      (verifies CAPTURE-SOURCE-create.md retains "bclabs-portal",
      "~/src/projects/bclabs-portal", and "a downstream project", and verifies
      sha256 digests 978e7bc19e83d15b707743e299bec3356b964ba5990d2110d7d665b60f2d551a
      for create/payload.expected.json and
      95cc8b748cc0310f2715c0b5b03412aded4c259049889e004078d5dcd99aff57 for
      merge/unsupported-target.md are unchanged); and
      TestPublicRepo_DownstreamPrivacyScannerCatchesVariants (asserts the scanner
      catches case/separator variants of the downstream project name and the
      private org coordinate while confirming the five positive non-matches above
      yield no false positives).
  - id: REQ-004
    text: >
      Public-repo hygiene governs the artifact corpus itself. ISSUE-238,
      PLAN-ISSUE-238, downstream_privacy_test.go, CAPTURE-SOURCE-create.md after
      its fix, and every new commit message, branch name, and PR description
      introduced by this remediation must contain zero forbidden tokens — the
      downstream project name (and its -poc slug) and the private org coordinate.
      Because TestPublicRepo_NoDownstreamProjectReferences walks issues/, plans/,
      specs/, bundles/, directives/, adrs/, docs/, sources, and fixtures, that test
      transitively enforces REQ-004 on every new artifact file once REQ-003 lands.

claims:
  - id: CLM-001
    requirement: REQ-001
    text: >
      After the CAPTURE-SOURCE-create.md fix lands on main, the live tree walk
      performed by scanTreeForDownstreamProjectRefs returns zero offending paths;
      CAPTURE-SOURCE-create.md retains "bclabs-portal", "~/src/projects/bclabs-portal",
      and "a downstream project"; and sha256 digests
      978e7bc19e83d15b707743e299bec3356b964ba5990d2110d7d665b60f2d551a
      (create/payload.expected.json) and
      95cc8b748cc0310f2715c0b5b03412aded4c259049889e004078d5dcd99aff57
      (merge/unsupported-target.md) are unchanged.
    tests:
      - TestPublicRepo_NoDownstreamProjectReferences
      - TestPublicRepo_CaptureSourceCreateCleanAndFixturesIntact
  - id: CLM-002
    requirement: REQ-002
    text: >
      After the three branch-cleanup commits land, the scanner applied to a
      temporary tree extracted from each cleaned branch tip finds zero downstream
      project or private org coordinate references in ISSUE-237, ISSUE-205, and
      CAPTURE-SOURCE-create.md on each respective branch.       The legacy branch whose name embeds the -poc slug is confirmed in evidence
      with its cleaned tip SHA; its literal branch name is reported out-of-repo
      only (session summary and coordinator response), never in any tracked
      artifact or plan notes, which refer to it only by neutral description plus
      tip SHA so REQ-004 and TestPublicRepo_NoDownstreamProjectReferences stay
      green. All three cleanup commit SHAs are recorded in final evidence. The
      scanner's ability to detect variant shapes on extracted trees is verified by
      TestPublicRepo_DownstreamPrivacyScannerCatchesVariants; per-branch scripted
      verification runs outside the main-branch gate by invoking
      scanTreeForDownstreamProjectRefs against a git worktree or git archive
      checkout of each cleaned branch tip (without copying
      downstream_privacy_test.go onto those branches), or equivalently by an
      out-of-tree neutral-fragment regex grep, combined with backstop artifact
      validate on ISSUE-237 and ISSUE-205 on their respective branches.
    tests:
      - TestPublicRepo_DownstreamPrivacyScannerCatchesVariants
  - id: CLM-003
    requirement: REQ-003
    text: >
      downstream_privacy_test.go compiles in package backstopcore_test, defines
      scanTreeForDownstreamProjectRefs with the specified signature, and all three
      tests pass: TestPublicRepo_NoDownstreamProjectReferences returns zero
      offenders on the clean tree; TestPublicRepo_CaptureSourceCreateCleanAndFixturesIntact
      verifies the fix file retains the allowed strings and the sha256 digests
      match; TestPublicRepo_DownstreamPrivacyScannerCatchesVariants confirms the
      scanner rejects all case/separator variants of the downstream project name
      and the private org coordinate while bclabs-portal, bclabs-brief-builder,
      "a downstream project", "third-party", and "bitshift" yield no false
      positives. Zero forbidden literals appear in downstream_privacy_test.go
      itself.
    tests:
      - TestPublicRepo_NoDownstreamProjectReferences
      - TestPublicRepo_CaptureSourceCreateCleanAndFixturesIntact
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
   "a downstream project", preserving the standalone `bclabs-portal` name,
   any `bclabs-brief-builder` references, and the `~/src/projects/bclabs-portal`
   path, leaving all sha256-verified fixture files byte-for-byte unchanged.

2. **Fix unmerged branches (three separate commits):** Add one new fast-forward
   commit to each of the three affected branch tips:
   - `issue-incremental-gates`: clean ISSUE-237 lines 25, 78, 80, 83, 84 and
     `CAPTURE-SOURCE-create.md` line 10.
   - `issue-190-restore-canonical-homepage`: clean ISSUE-205 line 58 and
     `CAPTURE-SOURCE-create.md` line 10.
   - The legacy unmerged POC base branch whose name embeds the `-poc` prefix:
     clean ISSUE-205 line 58 and `CAPTURE-SOURCE-create.md` line 10 via a
     separate commit on that branch; its literal branch name is reported
     out-of-repo only (session summary / coordinator response, never in any
     tracked artifact or plan notes, which use neutral description plus tip SHA);
     renaming or deleting it requires explicit founder approval.

   No force-push, history rewrite, or branch deletion on any branch. All three
   cleanup commit SHAs recorded in final evidence.

3. **Add regression guard:** Introduce `downstream_privacy_test.go` at the repo
   root (`package backstopcore_test`) with `scanTreeForDownstreamProjectRefs` and
   three tests: `TestPublicRepo_NoDownstreamProjectReferences`,
   `TestPublicRepo_CaptureSourceCreateCleanAndFixturesIntact`, and
   `TestPublicRepo_DownstreamPrivacyScannerCatchesVariants`. All forbidden patterns
   are constructed from neutral fragments — zero forbidden literals appear in the
   test file itself — and `bclabs-portal`, `bclabs-brief-builder`,
   `"a downstream project"`, `"third-party"`, and `"bitshift"` yield no false
   positives. Root-anchored skips follow the pattern of `module_path_test.go`.

## Verification

**`TestPublicRepo_NoDownstreamProjectReferences`** must fail before the fix (live
tree has violations) and pass after, walking all files except the root-anchored
skips `.git`, `.backstop`, `bin`, `dist`, `node_modules`, `cover.out`,
`gate-report.json`, and `ast-grep.zip`; nested directories sharing those basenames
(e.g. `cmd/backstop/testdata/go-toolchain/.backstop/`) are NOT skipped.

**`TestPublicRepo_CaptureSourceCreateCleanAndFixturesIntact`** must assert that
after the fix `CAPTURE-SOURCE-create.md` contains `"bclabs-portal"`,
`"~/src/projects/bclabs-portal"`, and `"a downstream project"`, and that the
sha256 digests of `create/payload.expected.json`
(`978e7bc19e83d15b707743e299bec3356b964ba5990d2110d7d665b60f2d551a`) and
`merge/unsupported-target.md`
(`95cc8b748cc0310f2715c0b5b03412aded4c259049889e004078d5dcd99aff57`) are
unchanged.

**`TestPublicRepo_DownstreamPrivacyScannerCatchesVariants`** must pass, asserting
the scanner catches at minimum: the canonical mixed-case form, the all-lowercase
form, the hyphen-separated form, the `-poc`-suffixed slug, and the bare private
org coordinate — while `bclabs-portal`, `bclabs-brief-builder`,
`"a downstream project"`, `"third-party"`, and `"bitshift"` yield zero false
positives.

All three tests live in `downstream_privacy_test.go` and carry zero forbidden
literals; the scanner itself provides the falsifier.

Per-branch verification (outside `./bin/backstop gate --all`, which inspects only
the checked-out `main` tree) runs without copying `downstream_privacy_test.go`
onto the unmerged branches: invoke `scanTreeForDownstreamProjectRefs` against a
`git worktree` or `git archive` checkout of each cleaned branch tip, or
equivalently run an out-of-tree neutral-fragment regex grep over the extracted
tree, combined with `backstop artifact validate` on `ISSUE-237` and `ISSUE-205`
on their respective branches. Results and all three cleanup commit SHAs are
recorded in final evidence. The literal name of the `-poc`-named branch appears
only in that out-of-repo evidence (session summary / coordinator response);
tracked artifacts and plan notes use neutral description plus tip SHA only.

Authoritative acceptance for `main` is `./bin/backstop gate --all`.

## References

- `pkg/recipe/testdata/captured/CAPTURE-SOURCE-create.md` line 10 — capture-origin
  note containing the private org coordinate (violation on `main`).
- `issues/ISSUE-237-incremental-gates-reuse-checks-by-read-inputs.issue.md`
  lines 25, 78, 80, 83, 84 on branch `issue-incremental-gates` commit `736ac05`.
- `issues/ISSUE-205-gate-all-scans-gitignored-artifacts.issue.md` line 58 on the
  two branches sharing commit `f689867`.
- `module_path_test.go` — existing root-package tree-walk guard (`package
  backstopcore_test`); the new scanner follows the same root-anchored skip pattern.
- `downstream_privacy_test.go` — new file (to be created); provides
  `scanTreeForDownstreamProjectRefs`.

## Existence-in-world Check

All local and remote branches and all `refs/tags/backstop/issue/*` tags were
checked. ISSUE-237 exists on the unmerged remote branch `issue-incremental-gates`
as a file in the artifact corpus; no remote tag `backstop/issue/237` exists (every
ID from 001 through 236 and 238 is reserved on origin; 237 is the only gap). ID 237
was therefore skipped and not reused. ISSUE-238 is the next free ID: `backstop/issue/238` was
reserved atomically by the scaffold command and no other artifact file uses it.

No open issue in `issues/` owns this remediation. No bundle charter in `bundles/`
names public-repo hygiene cleanup as in-scope work. The violations are live
evidence from the audit; this issue is the first artifact to claim them.
