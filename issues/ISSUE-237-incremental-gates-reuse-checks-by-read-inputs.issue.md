---
title: "A Gate Re-Runs a Check Only When an Input It Read Has Changed"
schema_version: issue/v1

issue:
  id: ISSUE-237
  title: "A Gate Re-Runs a Check Only When an Input It Read Has Changed"
  type: enhancement
  status: open
  created: "2026-12-04"

complexity:
  scope: cross-cutting
  uncertainty: exploratory
  risk: critical
---

# A Gate Re-Runs a Check Only When an Input It Read Has Changed

## Problem

`backstop gate` runs every pack engine and every step on every invocation. Scope selection (`--diff`, `--base`,
`--file`) narrows which files an engine is pointed at, but an engine that is project-wide or exempt from the scope
filter (a type check, a test run, an architecture check) runs in full each time, even when nothing it read has
changed. A consumer that gates every push pays the full cost every time. A downstream project's cloud gate takes about 20
minutes per push, and most of that is checks whose inputs are identical to the last gated commit.

Nothing in the gate result says what a check read, so no caller can tell, from the outside, whether an earlier
verdict still holds. Reuse decided outside the gate would need language knowledge to guess inputs, which the
thin-executor rule forbids anywhere.

## Goal

A check re-runs only when an input it actually read has changed. Otherwise the gate reports the earlier verdict as
reused, and says which run it came from. Backstop and the packs supply the facts; the mechanism is the same for any
language and any pack, with no baked language or tool knowledge in core.

## Mechanism (core's side)

- **Recorded reads.** Each check (engine invocation) records the inputs it read, in a neutral shape, in the gate
  result: files by content hash, plus the environment values, tools and versions, the pack and lock hashes, the
  engine command and the binary version that determine its output. Packs and engines supply what only they know (for
  example, which files a tool opened); core records the rest itself.
- **Cache key.** Core computes the key from the recorded reads and verifies it: a reused verdict is accepted only when
  the key is recomputed from the current tree and equals the stored one. A check with no recorded reads, an
  unreadable record or any changed key component always re-runs.
- **Reuse is explicit.** The gate result marks each check as `ran` or `reused`, with the key and the source run. A
  full run with no reuse stays available (`--all` semantics are unchanged by default; reuse is requested).
- **Nothing language-specific.** No engine, tool or file-type name appears in the mechanism. Packs declare how their
  engine reports reads, as data.

## Constraints

- Pack-agnostic. No baked language, runner or tool knowledge, per core's thin-executor rule; a rule or check in
  `backstop-self` should fail a change that adds some.
- Fail closed. Missing or doubtful facts mean re-run, never skip. No vacuous green.
- Evidence stays honest. A check that reports its own reads can under-report them, so a self-reported read set cannot
  be the only basis for a skip.
- A reused verdict must be as binding as a re-run: severity, waiver and policy handling apply to it unchanged.

## Open questions

- **How a check declares what it read.** An engine-reported list; core tracing reads inside its own sandbox (Landlock
  and seatbelt exist already for pack code, but engines run unsandboxed or `external`); a pack-declared input set; or
  a combination. What is the wire shape, and does it extend SARIF `properties`, or is it a separate channel such as
  the typed coverage records?
- **How cache keys are verified.** Exactly what the key covers, how reads of absent files and reads only on some paths
  are keyed, how a tool or environment change invalidates, and whether core or the caller stores verdicts. How tamper
  is detected, and who may write an entry.
- **How to keep the gate's evidence honest.** How `reused` appears in `gate/v1`, whether some steps are never reused
  (integrity, waiver resolution, ledger, held-out checks), whether a periodic full run is required to catch an
  undeclared input, and how under-reporting engines are detected (for example by a sampled re-run that must agree).
- **Scope interaction.** How reuse composes with diff scope, `exempt_from_scope_filter`, `scope_handoff`, shard and
  merged-report runs, and baselines and ratchets.
- **Where verdicts live.** A cache in core that a gate consults, or a store held by the caller that core only checks
  keys against. Which fits the thin-executor rule and the `gate/v1` contract better.

## Downstream project consumer side (a note, not a plan)

A downstream project keeps only the decision to reuse a result: it requests a reuse-enabled gate, decides when reuse is allowed
(never for a closing or release gate, never for held-out or referee checks) and records in its own evidence that a
result was reused and from which run. It does not decide what a check read, and holds no language knowledge to guess
it. Its cloud gate machines would need somewhere to keep or fetch the cache between
runs, which is for the downstream project's own plan once core's contract exists.

## Size

Cross-cutting and design-bearing; it needs a spec and plan before any build. It spans a `gate/v1` contract change in
core (recorded reads, keys, `reused` marking), the pack wire contract (how an engine reports reads) and at least one
reference pack, then a consumer. Estimate by what changes, not by time: one contract and schema change, one gate
mechanism, one reference pack, and a proof on a real repository showing the same verdict on every commit tried with
less work done.
