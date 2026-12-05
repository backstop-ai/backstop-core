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
  test_command: "go test -run TestWorkflows_RubySetup ."

implementation:
  summary: >
    Make the three jobs that invoke ruby/setup-ruby use one shared runs-on value,
    one shared ruby-version, and one shared setup-ruby action reference, chosen so
    a real Actions run can fetch a prebuilt tarball (HTTP 200, not 404). The three
    jobs are "Build and verify public site" in .github/workflows/site-verification.yml,
    "Build and verify public site" in .github/workflows/pages.yml, and
    website-capabilities in .github/workflows/ci.yml. Non-binding candidate
    directions, not a chosen fix: pin runs-on to a named Ubuntu image that still
    publishes the 3.3.4 tarball; or move ruby-version to a version published for
    the image ubuntu-latest currently resolves to, after checking that the root
    Gemfile pin github-pages 232 still installs; or any other pair that the
    post-fix Actions run shows succeeding. Apply the same pair and the same
    action reference in all three jobs. Staying on ubuntu-latest is not required.
    Add three structural tests in workflows_test.go. They select the job whose
    steps include ruby/setup-ruby (not the first runs-on in the file) and assert
    that ruby-version, runs-on, and the uses: reference are each identical across
    those three jobs. They do not prove a tarball exists. That proof is a green
    setup-ruby step on the post-fix Actions run.
  package: github.com/backstop-ai/backstop-core

requirements:
  - id: REQ-001
    text: >
      The three jobs that invoke ruby/setup-ruby must complete that step on a
      real Actions run after the fix. Those jobs are "Build and verify public
      site" in site-verification.yml, "Build and verify public site" in pages.yml,
      and website-capabilities in ci.yml. The runs-on value and ruby-version
      string those jobs declare must be a combination for which setup-ruby can
      fetch a prebuilt tarball: the step must not fail with "Unavailable version"
      or HTTP 404. The jobs do not have to keep runs-on: ubuntu-latest. Pinning
      runs-on to a named image, or changing ruby-version, is acceptable when the
      chosen combination is the one the jobs actually run and the post-fix run
      shows the setup step succeeding. A unit test cannot fetch the tarball.
      Evidence depends on the trigger of each workflow. site-verification.yml
      triggers only on pull_request, so its setup-ruby step is accepted from a
      green run on the fixing pull request. pages.yml triggers on push to main
      and workflow_dispatch, so its setup-ruby step is accepted from the fixing
      push to main. ci.yml triggers on push and pull_request, and its
      website-capabilities setup-ruby step is accepted from the fixing push to
      main. A Go test cannot fetch the tarball.
  - id: REQ-002
    text: >
      Those same three jobs — each file's job whose steps include ruby/setup-ruby,
      not the first runs-on key in the file — must declare the same runs-on value,
      the same ruby-version string, and the same setup-ruby action reference
      (the full uses: value). A commit SHA in two files and a floating tag in the
      third fails. ci.yml currently uses ruby/setup-ruby@v1 while the other two
      pin ruby/setup-ruby@95ef2b042f9d7a56d8268cba8559e2842e2ad01b; that split
      must not survive the fix. Tests parse the workflow YAML, select the job
      that contains the setup-ruby step, and fail if any of the three values
      differs. Agreement of the three files does not by itself prove the
      combination can be fetched.
  - id: REQ-003
    text: >
      On the first main-branch push that contains the fix, the Pages jobs
      "Deploy verified public site" and "Verify authoritative deployment
      identity" must run to completion rather than be skipped. They already
      depend on the build job (deploy needs build; verify-deployment needs build
      and deploy), so they are skipped only while "Build and verify public site"
      fails. The CI job "Backstop Gate" must stay green, and the fix must not
      edit that job. This is observed from the Actions run summary of the fixing
      push to main. The Go tests do not execute Actions and do not assert job
      results.

claims:
  - id: CLM-001
    requirement: REQ-001
    text: >
      REQ-001's success condition (the setup-ruby step fetches a tarball and does
      not report "Unavailable version" or HTTP 404) is not Go-testable. Acceptance
      is a green setup-ruby step in each job on the trigger that runs it: the
      fixing pull request for site-verification.yml, and the fixing push to main
      for pages.yml and ci.yml. The tests below are
      only the in-repo half of REQ-001: they fail if the three setup-ruby jobs
      stop declaring one shared ruby-version, one shared runs-on, or one shared
      uses: reference. All three files agreeing on a combination the action
      cannot fetch would still pass these tests, so a green test run is not
      acceptance of REQ-001.
    tests:
      - TestWorkflows_RubySetupVersionConsistentAcrossWorkflows
      - TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows
      - TestWorkflows_RubySetupActionRefConsistentAcrossWorkflows
  - id: CLM-002
    requirement: REQ-002
    text: >
      TestWorkflows_RubySetupVersionConsistentAcrossWorkflows reads
      site-verification.yml, pages.yml, and ci.yml, selects the job whose steps
      include ruby/setup-ruby, and asserts the three ruby-version strings are
      equal. TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows does the
      same for that job's runs-on value, not for the first runs-on in the file.
      TestWorkflows_RubySetupActionRefConsistentAcrossWorkflows asserts the three
      uses: references for ruby/setup-ruby are equal, so a floating tag and a
      commit SHA cannot diverge. Each test fails when any one of the three jobs
      differs.
    tests:
      - TestWorkflows_RubySetupVersionConsistentAcrossWorkflows
      - TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows
      - TestWorkflows_RubySetupActionRefConsistentAcrossWorkflows
  - id: CLM-003
    requirement: REQ-003
    text: >
      No Go test observes Actions. Confirming that "Deploy verified public site"
      and "Verify authoritative deployment identity" complete instead of being
      skipped, and that "Backstop Gate" is still green and was not edited, is
      recorded from the Actions summary of the fixing push to main. The tests
      listed are the REQ-002 consistency tests: they keep the build job's
      setup-ruby declaration aligned with the other two jobs, which is what
      stops the build job failing at setup and skipping deploy. They do not
      assert a job result.
    tests:
      - TestWorkflows_RubySetupVersionConsistentAcrossWorkflows
      - TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows
      - TestWorkflows_RubySetupActionRefConsistentAcrossWorkflows

contracts:
  - file: workflows_test.go
    provides:
      - name: TestWorkflows_RubySetupVersionConsistentAcrossWorkflows
        kind: function
        signature: "func TestWorkflows_RubySetupVersionConsistentAcrossWorkflows(t *testing.T)"
      - name: TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows
        kind: function
        signature: "func TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows(t *testing.T)"
      - name: TestWorkflows_RubySetupActionRefConsistentAcrossWorkflows
        kind: function
        signature: "func TestWorkflows_RubySetupActionRefConsistentAcrossWorkflows(t *testing.T)"
---

# Ruby setup-ruby fails on ubuntu-26.04 runner — 3.3.4 tarball unavailable

## Problem

GitHub Actions `runs-on: ubuntu-latest` now resolves to ubuntu-26.04. The
`ruby/setup-ruby` action, configured with `ruby-version: "3.3.4"` in three
jobs, fails at setup time with:

```
Error: Unavailable version 3.3.4 for ruby on ubuntu-26.04
Cause: Unexpected HTTP response: 404
```

No prebuilt ruby-builder tarball for Ruby 3.3.4 exists for ubuntu-26.04. The
failure happens before any repository code runs and is unrelated to repository
content. On the CI run for commit `f36d3cd` while it was still a pull request
(run 47542590460), the `Backstop Gate` job passed and `website-capabilities`
failed in the setup-ruby step. The push of that commit to main started a new
CI run (47553421044) that was still in progress when this issue was filed, so
this issue does not claim that run's Gate result.

**Affected jobs:**

- `.github/workflows/site-verification.yml` (workflow "Site Verification"), job
  "Build and verify public site": `runs-on: ubuntu-latest` (line 13),
  `ruby/setup-ruby` pinned to `95ef2b042f9d7a56d8268cba8559e2842e2ad01b` with
  `ruby-version: "3.3.4"` (lines 32–34).
- `.github/workflows/pages.yml` (workflow "Pages"), job "Build and verify public
  site": `runs-on: ubuntu-latest` (line 17), the same SHA pin and
  `ruby-version: "3.3.4"` (lines 38–40). Later jobs in this file also use
  `ubuntu-latest` but do not invoke setup-ruby.
- `.github/workflows/ci.yml` (workflow "CI"), job `website-capabilities`:
  `runs-on: ubuntu-latest` (line 340), `ruby/setup-ruby@v1` (a floating tag,
  not the SHA above) with `ruby-version: "3.3.4"` (lines 354–356). Earlier jobs
  in this file also use `ubuntu-latest`; the Ruby job is the one whose steps
  include setup-ruby.

**Observed impact:**

The push of commit `f36d3cd` to main (GitHub Actions run 47553421102,
2026-12-05) failed the Ruby setup step. The Pages workflow's "Deploy verified
public site" and "Verify authoritative deployment identity" jobs were skipped
because they `need` the build job, so the public site is not being deployed.
The same setup error was first observed on PR 47 (runs 47542590448 and
47542590460, jobs "Build and verify public site" and `website-capabilities`)
and on branch `cursor/annotate-issue-090-tag-lag-ae3e` the same day. The last
successful "Site Verification" run was 2026-10-17. The last successful Pages
deployment was 2026-11-06.

**Contributing facts:**

The Ruby gems are declared in the repository-root `Gemfile` (`github-pages`
232 and `webrick` 1.9.1) and locked in the repository-root `Gemfile.lock`
(`github-pages (= 232)`, `webrick (= 1.9.1)`). There is no `docs/Gemfile.lock`
and no `.ruby-version` file. Changing `ruby-version` has to be checked against
that lockfile; the check is part of choosing a direction, not a mandated
version. The action reference is already inconsistent: two workflows pin a
commit SHA and `ci.yml` uses the floating tag `ruby/setup-ruby@v1`.

## Solution

This issue does not choose the fix. REQ-001 allows either a named runner image
that still has the 3.3.4 tarball or a different Ruby version that the current
image publishes, or any other pair a post-fix Actions run shows succeeding.
REQ-002 requires the three setup-ruby jobs to declare that same pair and the
same action reference. REQ-003 requires the next main push to show the Pages
deploy and verify jobs completing, and the Backstop Gate job still green.

The Go tests in `workflows_test.go` (`package backstopcore_test`, alongside the
existing workflow-structure tests) guard only REQ-002. They must select the job
that contains the `ruby/setup-ruby` step. Comparing the first `runs-on` in each
file is wrong: `ci.yml` declares `ubuntu-latest` on earlier jobs too.

## Verification

`TestWorkflows_RubySetupVersionConsistentAcrossWorkflows`,
`TestWorkflows_RubySetupRunnerImageConsistentAcrossWorkflows`, and
`TestWorkflows_RubySetupActionRefConsistentAcrossWorkflows` parse the three
workflow files, select the setup-ruby job in each, and assert one shared
`ruby-version`, one shared `runs-on`, and one shared `uses:` reference.

Run them with:

```
go test -run TestWorkflows_RubySetup .
```

Those tests passing does not accept REQ-001 or REQ-003. Acceptance of those is
split by trigger, because `site-verification.yml` runs only on pull requests:

- On the fixing pull request: the "Build and verify public site" setup-ruby step
  in `site-verification.yml` is green.
- On the fixing push to main: the setup-ruby steps in `pages.yml` and the
  `website-capabilities` job in `ci.yml` are green, "Deploy verified public site"
  and "Verify authoritative deployment identity" complete rather than skip, and
  "Backstop Gate" stays green without an edit to that job.

## References

- `.github/workflows/site-verification.yml` lines 13 and 32–34.
- `.github/workflows/pages.yml` lines 17 and 38–40. The deploy job starts at
  line 72 and `needs: build` (line 74). The verify job starts at line 89 and
  `needs: [build, deploy]` (line 91).
- `.github/workflows/ci.yml` lines 337–356 (job `website-capabilities`,
  `needs: gate`, floating `ruby/setup-ruby@v1`).
- `Gemfile` and `Gemfile.lock` at the repository root. Not `docs/Gemfile.lock`,
  which does not exist.
- GitHub Actions run 47553421102 (push of `f36d3cd` to main, 2026-12-05).
- `workflows_test.go`, `package backstopcore_test`.
