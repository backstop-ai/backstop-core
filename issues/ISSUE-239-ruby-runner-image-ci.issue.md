---
title: "Ruby setup-ruby fails on ubuntu-26.04 runner — 3.3.4 tarball unavailable"
schema_version: issue/v1

issue:
  id: ISSUE-239
  title: "Ruby setup-ruby fails on ubuntu-26.04 runner — 3.3.4 tarball unavailable"
  type: bug
  status: ready
  created: "2026-12-05"

complexity:
  scope: contained
  uncertainty: known
  risk: safe

verification:
  level: unit
  coverage_threshold: 90
  test_command: "go test -run TestWorkflows_RubySetup . "

implementation:
  summary: >
    Update the `ruby-version` and/or `runs-on` declarations in
    `.github/workflows/site-verification.yml`,
    `.github/workflows/pages.yml`, and
    `.github/workflows/ci.yml` (job `website-capabilities`) so that all three
    workflows reference a runner-image/ruby-version combination for which the
    `setup-ruby` action can fetch a prebuilt tarball (HTTP 200, not 404).
    Non-binding candidate directions: pin `runs-on` to a named ubuntu image that
    ships the ruby-builder tarball for 3.3.4; or move `ruby-version` to a version
    published for the current ubuntu-latest image (verify github-pages 232
    compatibility in docs/Gemfile.lock before choosing); or pin all three
    consistently. Add two structural regression tests in `workflows_test.go` that
    assert the declared runner image and ruby version are identical across all
    three workflows, so future drift is caught statically.
  package: github.com/backstop-ai/backstop-core

requirements:
  - id: REQ-001
    text: >
      All three `setup-ruby` invocations — in `site-verification.yml` job
      "Build and verify public site", `pages.yml` job "Build and verify public
      site", and `ci.yml` job `website-capabilities` — must succeed without error
      on the runner image that `ubuntu-latest` currently resolves to. The
      `ruby-version` and `runs-on` values in those workflow files must together
      reference a combination for which the `setup-ruby` action can fetch a
      prebuilt tarball (HTTP 200). No `Unavailable version` or HTTP 404 error may
      appear in the Ruby setup step of any of the three workflows.
  - id: REQ-002
    text: >
      The three Ruby-using workflow jobs must declare the same `runs-on` value and
      the same `ruby-version` string. If the fix pins to a named runner image, all
      three jobs must reference that same image name; if it moves to a new
      ruby-version, all three workflow files must use that same version string.
      Consistency is enforced by tests that parse the YAML files at the repo root
      and fail if any value drifts.
  - id: REQ-003
    text: >
      After the fix, the `Pages` workflow's "Deploy verified public site" and
      "Verify authoritative deployment identity" jobs must run to completion on
      every main-branch push, no longer skipped because of a failing "Build and
      verify public site" job. The `CI` workflow's "Backstop Gate" job result must
      be unaffected by the change.

claims:
  - id: CLM-001
    requirement: REQ-001
    text: >
      After the fix, a CI run on the main branch completes the Ruby setup step in
      all three workflows without an `Unavailable version` error, confirmed by
      green-passing jobs. The absence of recurrence is structurally guarded by
      `TestWorkflows_RubySetupVersionConsistentAcrossWorkflows` and
      `TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows`, which parse
      the three workflow YAML files and assert that the declared `ruby-version`
      and `runs-on` values are identical across all three Ruby-dependent jobs.
    tests:
      - TestWorkflows_RubySetupVersionConsistentAcrossWorkflows
      - TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows
  - id: CLM-002
    requirement: REQ-002
    text: >
      `TestWorkflows_RubySetupVersionConsistentAcrossWorkflows` asserts that the
      `ruby-version` declared in the `setup-ruby` step of
      `site-verification.yml`, `pages.yml`, and `ci.yml` are all equal.
      `TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows` asserts that
      the `runs-on` value of those same three jobs are all equal. Both tests fail
      if any single workflow drifts from the others.
    tests:
      - TestWorkflows_RubySetupVersionConsistentAcrossWorkflows
      - TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows
  - id: CLM-003
    requirement: REQ-003
    text: >
      After the fix, the first CI run on the main branch shows the "Deploy
      verified public site" and "Verify authoritative deployment identity" jobs
      completing (not skipped), and the "Backstop Gate" job result is unchanged.
      Structural verification is provided by CLM-001 and CLM-002; the job
      completion itself is confirmed from the GitHub Actions run summary.
    tests:
      - TestWorkflows_RubySetupVersionConsistentAcrossWorkflows

contracts:
  - file: workflows_test.go
    provides:
      - name: TestWorkflows_RubySetupVersionConsistentAcrossWorkflows
        kind: function
        signature: "func TestWorkflows_RubySetupVersionConsistentAcrossWorkflows(t *testing.T)"
      - name: TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows
        kind: function
        signature: "func TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows(t *testing.T)"
---

# Ruby setup-ruby fails on ubuntu-26.04 runner — 3.3.4 tarball unavailable

## Problem

GitHub Actions runner images for `ubuntu-latest` now resolve to ubuntu-26.04.
The `ruby/setup-ruby` action, configured with `ruby-version: "3.3.4"` in three
workflows, fails at setup time with:

```
Error: Unavailable version 3.3.4 for ruby on ubuntu-26.04
Cause: Unexpected HTTP response: 404
```

No prebuilt ruby-builder tarball for Ruby 3.3.4 exists for ubuntu-26.04. The
failure occurs before any repository code runs and is unrelated to repo content.
The `Backstop Gate` job passes on the same run.

**Affected workflows and jobs:**

- `.github/workflows/site-verification.yml` ("Site Verification") — job "Build
  and verify public site": `ruby/setup-ruby` pinned by SHA
  `95ef2b042f9d7a56d8268cba8559e2842e2ad01b`, `ruby-version: "3.3.4"`,
  `runs-on: ubuntu-latest`.
- `.github/workflows/pages.yml` ("Pages") — job "Build and verify public site":
  same SHA pin, same `ruby-version`, `runs-on: ubuntu-latest`.
- `.github/workflows/ci.yml` ("CI") — job `website-capabilities`:
  `ruby/setup-ruby@v1` (floating tag), `ruby-version: "3.3.4"`,
  `runs-on: ubuntu-latest`.

**Observed impact:**

The push of commit `f36d3cd` to main (GitHub Actions run 47553421102, 2026-12-05)
failed on all three Ruby-dependent jobs. As a result, the "Pages" workflow's
"Deploy verified public site" and "Verify authoritative deployment identity" jobs
were skipped: the public site is not being deployed to GitHub Pages. The same
failure was first observed on PR 47 and on the `cursor/annotate-issue-090-tag-lag-ae3e`
branch on 2026-12-05. The last successful "Site Verification" run was 2026-10-17;
the last successful Pages deployment was 2026-11-06.

**Contributing factors:**

`docs/Gemfile.lock` pins `github-pages 232` and `webrick 1.9.1`. There is no
`.ruby-version` file at the repo root. The `ci.yml` job uses a floating
`ruby/setup-ruby@v1` tag while the other two use a pinned SHA — the SHA and
floating-tag references are therefore inconsistent across the three files.

## Solution

The fix is not mandated here; candidate directions are listed non-bindingly in the
implementation block. Any fix must satisfy REQ-001 through REQ-003: the chosen
`ruby-version` and `runs-on` values must resolve to a prebuilt tarball the action
can fetch, all three workflow files must be updated consistently to the same values,
and `github-pages 232` compatibility in `docs/Gemfile.lock` must be verified before
changing the Ruby version.

## Verification

`TestWorkflows_RubySetupVersionConsistentAcrossWorkflows` parses
`.github/workflows/site-verification.yml`, `.github/workflows/pages.yml`, and
`.github/workflows/ci.yml`, extracts the `ruby-version` declared in each
workflow's `setup-ruby` step, and asserts all three values are equal.

`TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows` performs the same
structural check on the `runs-on` field of those same three jobs and asserts all
three values are equal.

Both tests live in `workflows_test.go` alongside existing workflow-structural
tests. They serve as the static guard against future drift between workflow files
and must be added as part of the fix. Run with:

```
go test -run TestWorkflows_RubySetup .
```

## References

- `.github/workflows/site-verification.yml` line 13 (`runs-on`), line 32–34
  (`setup-ruby` SHA pin and `ruby-version: "3.3.4"`).
- `.github/workflows/pages.yml` line 17 (`runs-on`), line 38–40 (same SHA pin
  and `ruby-version`).
- `.github/workflows/ci.yml` lines 340–356 — job `website-capabilities`,
  `runs-on: ubuntu-latest`, `ruby/setup-ruby@v1`, `ruby-version: "3.3.4"`.
- `docs/Gemfile.lock` — pins `github-pages 232` and `webrick 1.9.1`; ruby
  version compatibility must be verified before changing `ruby-version`.
- GitHub Actions run 47553421102 — push of commit `f36d3cd` to main, 2026-12-05;
  all three Ruby-dependent jobs failed; "Deploy verified public site" and "Verify
  authoritative deployment identity" skipped.
- `workflows_test.go` — existing structural workflow tests in
  `package backstopcore_test`; the two new tests follow the same pattern.
